import { useEffect, useState } from 'react'
import { EyeOff, Gauge, Image, Monitor, Palette, Power, RefreshCw } from 'lucide-react'
import { ANIM_SPEED_PRESETS, fileBaseName, hexToRgbCsv, THEME_PRESETS } from '../lib/format'
import type { AutostartMode, ThemeConfig, ThemeInfo } from '../types/api'

interface ThemeScreenProps {
  themeConfig: ThemeConfig
  themeInfo: ThemeInfo
  autostartMode: AutostartMode
  autostartBusy: boolean
  autostartError: string | null
  onChangeAutostartMode: (mode: AutostartMode) => void
  onRefreshWallpaper: () => void
  onUpdateTheme: (next: ThemeConfig, immediate?: boolean) => void
}

const AUTOSTART_OPTIONS: { value: AutostartMode; label: string; hint: string }[] = [
  { value: 'off', label: 'Выкл', hint: 'Запуск только вручную' },
  { value: 'last', label: 'Автозапуск', hint: 'Тихий старт последней выбранной стратегии' },
  {
    value: 'auto_best',
    label: 'Авто + лучшая',
    hint: 'Тихий старт, пинг и автовыбор лучшей стратегии',
  },
]

export function ThemeScreen({
  themeConfig,
  themeInfo,
  autostartMode,
  autostartBusy,
  autostartError,
  onChangeAutostartMode,
  onRefreshWallpaper,
  onUpdateTheme,
}: ThemeScreenProps) {
  const [hexDraft, setHexDraft] = useState(themeConfig.accent_hex)

  useEffect(() => {
    setHexDraft(themeConfig.accent_hex)
  }, [themeConfig.accent_hex])

  const handleMode = (mode: ThemeConfig['mode']) => {
    onUpdateTheme({ ...themeConfig, mode, glass_style: 'smooth' }, true)
  }

  const handleHexChange = (hex: string, presetId = 'custom') => {
    setHexDraft(hex)
    if (hexToRgbCsv(hex)) {
      onUpdateTheme(
        {
          ...themeConfig,
          mode: 'manual',
          glass_style: 'smooth',
          accent_hex: hex.startsWith('#') ? hex.toUpperCase() : `#${hex.toUpperCase()}`,
          preset: presetId,
        },
        true,
      )
    }
  }

  const opacityPct = Math.round(themeConfig.glass_opacity * 100)
  const tintPct = Math.round(themeConfig.glass_tint * 100)
  const glassBlur = themeConfig.glass_blur ?? 28
  const animSpeed = themeConfig.anim_speed ?? 1

  return (
    <div
      data-scrollable="true"
      className="h-full flex flex-col justify-between gap-2 pr-1 overflow-y-auto glass-scroll"
    >
      {/* Accent Mode Switcher */}
      <div className="space-y-1.5 shrink-0">
        <div className="text-[10.5px] uppercase tracking-wider text-white/50 font-medium">
          Источник акцента
        </div>
        <div className="no-drag grid grid-cols-3 gap-1.5 p-1 rounded-[12px] bg-white/[0.05] border border-white/[0.07]">
          <ModeButton
            active={themeConfig.mode === 'wallpaper'}
            icon={<Image className="w-3.5 h-3.5" />}
            label="Обои"
            onClick={() => handleMode('wallpaper')}
          />
          <ModeButton
            active={themeConfig.mode === 'windows'}
            icon={<Monitor className="w-3.5 h-3.5" />}
            label="Windows"
            onClick={() => handleMode('windows')}
          />
          <ModeButton
            active={themeConfig.mode === 'manual'}
            icon={<Palette className="w-3.5 h-3.5" />}
            label="Вручную"
            onClick={() => handleMode('manual')}
          />
        </div>
      </div>

      {/* Mode Details + Presets */}
      <div className="glass-tile p-2.5 space-y-2 shrink-0">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <span
              className="w-6 h-6 rounded-lg border border-white/25 shrink-0"
              style={{ backgroundColor: themeInfo.accent_hex }}
            />
            <div className="min-w-0">
              <div className="text-[11.5px] font-semibold text-white/95 tabular-nums">
                {themeInfo.accent_hex}
              </div>
              <div className="text-[9.5px] text-white/50 truncate">
                {themeConfig.mode === 'wallpaper'
                  ? themeInfo.wallpaper_path
                    ? `Обои: ${fileBaseName(themeInfo.wallpaper_path)}`
                    : 'Автовыбор цвета обоев'
                  : themeConfig.mode === 'windows'
                    ? 'Системный акцент DWM'
                    : 'Пользовательский цвет'}
              </div>
            </div>
          </div>

          {themeConfig.mode === 'wallpaper' && (
            <button
              type="button"
              onClick={onRefreshWallpaper}
              className="no-drag h-6 px-2 rounded-lg bg-white/10 border border-white/15 text-[10.5px] text-white/90 flex items-center gap-1 hover:bg-white/15 transition-colors shrink-0"
            >
              <RefreshCw className="w-3 h-3" />
              <span>Обновить</span>
            </button>
          )}
        </div>

        <div className="pt-1.5 border-t border-white/[0.06] space-y-1.5">
          <div className="no-drag grid grid-cols-8 gap-1.5">
            {THEME_PRESETS.map((preset) => {
              const selected =
                themeConfig.mode === 'manual' &&
                themeConfig.accent_hex.toUpperCase() === preset.hex.toUpperCase()
              return (
                <button
                  key={preset.id}
                  type="button"
                  title={preset.name}
                  onClick={() => handleHexChange(preset.hex, preset.id)}
                  className={`h-5 rounded-md border transition-transform hover:scale-105 ${
                    selected ? 'border-white scale-105 ring-2 ring-white/30' : 'border-white/20'
                  }`}
                  style={{ backgroundColor: preset.hex }}
                />
              )
            })}
          </div>

          <div className="no-drag flex items-center gap-2">
            <input
              type="color"
              aria-label="Выбрать произвольный цвет"
              value={hexToRgbCsv(themeConfig.accent_hex) ? themeConfig.accent_hex : '#38BDF8'}
              onChange={(e) => handleHexChange(e.target.value, 'custom')}
              className="w-7 h-6 rounded-md bg-transparent border border-white/15 cursor-pointer p-0.5"
            />
            <input
              type="text"
              value={hexDraft}
              onChange={(e) => {
                const v = e.target.value
                setHexDraft(v)
                if (hexToRgbCsv(v)) {
                  handleHexChange(v, 'custom')
                }
              }}
              placeholder="#38BDF8"
              maxLength={7}
              className="flex-1 h-6 px-2 rounded-lg bg-white/[0.06] border border-white/10 text-[11px] text-white tabular-nums uppercase focus:outline-none focus:border-white/30"
            />
          </div>
        </div>
      </div>

      {/* Smooth Glass Sliders + Animation Speed + Hide From Taskbar */}
      <div className="glass-tile p-2.5 space-y-2.5 shrink-0">
        <div className="space-y-1">
          <div className="flex items-center justify-between text-[11px]">
            <span className="text-white/80">Прозрачность подложки</span>
            <span className="tabular-nums font-semibold text-white">{opacityPct}%</span>
          </div>
          <input
            type="range"
            min={50}
            max={90}
            step={1}
            value={opacityPct}
            onChange={(e) =>
              onUpdateTheme({
                ...themeConfig,
                glass_style: 'smooth',
                glass_opacity: Number(e.target.value) / 100,
              })
            }
            className="no-drag glass-slider"
          />
        </div>

        <div className="space-y-1">
          <div className="flex items-center justify-between text-[11px]">
            <span className="text-white/80">Оттенок стекла (Tint)</span>
            <span className="tabular-nums font-semibold text-white">{tintPct}%</span>
          </div>
          <input
            type="range"
            min={0}
            max={45}
            step={1}
            value={tintPct}
            onChange={(e) =>
              onUpdateTheme({
                ...themeConfig,
                glass_style: 'smooth',
                glass_tint: Number(e.target.value) / 100,
              })
            }
            className="no-drag glass-slider"
          />
        </div>

        <div className="space-y-1">
          <div className="flex items-center justify-between text-[11px]">
            <span className="text-white/80">Блюр стекла (обои)</span>
            <span className="tabular-nums font-semibold text-white">
              {glassBlur === 0 ? 'Выкл' : `${glassBlur} px`}
            </span>
          </div>
          <input
            type="range"
            min={0}
            max={48}
            step={2}
            value={glassBlur}
            onChange={(e) =>
              onUpdateTheme({
                ...themeConfig,
                glass_style: 'smooth',
                glass_blur: Number(e.target.value),
              })
            }
            className="no-drag glass-slider"
          />
        </div>

        {/* Animation Speed Presets */}
        <div className="pt-1 border-t border-white/[0.06] space-y-1">
          <div className="flex items-center justify-between text-[11px]">
            <span className="flex items-center gap-1.5 text-white/80">
              <Gauge className="w-3.5 h-3.5 text-white/55" />
              <span>Скорость анимаций</span>
            </span>
            <span className="tabular-nums text-[10px] text-white/55">
              {ANIM_SPEED_PRESETS.find((p) => p.value === animSpeed)?.title || `${animSpeed}x`}
            </span>
          </div>
          <div className="no-drag grid grid-cols-4 gap-1 p-1 rounded-[10px] bg-white/[0.04] border border-white/[0.06]">
            {ANIM_SPEED_PRESETS.map((preset) => {
              const selected = animSpeed === preset.value
              return (
                <button
                  key={preset.label}
                  type="button"
                  title={preset.title}
                  onClick={() =>
                    onUpdateTheme(
                      { ...themeConfig, glass_style: 'smooth', anim_speed: preset.value },
                      true,
                    )
                  }
                  className={`h-6 rounded-[7px] text-[10.5px] font-medium tabular-nums transition-all ${
                    selected ? 'text-white' : 'text-white/55 hover:text-white/85'
                  }`}
                  style={
                    selected
                      ? {
                          background: 'rgba(var(--accent-rgb), 0.28)',
                          border: '1px solid rgba(var(--accent-rgb), 0.4)',
                        }
                      : { border: '1px solid transparent' }
                  }
                >
                  {preset.label}
                </button>
              )
            })}
          </div>
        </div>

        {/* Hide From Taskbar Toggle */}
        <button
          type="button"
          onClick={() =>
            onUpdateTheme(
              {
                ...themeConfig,
                glass_style: 'smooth',
                hide_from_taskbar: !themeConfig.hide_from_taskbar,
              },
              true,
            )
          }
          className="no-drag w-full pt-1.5 border-t border-white/[0.06] flex items-center justify-between gap-2 text-left"
        >
          <div className="flex items-center gap-2 min-w-0">
            <EyeOff className="w-3.5 h-3.5 text-white/60 shrink-0" />
            <div className="min-w-0">
              <div className="text-[11px] font-medium text-white/90">Скрывать из панели задач</div>
              <div className="text-[9.5px] text-white/45">Только рабочий стол и трей</div>
            </div>
          </div>
          <span
            className={`w-8 h-4.5 rounded-full p-0.5 transition-colors flex items-center shrink-0 ${
              themeConfig.hide_from_taskbar ? 'bg-emerald-500/45 justify-end' : 'bg-white/15 justify-start'
            }`}
          >
            <span className="w-3.5 h-3.5 rounded-full bg-white shadow" />
          </span>
        </button>
      </div>

      {/* Windows Task Scheduler Autostart */}
      <div className="glass-tile p-2.5 space-y-1.5 shrink-0">
        <div className="flex items-center justify-between gap-2">
          <span className="flex items-center gap-1.5 text-[11px] font-medium text-white/90">
            <Power className="w-3.5 h-3.5 text-white/60 shrink-0" />
            <span>Автозапуск с Windows</span>
          </span>
          <span className="text-[9.5px] text-white/45">Планировщик заданий</span>
        </div>

        <div className="no-drag grid grid-cols-3 gap-1 p-1 rounded-[10px] bg-white/[0.04] border border-white/[0.06]">
          {AUTOSTART_OPTIONS.map((opt) => {
            const selected = autostartMode === opt.value
            return (
              <button
                key={opt.value}
                type="button"
                disabled={autostartBusy}
                title={opt.hint}
                onClick={() => onChangeAutostartMode(opt.value)}
                className={`h-6 px-1 rounded-[7px] text-[10px] font-medium truncate transition-all disabled:opacity-50 ${
                  selected ? 'text-white' : 'text-white/55 hover:text-white/85'
                }`}
                style={
                  selected
                    ? {
                        background: 'rgba(var(--accent-rgb), 0.28)',
                        border: '1px solid rgba(var(--accent-rgb), 0.4)',
                      }
                    : { border: '1px solid transparent' }
                }
              >
                {opt.label}
              </button>
            )
          })}
        </div>

        {autostartError ? (
          <div className="text-[10px] text-rose-300/95 leading-snug">{autostartError}</div>
        ) : (
          <div className="text-[9.5px] text-white/45 leading-snug">
            {AUTOSTART_OPTIONS.find((o) => o.value === autostartMode)?.hint}
          </div>
        )}
      </div>
    </div>
  )
}

function ModeButton({
  active,
  icon,
  label,
  onClick,
}: {
  active: boolean
  icon: React.ReactNode
  label: string
  onClick: () => void
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={`h-7 rounded-[9px] text-[11px] font-medium flex items-center justify-center gap-1.5 transition-all ${
        active
          ? 'text-white shadow-sm'
          : 'text-white/55 hover:text-white/85 hover:bg-white/[0.04]'
      }`}
      style={
        active
          ? {
              background: 'rgba(var(--accent-rgb), 0.28)',
              border: '1px solid rgba(var(--accent-rgb), 0.4)',
            }
          : { border: '1px solid transparent' }
      }
    >
      {icon}
      <span>{label}</span>
    </button>
  )
}
