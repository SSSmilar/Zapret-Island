import { ArrowDown, ArrowUp, Globe, Loader2, Radio, RefreshCw, Swords } from 'lucide-react'
import { formatMbps, formatMs, httpsColorClass, pickDisplayRTT, rttColorClass } from '../lib/format'
import type { PingStats, ServiceResult, TrafficSample, ValorantResult } from '../types/api'

interface NetworkScreenProps {
  traffic: TrafficSample
  valorant: ValorantResult[]
  generalPing: PingStats | null
  services: ServiceResult[]
  customDomains: ServiceResult[]
  configuredDomains: string[]
  measuring: boolean
  onMeasureValorant: () => void
}

export function NetworkScreen({
  traffic,
  valorant,
  generalPing,
  services,
  customDomains,
  configuredDomains,
  measuring,
  onMeasureValorant,
}: NetworkScreenProps) {
  let bestID = ''
  let bestAvg = Number.POSITIVE_INFINITY
  for (const v of valorant) {
    if (v.stats.received > 0 && v.stats.avg_ms < bestAvg) {
      bestAvg = v.stats.avg_ms
      bestID = v.id
    }
  }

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

      {/* Scrollable Body: Valorant 5 EU Servers + All Services + Stability & Custom Domains */}
      <div
        data-scrollable="true"
        className="no-drag flex-1 min-h-0 overflow-y-auto glass-scroll space-y-2.5 pr-0.5"
      >
        {/* Valorant EU (5 Servers) */}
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
              disabled={measuring}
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
            {valorant.length === 0 ? (
              <div className="py-3 text-center text-[11px] text-white/45">
                Нажмите «Перезамерить» для ICMP-теста 5 серверов
              </div>
            ) : (
              valorant.map((srv) => {
                const isBest = srv.id === bestID
                const ok = srv.stats.received > 0
                return (
                  <div
                    key={srv.id}
                    className="py-1.5 grid grid-cols-[1.4fr_0.7fr_0.75fr_0.55fr] items-center text-[11px] tabular-nums"
                    title={`${srv.host} (${srv.stats.ip || 'DNS'})`}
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

          {services.length === 0 ? (
            <div className="py-2 text-center text-[11px] text-white/45">
              Запустите проверку на главном экране
            </div>
          ) : (
            <div className="divide-y divide-white/[0.05]">
              {services.map((svc) => {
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
            {customDomains.length > 0
              ? customDomains.map((d) => {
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
              : configuredDomains.map((raw) => (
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
