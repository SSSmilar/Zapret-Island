import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { AnimatePresence, MotionConfig, motion } from 'framer-motion'
import { Minimize2, ShieldCheck } from 'lucide-react'
import { GlassBackdrop } from './components/GlassBackdrop'
import { PillView } from './components/PillView'
import { VerticalNavDots, type ScreenDef } from './components/VerticalNavDots'
import { hexToRgbCsv } from './lib/format'
import {
  api,
  DEFAULT_CONFIG,
  DEFAULT_RUNNER_STATUS,
  DEFAULT_THEME_INFO,
  DEFAULT_TWEAKS,
  DEFAULT_WINDOW_LAYOUT,
  onWailsEvent,
} from './lib/wails'
import { ControlScreen } from './screens/ControlScreen'
import { NetworkScreen } from './screens/NetworkScreen'
import { StrategiesScreen } from './screens/StrategiesScreen'
import { ThemeScreen } from './screens/ThemeScreen'
import type {
  AppConfig,
  AutostartMode,
  BenchProgress,
  PingStats,
  Report,
  ResultsFile,
  RunnerStatus,
  Strategy,
  ThemeConfig,
  ThemeInfo,
  TrafficSample,
  TweaksStatus,
  ValorantResult,
  ValorantServer,
  ValorantStressSnapshot,
  WindowLayout,
} from './types/api'

function filterConfiguredValorant(
  list: ValorantResult[] | undefined,
  configured: ValorantServer[],
): ValorantResult[] {
  if (!Array.isArray(list) || !list.length || !Array.isArray(configured) || !configured.length) {
    return []
  }
  return list.filter((item) =>
    configured.some(
      (srv) =>
        srv.id.toLowerCase() === item.id.toLowerCase() &&
        srv.host.toLowerCase() === item.host.toLowerCase(),
    ),
  )
}

const SCREENS: ScreenDef[] = [
  { id: 'control', label: 'Главная' },
  { id: 'strategies', label: 'Стратегии' },
  { id: 'network', label: 'Сеть и Valorant' },
  { id: 'theme', label: 'Дизайн' },
]

function applyCssTheme(accentRgb: string, opacity: number, tint: number) {
  const root = document.documentElement.style
  if (accentRgb) {
    root.setProperty('--accent-rgb', accentRgb)
  }
  root.setProperty('--glass-opacity', opacity.toFixed(2))
  root.setProperty('--glass-tint', tint.toFixed(2))
}

export function App() {
  const [isVisible, setIsVisible] = useState(true)
  const [expanded, setExpanded] = useState(true)
  const [activeScreen, setActiveScreen] = useState(0)
  const [direction, setDirection] = useState(1)

  const [config, setConfig] = useState<AppConfig>(DEFAULT_CONFIG)
  const [strategies, setStrategies] = useState<Strategy[]>([])
  const [status, setStatus] = useState<RunnerStatus>(DEFAULT_RUNNER_STATUS)
  const [uptimeSec, setUptimeSec] = useState(0)
  const [results, setResults] = useState<ResultsFile>({ updated_at: 0, strategies: {} })
  const [latestReport, setLatestReport] = useState<Report | null>(null)
  const [traffic, setTraffic] = useState<TrafficSample>({ up_mbps: 0, down_mbps: 0, timestamp: 0 })
  const [valorant, setValorant] = useState<ValorantResult[]>([])
  const [generalPing, setGeneralPing] = useState<PingStats | null>(null)
  const [tweaks, setTweaks] = useState<TweaksStatus>(DEFAULT_TWEAKS)
  const [benchProgress, setBenchProgress] = useState<BenchProgress>({
    running: false,
    index: 0,
    total: 0,
    file_name: '',
    phase: '',
  })
  const [themeInfo, setThemeInfo] = useState<ThemeInfo>(DEFAULT_THEME_INFO)
  const [wallpaperUrl, setWallpaperUrl] = useState('')
  const [windowLayout, setWindowLayout] = useState<WindowLayout>(DEFAULT_WINDOW_LAYOUT)

  const [toggling, setToggling] = useState(false)
  const [togglingTweak, setTogglingTweak] = useState<'spotify' | 'gamefilter' | null>(null)
  const [checking, setChecking] = useState(false)
  const [measuring, setMeasuring] = useState(false)
  const [stressDuration, setStressDuration] = useState<60 | 90>(60)
  const [stressSnapshot, setStressSnapshot] = useState<ValorantStressSnapshot | null>(null)
  const [testingFile, setTestingFile] = useState<string | null>(null)
  const [autostartBusy, setAutostartBusy] = useState(false)
  const [autostartError, setAutostartError] = useState<string | null>(null)

  const wheelLockRef = useRef<number | null>(null)
  const themeSaveTimerRef = useRef<number | null>(null)
  const rootRef = useRef<HTMLDivElement | null>(null)

  const animScale = config.theme.anim_speed ?? 1

  // Initial load from Go backend
  useEffect(() => {
    let active = true
    ;(async () => {
      const [vis, initExp, cfg, strats, st, res, bp, th, tw, wpUrl, winLayout, stressSt] =
        await Promise.all([
          api.isWidgetVisible(),
          api.isInitialExpanded(),
          api.getConfig(),
          api.getStrategies(),
          api.getRunnerStatus(),
          api.getResults(),
          api.getBenchmarkProgress(),
          api.getTheme(),
          api.getTweaksStatus(),
          api.getBlurredWallpaper(),
          api.getWindowLayout(),
          api.getValorantStressStatus(),
        ])
      if (!active) return
      setIsVisible(vis)
      setExpanded(initExp)
      setConfig(cfg)
      setStrategies(Array.isArray(strats) ? strats : [])
      setStatus(st)
      setUptimeSec(st.uptime_sec || 0)
      setResults(res)
      setBenchProgress(bp)
      setThemeInfo(th)
      setTweaks(tw)
      if (stressSt) setStressSnapshot(stressSt)
      if (wpUrl) setWallpaperUrl(wpUrl)
      if (winLayout) setWindowLayout(winLayout)
      applyCssTheme(th.accent_rgb, cfg.theme.glass_opacity, cfg.theme.glass_tint)

      // Seed quick indicators from latest saved strategy report if available
      const activeFile = st.file_name || cfg.last_strategy
      const saved = activeFile ? res.strategies?.[activeFile]?.report : undefined
      if (saved) {
        setLatestReport(saved)
        const matchingVal = filterConfiguredValorant(saved.valorant, cfg.valorant_servers)
        if (matchingVal.length) setValorant(matchingVal)
        if (saved.general?.host) setGeneralPing(saved.general)
      }
    })()

    return () => {
      active = false
    }
  }, [])

  // Subscribe to Wails backend events
  useEffect(() => {
    const unsubs = [
      onWailsEvent<boolean>('visibility:changed', (vis) => {
        setIsVisible(Boolean(vis))
      }),
      onWailsEvent<RunnerStatus>('runner:status', (st) => {
        setStatus(st)
        setUptimeSec(st.uptime_sec || 0)
      }),
      onWailsEvent<Strategy[]>('strategies:updated', (list) => {
        setStrategies(list || [])
      }),
      onWailsEvent<TrafficSample>('net:traffic', (sample) => {
        setTraffic(sample)
      }),
      onWailsEvent<BenchProgress>('bench:progress', (bp) => {
        setBenchProgress(bp)
      }),
      onWailsEvent<TweaksStatus>('tweaks:updated', (tw) => {
        if (tw) setTweaks(tw)
      }),
      onWailsEvent<ResultsFile>('results:updated', (res) => {
        if (!res) return
        setResults(res)
        setLatestReport((prev) => {
          const key = status.file_name || prev?.strategy
          if (key && res.strategies?.[key]?.report) {
            const rep = res.strategies[key].report
            const matchingVal = filterConfiguredValorant(rep.valorant, config.valorant_servers)
            if (matchingVal.length) setValorant(matchingVal)
            if (rep.general?.host) setGeneralPing(rep.general)
            return rep
          }
          return prev
        })
      }),
      onWailsEvent<ValorantStressSnapshot>('valorant:stress_tick', (snap) => {
        if (snap) setStressSnapshot(snap)
      }),
      onWailsEvent<ThemeInfo>('theme:updated', (info) => {
        if (!info) return
        setThemeInfo(info)
        applyCssTheme(info.accent_rgb, info.glass_opacity, info.glass_tint)
        void api.getBlurredWallpaper().then((wp) => {
          if (wp) setWallpaperUrl(wp)
        })
      }),
      onWailsEvent<string>('wallpaper:updated', (wp) => {
        if (wp) setWallpaperUrl(wp)
      }),
      onWailsEvent<WindowLayout>('window:layout', (layout) => {
        if (layout) setWindowLayout(layout)
      }),
    ]
    return () => {
      for (const unsub of unsubs) {
        unsub()
      }
    }
  }, [config.valorant_servers, status.file_name])

  // Clear ALL frontend timers & freeze animations immediately when hidden
  useEffect(() => {
    if (!isVisible) {
      if (wheelLockRef.current !== null) {
        window.clearTimeout(wheelLockRef.current)
        wheelLockRef.current = null
      }
      if (themeSaveTimerRef.current !== null) {
        window.clearTimeout(themeSaveTimerRef.current)
        themeSaveTimerRef.current = null
      }
      return
    }

    api.getRunnerStatus().then((st) => {
      setStatus(st)
      setUptimeSec(st.uptime_sec || 0)
    })
    void api.getValorantStressStatus().then((stressSt) => {
      if (stressSt) setStressSnapshot(stressSt)
    })
  }, [isVisible])

  // Live uptime ticker runs strictly while widget is visible AND winws is running
  useEffect(() => {
    if (!isVisible || !status.running) {
      return
    }
    const id = window.setInterval(() => {
      setUptimeSec((prev) => prev + 1)
    }, 1000)
    return () => {
      window.clearInterval(id)
    }
  }, [isVisible, status.running])

  const switchScreen = useCallback(
    (nextIndex: number) => {
      const clamped = Math.max(0, Math.min(SCREENS.length - 1, nextIndex))
      if (clamped === activeScreen) return
      setDirection(clamped > activeScreen ? 1 : -1)
      setActiveScreen(clamped)
    },
    [activeScreen],
  )

  const handleToggleIsland = useCallback((nextExpanded: boolean) => {
    setExpanded(nextExpanded)
    void api.setIslandMode(nextExpanded).then(() => api.applyWindowShape(!nextExpanded, 28))
  }, [])

  // Keep native CreateRoundRectRgn + SetWindowRgn synchronized with root size changes
  useEffect(() => {
    if (!isVisible) return
    const el = rootRef.current
    if (!el || typeof ResizeObserver === 'undefined') return
    const ro = new ResizeObserver(() => {
      void api.applyWindowShape(!expanded, 28)
    })
    ro.observe(el)
    void api.applyWindowShape(!expanded, 28)
    return () => {
      ro.disconnect()
    }
  }, [expanded, isVisible])

  const handleNavWheel = useCallback(
    (e: React.WheelEvent<HTMLDivElement>) => {
      e.preventDefault()
      e.stopPropagation()
      if (!expanded || !isVisible) return
      if (Math.abs(e.deltaY) < 4) return

      if (wheelLockRef.current !== null) return
      wheelLockRef.current = window.setTimeout(() => {
        wheelLockRef.current = null
      }, 220)

      if (e.deltaY > 0) {
        switchScreen(activeScreen + 1)
      } else {
        switchScreen(activeScreen - 1)
      }
    },
    [activeScreen, expanded, isVisible, switchScreen],
  )

  // Keyboard Up/Down navigation
  useEffect(() => {
    if (!isVisible || !expanded) return
    const onKeyDown = (e: KeyboardEvent) => {
      const tag = (e.target as HTMLElement | null)?.tagName
      if (tag === 'INPUT' || tag === 'TEXTAREA') return
      if (e.key === 'ArrowDown') {
        e.preventDefault()
        switchScreen(activeScreen + 1)
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        switchScreen(activeScreen - 1)
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [activeScreen, expanded, isVisible, switchScreen])

  const handleToggleActive = async () => {
    setToggling(true)
    try {
      await api.toggleActive()
      const st = await api.getRunnerStatus()
      setStatus(st)
      setUptimeSec(st.uptime_sec || 0)
    } finally {
      setToggling(false)
    }
  }

  const handleToggleSpotifyFix = async () => {
    setTogglingTweak('spotify')
    try {
      const next = await api.setSpotifyFix(!tweaks.spotify_fix)
      setTweaks(next)
    } finally {
      setTogglingTweak(null)
    }
  }

  const handleToggleGameFilter = async () => {
    setTogglingTweak('gamefilter')
    try {
      const next = await api.setGameFilter(!tweaks.game_filter)
      setTweaks(next)
      const [cfg, strats] = await Promise.all([api.getConfig(), api.getStrategies()])
      setConfig(cfg)
      setStrategies(strats)
    } finally {
      setTogglingTweak(null)
    }
  }

  const handleCheckCurrent = async () => {
    setChecking(true)
    try {
      const rep = await api.checkCurrent()
      if (rep) {
        setLatestReport(rep)
        if (rep.valorant?.length) setValorant(rep.valorant)
        if (rep.general?.host) setGeneralPing(rep.general)
      }
    } finally {
      setChecking(false)
    }
  }

  const handleMeasureValorant = async () => {
    setMeasuring(true)
    try {
      const snap = await api.measureValorant()
      if (snap) {
        setValorant(snap.valorant || [])
        if (snap.general?.host) setGeneralPing(snap.general)
      }
    } finally {
      setMeasuring(false)
    }
  }

  const handleStartStrategy = async (fileName: string) => {
    setToggling(true)
    try {
      await api.startStrategy(fileName)
      const [st, cfg] = await Promise.all([api.getRunnerStatus(), api.getConfig()])
      setStatus(st)
      setUptimeSec(st.uptime_sec || 0)
      setConfig(cfg)
    } finally {
      setToggling(false)
    }
  }

  const handleTestStrategy = async (fileName: string) => {
    setTestingFile(fileName)
    try {
      const rep = await api.testStrategy(fileName)
      if (rep) {
        setLatestReport(rep)
        if (rep.valorant?.length) setValorant(rep.valorant)
        if (rep.general?.host) setGeneralPing(rep.general)
      }
    } finally {
      setTestingFile(null)
    }
  }

  const handleUpdateTheme = (nextTheme: ThemeConfig, immediate = false) => {
    setConfig((prev) => ({ ...prev, theme: nextTheme }))

    const nextRgb =
      nextTheme.mode === 'manual'
        ? hexToRgbCsv(nextTheme.accent_hex) || themeInfo.accent_rgb
        : themeInfo.accent_rgb

    applyCssTheme(nextRgb, nextTheme.glass_opacity, nextTheme.glass_tint)
    if (nextTheme.mode === 'manual') {
      setThemeInfo((prev) => ({
        ...prev,
        mode: 'manual',
        source: 'manual',
        accent_hex: nextTheme.accent_hex,
        accent_rgb: nextRgb,
        glass_opacity: nextTheme.glass_opacity,
        glass_tint: nextTheme.glass_tint,
        anim_speed: nextTheme.anim_speed,
        hide_from_taskbar: nextTheme.hide_from_taskbar,
      }))
    }

    if (themeSaveTimerRef.current !== null) {
      window.clearTimeout(themeSaveTimerRef.current)
      themeSaveTimerRef.current = null
    }

    const persist = () => {
      void api.saveTheme(nextTheme).then((resolved) => {
        setThemeInfo(resolved)
        applyCssTheme(resolved.accent_rgb, resolved.glass_opacity, resolved.glass_tint)
      })
    }

    if (immediate) {
      persist()
    } else if (isVisible) {
      themeSaveTimerRef.current = window.setTimeout(() => {
        themeSaveTimerRef.current = null
        persist()
      }, 150)
    }
  }

  const activeLabel = useMemo(() => {
    if (status.strategy_name) return status.strategy_name
    if (config.last_strategy) {
      const match = strategies.find(
        (s) => s.file_name.toLowerCase() === config.last_strategy.toLowerCase(),
      )
      return match?.name || config.last_strategy.replace(/\.bat$/i, '')
    }
    return strategies[0]?.name || 'Не выбрана'
  }, [config.last_strategy, status.strategy_name, strategies])

  const handleChangeAutostartMode = useCallback(async (mode: AutostartMode) => {
    setAutostartBusy(true)
    setAutostartError(null)
    try {
      const savedMode = await api.setAutostartMode(mode)
      setConfig((prev) => ({
        ...prev,
        autostart_mode: savedMode,
        auto_start: savedMode !== 'off',
      }))
    } catch (err) {
      const msg = err instanceof Error ? err.message : String(err || 'Ошибка Планировщика заданий')
      setAutostartError(msg)
    } finally {
      setAutostartBusy(false)
    }
  }, [])

  const cardTransition =
    animScale === 0
      ? { duration: 0 }
      : { duration: 0.14 * animScale, ease: 'easeOut' as const }

  const screenTransition =
    animScale === 0
      ? { duration: 0 }
      : { duration: 0.14 * animScale, ease: 'easeOut' as const }

  const disableMotion = !isVisible || animScale === 0

  const glassBlur = config.theme.glass_blur ?? 28

  return (
    <MotionConfig reducedMotion={disableMotion ? 'always' : 'user'}>
      <div
        ref={rootRef}
        className={`fixed inset-0 m-0 p-0 w-screen h-screen overflow-hidden ${disableMotion ? 'paused-animations' : ''}`}
      >
        <AnimatePresence mode="wait" initial={false}>
          {!expanded ? (
            <PillView
              key="pill"
              status={status}
              activeLabel={activeLabel}
              isVisible={isVisible}
              busy={toggling || benchProgress.running}
              animScale={animScale}
              wallpaperUrl={wallpaperUrl}
              windowLayout={windowLayout}
              glassBlur={glassBlur}
              onExpand={() => handleToggleIsland(true)}
              onToggleActive={handleToggleActive}
            />
          ) : (
            <motion.div
              key="card"
              layoutId="zapret-island-shell"
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={cardTransition}
              className="glass-surface relative w-full h-full m-0 rounded-[28px] p-4 flex flex-col overflow-hidden"
            >
              <GlassBackdrop
                wallpaperUrl={wallpaperUrl}
                layout={windowLayout}
                blurPx={glassBlur}
              />

              {/* Top Window Drag Header */}
              <div className="relative z-10 drag-region flex items-center justify-between gap-2 pb-2.5 shrink-0">
                <div className="flex items-center gap-2 min-w-0">
                  <div
                    className="w-6 h-6 rounded-lg flex items-center justify-center border border-white/15 shrink-0"
                    style={{ background: 'rgba(var(--accent-rgb), 0.22)' }}
                  >
                    <ShieldCheck className="w-3.5 h-3.5 text-white" />
                  </div>
                  <div className="min-w-0">
                    <div className="text-[12.5px] font-semibold text-white/95 leading-none">
                      Zapret Island
                    </div>
                    <div className="text-[10px] text-white/45 leading-none mt-1">
                      {SCREENS[activeScreen].label}
                    </div>
                  </div>
                </div>

                <button
                  type="button"
                  onClick={() => handleToggleIsland(false)}
                  title="Свернуть в пилюлю"
                  className="no-drag w-7 h-7 rounded-full flex items-center justify-center text-white/55 hover:text-white hover:bg-white/10 transition-colors"
                >
                  <Minimize2 className="w-3.5 h-3.5" />
                </button>
              </div>

              {/* Body: Active Screen + Right Vertical Dots */}
              <div className="relative z-10 flex-1 min-h-0 flex items-stretch gap-1">
                <div className="flex-1 min-w-0 min-h-0 relative overflow-hidden">
                  <AnimatePresence mode="wait" custom={direction} initial={false}>
                    <motion.div
                      key={SCREENS[activeScreen].id}
                      custom={direction}
                      variants={{
                        enter: (dir: number) => ({ opacity: 0, y: dir > 0 ? 12 : -12 }),
                        center: { opacity: 1, y: 0 },
                        exit: (dir: number) => ({ opacity: 0, y: dir > 0 ? -12 : 12 }),
                      }}
                      initial="enter"
                      animate="center"
                      exit="exit"
                      transition={screenTransition}
                      className="w-full h-full"
                    >
                      {activeScreen === 0 && (
                        <ControlScreen
                          status={status}
                          activeLabel={activeLabel}
                          uptimeSec={uptimeSec}
                          latestReport={latestReport}
                          tweaks={tweaks}
                          checking={checking}
                          toggling={toggling}
                          togglingTweak={togglingTweak}
                          benchRunning={benchProgress.running}
                          onToggleActive={handleToggleActive}
                          onCheckCurrent={handleCheckCurrent}
                          onToggleSpotifyFix={handleToggleSpotifyFix}
                          onToggleGameFilter={handleToggleGameFilter}
                        />
                      )}
                      {activeScreen === 1 && (
                        <StrategiesScreen
                          strategies={strategies}
                          status={status}
                          results={results}
                          benchProgress={benchProgress}
                          testingFile={testingFile}
                          animScale={animScale}
                          onRescan={() => void api.rescanStrategies().then(setStrategies)}
                          onSelectDir={() =>
                            void api.selectZapretDir().then(async (dir) => {
                              if (dir) {
                                const [cfg, list, tw] = await Promise.all([
                                  api.getConfig(),
                                  api.getStrategies(),
                                  api.getTweaksStatus(),
                                ])
                                setConfig(cfg)
                                setStrategies(list)
                                setTweaks(tw)
                              }
                            })
                          }
                          onStartStrategy={handleStartStrategy}
                          onTestStrategy={handleTestStrategy}
                          onStartBenchmark={() => void api.startBenchmark()}
                          onStopBenchmark={() => void api.stopBenchmark()}
                        />
                      )}
                      {activeScreen === 2 && (
                        <NetworkScreen
                          traffic={traffic}
                          valorant={valorant}
                          configuredValorant={config.valorant_servers}
                          generalPing={generalPing}
                          services={latestReport?.services || []}
                          customDomains={latestReport?.custom || []}
                          configuredDomains={config.custom_domains}
                          measuring={measuring}
                          stressDuration={stressDuration}
                          stressSnapshot={stressSnapshot}
                          liveStrategyLabel={status.running ? activeLabel : 'Zapret ВЫКЛ'}
                          liveZapretActive={status.running}
                          onMeasureValorant={handleMeasureValorant}
                          onChangeStressDuration={setStressDuration}
                          onStartStress={() => void api.startValorantStress(stressDuration)}
                          onStopStress={() => void api.stopValorantStress()}
                        />
                      )}
                      {activeScreen === 3 && (
                        <ThemeScreen
                          themeConfig={config.theme}
                          themeInfo={themeInfo}
                          autostartMode={config.autostart_mode || 'off'}
                          autostartBusy={autostartBusy}
                          autostartError={autostartError}
                          onChangeAutostartMode={(mode) => void handleChangeAutostartMode(mode)}
                          onRefreshWallpaper={() =>
                            void api.refreshWallpaperTheme().then((resolved) => {
                              setThemeInfo(resolved)
                              applyCssTheme(
                                resolved.accent_rgb,
                                resolved.glass_opacity,
                                resolved.glass_tint,
                              )
                            })
                          }
                          onUpdateTheme={handleUpdateTheme}
                        />
                      )}
                    </motion.div>
                  </AnimatePresence>
                </div>

                <VerticalNavDots
                  screens={SCREENS}
                  activeIndex={activeScreen}
                  animScale={animScale}
                  onSelect={switchScreen}
                  onWheel={handleNavWheel}
                />
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>
    </MotionConfig>
  )
}

export default App
