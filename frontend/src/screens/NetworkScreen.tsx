import {
  Activity,
  ArrowDown,
  ArrowUp,
  Globe,
  Loader2,
  Play,
  Radio,
  RefreshCw,
  Square,
  Swords,
} from 'lucide-react'
import { formatMbps, formatMs, httpsColorClass, pickDisplayRTT, rttColorClass } from '../lib/format'
import type {
  PingStats,
  ServiceResult,
  StressVerdictCode,
  TrafficSample,
  ValorantResult,
  ValorantServer,
  ValorantStressServer,
  ValorantStressSnapshot,
} from '../types/api'

interface NetworkScreenProps {
  traffic: TrafficSample
  valorant: ValorantResult[]
  configuredValorant: ValorantServer[]
  generalPing: PingStats | null
  services: ServiceResult[]
  customDomains: ServiceResult[]
  configuredDomains: string[]
  measuring: boolean
  stressDuration: 60 | 90
  stressSnapshot: ValorantStressSnapshot | null
  liveStrategyLabel: string
  liveZapretActive: boolean
  onMeasureValorant: () => void
  onChangeStressDuration: (sec: 60 | 90) => void
  onStartStress: () => void
  onStopStress: () => void
}

const SPARKLINE_SLOTS = 60
const SPARKLINE_W = 300
const SPARKLINE_H = 22

export function NetworkScreen({
  traffic,
  valorant,
  configuredValorant,
  generalPing,
  services,
  customDomains,
  configuredDomains,
  measuring,
  stressDuration,
  stressSnapshot,
  liveStrategyLabel,
  liveZapretActive,
  onMeasureValorant,
  onChangeStressDuration,
  onStartStress,
  onStopStress,
}: NetworkScreenProps) {
  const safeValorant = Array.isArray(valorant) ? valorant : []
  const safeConfiguredValorant = Array.isArray(configuredValorant) ? configuredValorant : []
  const safeServices = Array.isArray(services) ? services : []
  const safeCustomDomains = Array.isArray(customDomains) ? customDomains : []
  const safeConfiguredDomains = Array.isArray(configuredDomains) ? configuredDomains : []
  const rawStressServers = Array.isArray(stressSnapshot?.servers) ? stressSnapshot.servers : []

  let bestID = ''
  let bestAvg = Number.POSITIVE_INFINITY
  for (const v of safeValorant) {
    if (v.stats.received > 0 && v.stats.avg_ms < bestAvg) {
      bestAvg = v.stats.avg_ms
      bestID = v.id
    }
  }

  const stressRunning = Boolean(stressSnapshot?.running)
  const hasStressData = Boolean(
    stressSnapshot &&
      (stressSnapshot.running || rawStressServers.some((srv) => srv.sent > 0)),
  )

  const displayTotalSec = hasStressData && stressSnapshot ? stressSnapshot.totalSec : stressDuration
  const displayElapsedSec =
    hasStressData && stressSnapshot ? Math.min(stressSnapshot.elapsedSec, displayTotalSec) : 0
  const stressProgressPct =
    displayTotalSec > 0 ? Math.min(100, Math.round((displayElapsedSec / displayTotalSec) * 100)) : 0

  const badgeStrategyLabel =
    hasStressData && stressSnapshot?.strategyLabel ? stressSnapshot.strategyLabel : liveStrategyLabel
  const badgeZapretActive =
    hasStressData && stressSnapshot ? stressSnapshot.zapretActive : liveZapretActive

  const stressServers: ValorantStressServer[] =
    rawStressServers.length > 0
      ? rawStressServers
      : safeConfiguredValorant.map((srv) => ({
          id: srv.id,
          name: srv.name,
          region: srv.region,
          host: srv.host,
          sent: 0,
          lost: 0,
          lossPct: 0,
          currentMs: 0,
          minMs: 0,
          avgMs: 0,
          maxMs: 0,
          jitterMs: 0,
          spikes: 0,
          history: [],
          verdict: '',
          verdictCode: '',
        }))

  return (
    <div className="h-full flex flex-col gap-2.5 pr-1 min-h-0">
      {/* Real-Time Traffic Cards (GetIfTable2, active only while widget visible) */}
      <div className="grid grid-cols-2 gap-2 shrink-0">
        <div className="glass-tile px-3 py-2">
          <div className="flex items-center justify-between text-[10px] uppercase tracking-wider text-white/50">
            <span>NET UP</span>
            <ArrowUp className="w-3.5 h-3.5 text-amber-300" />
          </div>
          <div className="mt-1 flex items-baseline gap-1 tabular-nums">
            <span className="text-[19px] font-semibold text-white leading-none">
              {formatMbps(traffic.up_mbps)}
            </span>
            <span className="text-[10.5px] text-white/50">Mbps</span>
          </div>
        </div>

        <div className="glass-tile px-3 py-2">
          <div className="flex items-center justify-between text-[10px] uppercase tracking-wider text-white/50">
            <span>NET DOWN</span>
            <ArrowDown className="w-3.5 h-3.5 text-emerald-300" />
          </div>
          <div className="mt-1 flex items-baseline gap-1 tabular-nums">
            <span className="text-[19px] font-semibold text-white leading-none">
              {formatMbps(traffic.down_mbps)}
            </span>
            <span className="text-[10.5px] text-white/50">Mbps</span>
          </div>
        </div>
      </div>

      {/* Scrollable Body: Valorant 3 EU Servers + Stress Test + Services + Stability & Custom Domains */}
      <div
        data-scrollable="true"
        className="no-drag flex-1 min-h-0 overflow-y-auto glass-scroll space-y-2.5 pr-0.5"
      >
        {/* Valorant EU (3 Servers + Stress Test) */}
        <div className="glass-tile p-3">
          <div className="flex items-center justify-between mb-2">
            <div className="flex items-center gap-1.5">
              <Swords className="w-3.5 h-3.5 text-amber-400" />
              <span className="text-[11.5px] font-semibold text-white/90">
                Игровые серверы (Valorant EU)
              </span>
            </div>

            <button
              type="button"
              disabled={measuring || stressRunning}
              onClick={onMeasureValorant}
              className="h-6 px-2 rounded-lg bg-white/10 border border-white/10 text-[10.5px] text-white/85 flex items-center gap-1 hover:bg-white/15 transition-colors disabled:opacity-45"
            >
              {measuring ? (
                <Loader2 className="w-3 h-3 animate-spin" />
              ) : (
                <RefreshCw className="w-3 h-3" />
              )}
              <span>{measuring ? 'Замер...' : 'Перезамерить'}</span>
            </button>
          </div>

          <div className="grid grid-cols-[1.4fr_0.7fr_0.75fr_0.55fr] text-[9.5px] uppercase tracking-wider text-white/40 pb-1 border-b border-white/[0.06]">
            <span>Сервер</span>
            <span className="text-right">Пинг</span>
            <span className="text-right">Джиттер</span>
            <span className="text-right">Loss</span>
          </div>

          <div className="divide-y divide-white/[0.05]">
            {safeValorant.length === 0 ? (
              <div className="py-3 text-center text-[11px] text-white/45">
                Нажмите «Перезамерить» для ICMP-теста 3 серверов
              </div>
            ) : (
              safeValorant.map((srv) => {
                const isBest = srv.id === bestID
                const ok = srv.stats.received > 0
                return (
                  <div
                    key={srv.id}
                    className="py-1.5 grid grid-cols-[1.4fr_0.7fr_0.75fr_0.55fr] items-center text-[11px] tabular-nums"
                    title={`${srv.host} (${srv.stats.ip || 'ICMP'})`}
                  >
                    <div className="flex items-center gap-1.5 min-w-0">
                      <span
                        className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                          !ok
                            ? 'bg-rose-400'
                            : srv.stats.avg_ms <= 100
                              ? 'bg-emerald-400'
                              : srv.stats.avg_ms <= 150
                                ? 'bg-amber-400'
                                : 'bg-rose-400'
                        }`}
                      />
                      <span className="font-medium text-white/90 truncate">
                        {srv.name.replace(/^Valorant\s+/i, '')}
                      </span>
                      <span className="text-[9px] px-1 rounded bg-white/10 text-white/55 shrink-0">
                        {srv.region}
                      </span>
                      {isBest && (
                        <span className="text-[8.5px] px-1 rounded bg-emerald-500/20 text-emerald-300 border border-emerald-400/30 shrink-0">
                          TOP
                        </span>
                      )}
                    </div>
                    <span className={`text-right font-semibold ${rttColorClass(srv.stats.avg_ms, ok)}`}>
                      {ok ? `${Math.round(srv.stats.avg_ms)} мс` : '—'}
                    </span>
                    <span className="text-right text-white/60">
                      {ok ? `${srv.stats.jitter_ms.toFixed(1)} мс` : '—'}
                    </span>
                    <span
                      className={`text-right ${
                        srv.stats.loss_pct > 5
                          ? 'text-rose-300'
                          : srv.stats.loss_pct > 0
                            ? 'text-amber-300'
                            : 'text-emerald-300/90'
                      }`}
                    >
                      {srv.stats.loss_pct.toFixed(0)}%
                    </span>
                  </div>
                )
              })
            )}
          </div>

          {/* Valorant Long-Duration ICMP Stress Test (60s / 90s) */}
          <div className="mt-3 pt-2.5 border-t border-white/[0.07] space-y-2">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-1.5 min-w-0">
                <Activity className="w-3.5 h-3.5 text-sky-400 shrink-0" />
                <span className="text-[11px] font-semibold text-white/90">Стресс-тест</span>
                <span className="text-[9.5px] text-white/40 tabular-nums">250 мс · ICMP</span>
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                <div className="flex items-center p-0.5 rounded-lg bg-white/[0.05] border border-white/[0.08]">
                  {([60, 90] as const).map((sec) => {
                    const selected =
                      (stressRunning ? displayTotalSec : stressDuration) === sec
                    return (
                      <button
                        key={sec}
                        type="button"
                        disabled={stressRunning}
                        onClick={() => onChangeStressDuration(sec)}
                        className={`h-5 px-2 rounded-[6px] text-[10px] font-medium tabular-nums transition-colors disabled:opacity-60 ${
                          selected
                            ? 'bg-white/15 text-white'
                            : 'text-white/50 hover:text-white/85'
                        }`}
                      >
                        {sec}с
                      </button>
                    )
                  })}
                </div>

                {stressRunning ? (
                  <button
                    type="button"
                    onClick={onStopStress}
                    className="h-6 px-2.5 rounded-lg bg-rose-500/25 border border-rose-400/40 text-rose-200 text-[10.5px] font-medium flex items-center gap-1 hover:bg-rose-500/35 transition-colors"
                  >
                    <Square className="w-2.5 h-2.5 fill-current" />
                    <span>Стоп</span>
                  </button>
                ) : (
                  <button
                    type="button"
                    disabled={measuring}
                    onClick={onStartStress}
                    className="h-6 px-2.5 rounded-lg text-[10.5px] font-medium text-white flex items-center gap-1 border transition-all hover:brightness-110 disabled:opacity-45"
                    style={{
                      background: 'rgba(var(--accent-rgb), 0.25)',
                      borderColor: 'rgba(var(--accent-rgb), 0.45)',
                    }}
                  >
                    <Play className="w-2.5 h-2.5 fill-current" />
                    <span>Старт</span>
                  </button>
                )}
              </div>
            </div>

            {/* Active Strategy Badge + Time Progress Bar */}
            <div className="rounded-[10px] bg-white/[0.03] border border-white/[0.06] px-2.5 py-1.5 space-y-1.5">
              <div className="flex items-center justify-between gap-2 text-[10px]">
                <span
                  className={`px-1.5 py-0.5 rounded-md border font-medium truncate max-w-[205px] ${
                    badgeZapretActive
                      ? 'bg-emerald-500/15 border-emerald-400/30 text-emerald-200'
                      : 'bg-white/[0.06] border-white/10 text-white/65'
                  }`}
                  title={badgeStrategyLabel}
                >
                  {badgeStrategyLabel}
                </span>
                <span className="tabular-nums text-white/80 font-semibold shrink-0">
                  {displayElapsedSec} / {displayTotalSec} с
                </span>
              </div>
              <div className="w-full h-1 rounded-full bg-white/10 overflow-hidden">
                <div
                  className="h-full rounded-full transition-all duration-300"
                  style={{
                    width: `${stressProgressPct}%`,
                    backgroundColor: 'rgb(var(--accent-rgb))',
                  }}
                />
              </div>
            </div>

            {/* 3 Server Stress Telemetry Cards with 60-Packet Sparkline */}
            <div className="space-y-1.5">
              {stressServers.map((srv) => {
                const received = Math.max(0, srv.sent - srv.lost)
                const city = srv.name.replace(/^Valorant\s+/i, '')
                const hasSamples = srv.sent > 0
                return (
                  <div
                    key={srv.id}
                    className="rounded-[10px] bg-white/[0.03] border border-white/[0.06] px-2.5 py-1.5 space-y-1"
                    title={`${city} (${srv.host}) — мин ${Math.round(srv.minMs)} мс / ср ${Math.round(srv.avgMs)} мс / макс ${Math.round(srv.maxMs)} мс / джиттер ${srv.jitterMs.toFixed(1)} мс`}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-1.5 min-w-0">
                        <span className="text-[11px] font-medium text-white/90 truncate">
                          {city}
                        </span>
                        <span className="text-[9px] px-1 rounded bg-white/10 text-white/50 shrink-0">
                          {srv.region}
                        </span>
                        {hasSamples && srv.currentMs > 0 && (
                          <span className="text-[9.5px] text-white/45 tabular-nums">
                            {Math.round(srv.currentMs)} мс
                          </span>
                        )}
                      </div>

                      <StressVerdictBadge
                        running={stressRunning}
                        sent={srv.sent}
                        verdict={srv.verdict}
                        verdictCode={srv.verdictCode}
                      />
                    </div>

                    <div className="grid grid-cols-3 gap-1.5 text-[10px] tabular-nums">
                      <div className="flex items-center justify-between bg-white/[0.025] rounded px-1.5 py-0.5">
                        <span className="text-white/40">Avg/Max</span>
                        <span className={rttColorClass(srv.avgMs, received > 0)}>
                          {received > 0
                            ? `${Math.round(srv.avgMs)} / ${Math.round(srv.maxMs)}`
                            : '— / —'}
                        </span>
                      </div>
                      <div className="flex items-center justify-between bg-white/[0.025] rounded px-1.5 py-0.5">
                        <span className="text-white/40">Loss</span>
                        <span
                          className={
                            !hasSamples
                              ? 'text-white/50'
                              : srv.lossPct >= 1.0
                                ? 'text-rose-300 font-semibold'
                                : srv.lossPct > 0
                                  ? 'text-amber-300 font-semibold'
                                  : 'text-emerald-300'
                          }
                        >
                          {hasSamples ? `${srv.lossPct.toFixed(1)}%` : '0.0%'}
                        </span>
                      </div>
                      <div className="flex items-center justify-between bg-white/[0.025] rounded px-1.5 py-0.5">
                        <span className="text-white/40">Spikes</span>
                        <span
                          className={
                            !hasSamples
                              ? 'text-white/50'
                              : srv.spikes > 2
                                ? 'text-amber-300 font-semibold'
                                : 'text-emerald-300/90'
                          }
                        >
                          {srv.spikes}
                        </span>
                      </div>
                    </div>

                    <StressSparkline history={srv.history} avgMs={srv.avgMs} />
                  </div>
                )
              })}
            </div>
          </div>
        </div>

        {/* All Probed Services (Pure RTT + DPI TLS/UDP Verification) */}
        <div className="glass-tile p-3 space-y-1.5">
          <div className="flex items-center justify-between pb-1 border-b border-white/[0.06]">
            <div className="flex items-center gap-1.5">
              <Radio className="w-3.5 h-3.5 text-emerald-400" />
              <span className="text-[11.5px] font-semibold text-white/90">Сервисы (RTT + DPI)</span>
            </div>
            <span className="text-[9.5px] text-white/40 tabular-nums">≤100 / ≤150 мс</span>
          </div>

          {safeServices.length === 0 ? (
            <div className="py-2 text-center text-[11px] text-white/45">
              Запустите проверку на главном экране
            </div>
          ) : (
            <div className="divide-y divide-white/[0.05]">
              {safeServices.map((svc) => {
                const rtt = pickDisplayRTT(svc.rtt_ms, svc.latency_ms)
                return (
                  <div
                    key={svc.id}
                    className="py-1.5 flex items-center justify-between gap-2 text-[11px] tabular-nums"
                    title={
                      svc.ok
                        ? `Чистый RTT: ${formatMs(rtt)} | Полный TLS/HTTPS: ${formatMs(svc.latency_ms)}`
                        : svc.error || 'Недоступен'
                    }
                  >
                    <div className="flex items-center gap-2 min-w-0">
                      <span
                        className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                          svc.ok ? 'bg-emerald-400' : 'bg-rose-400'
                        }`}
                      />
                      <span className="text-white/90 font-medium truncate">{svc.name}</span>
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      {svc.ok ? (
                        <>
                          <span className={`font-semibold ${rttColorClass(rtt, true)}`}>
                            {formatMs(rtt)}
                          </span>
                          {svc.latency_ms > 0 && svc.id !== 'discord_voice' && (
                            <span
                              className={`text-[9.5px] ${httpsColorClass(svc.latency_ms, true)} opacity-75`}
                            >
                              /{Math.round(svc.latency_ms)}
                            </span>
                          )}
                        </>
                      ) : (
                        <span className="text-rose-300 font-semibold">FAIL</span>
                      )}
                    </div>
                  </div>
                )
              })}
            </div>
          )}
        </div>

        {/* General Stability (1.1.1.1) + Custom Domains */}
        <div className="glass-tile p-3 space-y-2">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-1.5">
              <Globe className="w-3.5 h-3.5 text-sky-400" />
              <span className="text-[11.5px] font-semibold text-white/90">1.1.1.1 и домены</span>
            </div>

            <div className="text-[11px] tabular-nums">
              {generalPing ? (
                <span className="text-white/75">
                  {generalPing.host}:{' '}
                  <strong className={`font-semibold ${rttColorClass(generalPing.avg_ms, generalPing.received > 0)}`}>
                    {generalPing.received > 0 ? `${Math.round(generalPing.avg_ms)} мс` : '—'}
                  </strong>{' '}
                  <span className={generalPing.loss_pct > 0 ? 'text-amber-300' : 'text-emerald-300'}>
                    ({generalPing.loss_pct.toFixed(0)}% loss)
                  </span>
                </span>
              ) : (
                <span className="text-white/40">1.1.1.1: —</span>
              )}
            </div>
          </div>

          <div className="space-y-1 pt-1 border-t border-white/[0.06]">
            {safeCustomDomains.length > 0
              ? safeCustomDomains.map((d) => {
                  const rtt = pickDisplayRTT(d.rtt_ms, d.latency_ms)
                  return (
                    <div
                      key={d.id}
                      className="flex items-center justify-between text-[11px] py-1 px-2 rounded-lg bg-white/[0.03]"
                      title={`TCP RTT: ${formatMs(rtt)} | HTTPS: ${formatMs(d.latency_ms)}`}
                    >
                      <div className="flex items-center gap-2 min-w-0">
                        <span
                          className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                            d.ok ? 'bg-emerald-400' : 'bg-rose-400'
                          }`}
                        />
                        <span className="text-white/85 truncate">{d.name}</span>
                      </div>
                      <span className={`tabular-nums text-[11px] font-medium shrink-0 ${rttColorClass(rtt, d.ok)}`}>
                        {d.ok ? formatMs(rtt) : 'FAIL'}
                      </span>
                    </div>
                  )
                })
              : safeConfiguredDomains.map((raw) => (
                  <div
                    key={raw}
                    className="flex items-center justify-between text-[11px] py-1 px-2 rounded-lg bg-white/[0.03]"
                  >
                    <span className="text-white/65 truncate">{raw}</span>
                    <span className="text-[10.5px] text-white/35 tabular-nums">Нет замера</span>
                  </div>
                ))}
          </div>
        </div>
      </div>
    </div>
  )
}

function StressVerdictBadge({
  running,
  sent,
  verdict,
  verdictCode,
}: {
  running: boolean
  sent: number
  verdict: string
  verdictCode: StressVerdictCode
}) {
  if (running) {
    return (
      <span className="px-1.5 py-0.5 rounded-md text-[9.5px] font-medium tabular-nums bg-white/[0.06] border border-white/10 text-white/65">
        {sent} пкт
      </span>
    )
  }

  if (sent === 0 || !verdictCode) {
    return (
      <span className="px-1.5 py-0.5 rounded-md text-[9.5px] font-medium tabular-nums bg-white/[0.04] border border-white/[0.06] text-white/35">
        —
      </span>
    )
  }

  const cls =
    verdictCode === 'clean'
      ? 'bg-emerald-500/20 text-emerald-300 border-emerald-400/35'
      : verdictCode === 'spikes'
        ? 'bg-amber-500/20 text-amber-300 border-amber-400/35'
        : 'bg-rose-500/20 text-rose-300 border-rose-400/35'

  return (
    <span className={`px-1.5 py-0.5 rounded-md text-[9.5px] font-semibold border ${cls}`}>
      {verdict}
    </span>
  )
}

function StressSparkline({ history, avgMs }: { history: number[]; avgMs: number }) {
  const safeHistory = Array.isArray(history) ? history : []
  const samples = safeHistory.slice(-SPARKLINE_SLOTS)
  const valid = samples.filter((v) => v >= 0)

  let minVal = valid.length > 0 ? Math.min(...valid) : 0
  let maxVal = valid.length > 0 ? Math.max(...valid) : 100
  if (maxVal - minVal < 25) {
    const center = valid.length > 0 ? (avgMs > 0 ? avgMs : (minVal + maxVal) / 2) : 50
    minVal = Math.max(0, center - 12.5)
    maxVal = minVal + 25
  } else {
    minVal = Math.max(0, minVal - 4)
    maxVal = maxVal + 4
  }

  const padX = 3
  const padY = 3
  const plotW = SPARKLINE_W - padX * 2
  const plotH = SPARKLINE_H - padY * 2
  const denom = Math.max(1, SPARKLINE_SLOTS - 1)
  const range = Math.max(1, maxVal - minVal)

  const xAt = (idx: number) => padX + (idx / denom) * plotW
  const yAt = (ms: number) => padY + (1 - Math.min(1, Math.max(0, (ms - minVal) / range))) * plotH

  // Build continuous polyline segments broken at lost packets (-1).
  const segments: string[] = []
  let currentPts: string[] = []
  const lossXs: number[] = []
  const spikePts: { x: number; y: number }[] = []

  for (let i = 0; i < samples.length; i++) {
    const val = samples[i]
    const x = xAt(i)
    if (val < 0) {
      if (currentPts.length > 0) {
        segments.push(currentPts.join(' '))
        currentPts = []
      }
      lossXs.push(x)
      continue
    }

    const y = yAt(val)
    currentPts.push(`${x.toFixed(1)},${y.toFixed(1)}`)
    if ((avgMs > 0 && val > avgMs + 20) || val > 120) {
      spikePts.push({ x, y })
    }
  }
  if (currentPts.length > 0) {
    segments.push(currentPts.join(' '))
  }

  return (
    <div className="w-full h-[22px] rounded-md bg-black/25 border border-white/[0.04] overflow-hidden">
      <svg
        viewBox={`0 0 ${SPARKLINE_W} ${SPARKLINE_H}`}
        preserveAspectRatio="none"
        className="w-full h-full block"
      >
        <line
          x1={padX}
          y1={SPARKLINE_H / 2}
          x2={SPARKLINE_W - padX}
          y2={SPARKLINE_H / 2}
          stroke="rgba(255,255,255,0.06)"
          strokeWidth="1"
          strokeDasharray="2 3"
        />

        {segments.map((pts, idx) =>
          pts.includes(' ') ? (
            <polyline
              key={idx}
              fill="none"
              stroke="rgb(var(--accent-rgb))"
              strokeOpacity="0.88"
              strokeWidth="1.4"
              strokeLinecap="round"
              strokeLinejoin="round"
              points={pts}
            />
          ) : (
            (() => {
              const [cx, cy] = pts.split(',')
              return (
                <circle
                  key={idx}
                  cx={cx}
                  cy={cy}
                  r="1.2"
                  fill="rgb(var(--accent-rgb))"
                  fillOpacity="0.88"
                />
              )
            })()
          ),
        )}

        {lossXs.map((x, idx) => (
          <line
            key={`loss-${idx}`}
            x1={x}
            y1={2}
            x2={x}
            y2={SPARKLINE_H - 2}
            stroke="#FB7185"
            strokeWidth="1.8"
            strokeLinecap="round"
          />
        ))}

        {spikePts.map((pt, idx) => (
          <circle
            key={`spike-${idx}`}
            cx={pt.x}
            cy={pt.y}
            r="2.1"
            fill="#FBBF24"
            stroke="rgba(14, 16, 22, 0.85)"
            strokeWidth="0.6"
          />
        ))}
      </svg>
    </div>
  )
}
