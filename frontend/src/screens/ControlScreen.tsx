import {
  Activity,
  AlertTriangle,
  CheckCircle2,
  Gamepad2,
  Headphones,
  Loader2,
  Music,
  Power,
  Shield,
  SlidersHorizontal,
  Youtube,
} from 'lucide-react'
import { motion } from 'framer-motion'
import { formatMs, formatUptime, pickDisplayRTT, rttColorClass } from '../lib/format'
import type { Report, RunnerStatus, ServiceResult, TweaksStatus } from '../types/api'

interface ControlScreenProps {
  status: RunnerStatus
  activeLabel: string
  uptimeSec: number
  latestReport: Report | null
  tweaks: TweaksStatus
  checking: boolean
  toggling: boolean
  togglingTweak: 'spotify' | 'gamefilter' | null
  benchRunning: boolean
  onToggleActive: () => void
  onCheckCurrent: () => void
  onToggleSpotifyFix: () => void
  onToggleGameFilter: () => void
}

function findService(report: Report | null, id: string): ServiceResult | undefined {
  return report?.services?.find((s) => s.id === id)
}

export function ControlScreen({
  status,
  activeLabel,
  uptimeSec,
  latestReport,
  tweaks,
  checking,
  toggling,
  togglingTweak,
  benchRunning,
  onToggleActive,
  onCheckCurrent,
  onToggleSpotifyFix,
  onToggleGameFilter,
}: ControlScreenProps) {
  const bestVal =
    latestReport?.valorant?.find((v) => v.id === latestReport.best_valorant) ??
    latestReport?.valorant?.find((v) => v.stats.received > 0)

  const discordBothOK = Boolean(latestReport?.discord_web.ok && latestReport?.discord_voice.ok)
  const discordPartial = Boolean(
    latestReport && (latestReport.discord_web.ok || latestReport.discord_voice.ok),
  )

  const ytRTT = latestReport
    ? pickDisplayRTT(latestReport.youtube.rtt_ms, latestReport.youtube.latency_ms)
    : 0
  const dwRTT = latestReport
    ? pickDisplayRTT(latestReport.discord_web.rtt_ms, latestReport.discord_web.latency_ms)
    : 0
  const dvRTT = latestReport
    ? pickDisplayRTT(latestReport.discord_voice.rtt_ms, latestReport.discord_voice.latency_ms)
    : 0
  const riotRTT = latestReport
    ? pickDisplayRTT(latestReport.riot_auth.rtt_ms, latestReport.riot_auth.latency_ms)
    : 0

  const spWeb = findService(latestReport, 'spotify_web')
  const spCovers = findService(latestReport, 'spotify_covers')
  const spPlaylist = findService(latestReport, 'spotify_playlist_cdn')
  const hasSpotifyData = Boolean(spWeb || spCovers || spPlaylist)
  const spWebRTT = spWeb ? pickDisplayRTT(spWeb.rtt_ms, spWeb.latency_ms) : 0
  const spCdnOK = Boolean(spCovers?.ok && spPlaylist?.ok)
  const spCdnPartial = Boolean(spCovers?.ok || spPlaylist?.ok)
  const spAllOK = Boolean(spWeb?.ok && spCdnOK)
  const spAnyOK = Boolean(spWeb?.ok || spCdnPartial)

  return (
    <div className="h-full flex flex-col justify-between gap-1.5 pr-1 overflow-y-auto glass-scroll">
      {/* Main Hero Kill Switch Card */}
      <div className="glass-tile-accent px-3 py-2 flex items-center justify-between gap-3">
        <div className="min-w-0 flex-1">
          <div className="text-[9.5px] uppercase tracking-wider text-white/50 font-medium">
            Активная стратегия
          </div>
          <div className="text-[14px] font-semibold text-white truncate mt-0.5">
            {activeLabel || 'Не выбрана'}
          </div>
          <div className="text-[10px] text-white/60 mt-0.5 flex items-center gap-1.5">
            <span
              className={`inline-block w-2 h-2 rounded-full ${
                status.running
                  ? status.win_divert.running
                    ? 'bg-emerald-400'
                    : 'bg-amber-400'
                  : 'bg-rose-500'
              }`}
            />
            <span>
              {status.running
                ? status.win_divert.running
                  ? 'Обход активен'
                  : 'Запуск драйвера...'
                : 'Защита отключена'}
            </span>
          </div>
        </div>

        <motion.button
          type="button"
          whileTap={{ scale: 0.94 }}
          disabled={toggling || benchRunning}
          onClick={onToggleActive}
          className={`no-drag shrink-0 w-13 h-13 w-[52px] h-[52px] rounded-2xl flex flex-col items-center justify-center gap-0.5 border transition-all disabled:opacity-50 ${
            status.running
              ? 'bg-emerald-500/20 border-emerald-400/45 text-emerald-300 shadow-[0_0_24px_rgba(16,185,129,0.28)]'
              : 'bg-white/10 border-white/15 text-white/80 hover:bg-white/15'
          }`}
          title={status.running ? 'Остановить' : 'Запустить стратегию'}
        >
          {toggling ? (
            <Loader2 className="w-4 h-4 animate-spin" />
          ) : (
            <Power className="w-4 h-4" />
          )}
          <span className="text-[9px] font-semibold tracking-wider uppercase">
            {status.running ? 'ВКЛ' : 'ВЫКЛ'}
          </span>
        </motion.button>
      </div>

      {/* Compact System Badges: winws / winws2 & WinDivert */}
      <div className="grid grid-cols-2 gap-2">
        <div className="glass-tile px-2.5 py-1.5 flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <Activity className="w-3.5 h-3.5 text-white/55 shrink-0" />
            <div className="min-w-0">
              <div className="text-[9px] text-white/45 uppercase tracking-wide">
                {status.binary_name || 'winws.exe'}
              </div>
              <div className="text-[11px] font-medium text-white/90 tabular-nums truncate">
                {status.running ? `PID ${status.pid}` : 'Остановлен'}
              </div>
            </div>
          </div>
          {status.running && (
            <span className="text-[9.5px] text-emerald-300/90 tabular-nums font-medium shrink-0">
              {formatUptime(uptimeSec)}
            </span>
          )}
        </div>

        <div className="glass-tile px-2.5 py-1.5 flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 min-w-0">
            <Shield className="w-3.5 h-3.5 text-white/55 shrink-0" />
            <div className="min-w-0">
              <div className="text-[9px] text-white/45 uppercase tracking-wide">WinDivert</div>
              <div className="text-[11px] font-medium text-white/90 truncate">
                {status.win_divert.state || 'Stopped'}
              </div>
            </div>
          </div>
          <span
            className={`w-2 h-2 rounded-full shrink-0 ${
              status.win_divert.running
                ? 'bg-emerald-400'
                : status.win_divert.installed
                  ? 'bg-amber-400'
                  : 'bg-white/25'
            }`}
          />
        </div>
      </div>

      {/* Quick Tweaks: Spotify CDN Fix & Game Filter */}
      <div className="grid grid-cols-2 gap-2">
        <button
          type="button"
          disabled={togglingTweak !== null || benchRunning}
          onClick={onToggleSpotifyFix}
          title="Добавляет/удаляет домены Spotify и CDN обложек в активный hostlist и перезапускает стратегию"
          className={`no-drag px-2.5 py-1.5 rounded-[12px] border flex items-center justify-between gap-1.5 text-left transition-colors disabled:opacity-50 ${
            tweaks.spotify_fix
              ? 'glass-tile-accent text-white'
              : 'glass-tile text-white/75 hover:bg-white/[0.07]'
          }`}
        >
          <div className="flex items-center gap-1.5 min-w-0">
            {togglingTweak === 'spotify' ? (
              <Loader2 className="w-3.5 h-3.5 animate-spin shrink-0" />
            ) : (
              <Music className="w-3.5 h-3.5 shrink-0 text-emerald-400" />
            )}
            <div className="min-w-0">
              <div className="text-[11px] font-medium leading-tight truncate">Фикс Spotify</div>
              <div className="text-[9px] text-white/45 leading-tight truncate">обложки / CDN</div>
            </div>
          </div>
          <span
            className={`w-2 h-2 rounded-full shrink-0 ${
              tweaks.spotify_fix ? 'bg-emerald-400' : 'bg-white/20'
            }`}
          />
        </button>

        <button
          type="button"
          disabled={togglingTweak !== null || benchRunning}
          onClick={onToggleGameFilter}
          title="Включает/отключает порты 1024-65535 (utils/game_filter.enabled) и перезапускает стратегию"
          className={`no-drag px-2.5 py-1.5 rounded-[12px] border flex items-center justify-between gap-1.5 text-left transition-colors disabled:opacity-50 ${
            tweaks.game_filter
              ? 'glass-tile-accent text-white'
              : 'glass-tile text-white/75 hover:bg-white/[0.07]'
          }`}
        >
          <div className="flex items-center gap-1.5 min-w-0">
            {togglingTweak === 'gamefilter' ? (
              <Loader2 className="w-3.5 h-3.5 animate-spin shrink-0" />
            ) : (
              <SlidersHorizontal className="w-3.5 h-3.5 shrink-0 text-amber-300" />
            )}
            <div className="min-w-0">
              <div className="text-[11px] font-medium leading-tight truncate">Game Filter</div>
              <div className="text-[9px] text-white/45 tabular-nums leading-tight truncate">
                {tweaks.game_filter ? '1024-65535' : 'Выкл (12)'}
              </div>
            </div>
          </div>
          <span
            className={`w-2 h-2 rounded-full shrink-0 ${
              tweaks.game_filter ? 'bg-emerald-400' : 'bg-white/20'
            }`}
          />
        </button>
      </div>

      {/* Error Banner (if any) */}
      {status.last_error && (
        <div className="rounded-[10px] bg-rose-500/15 border border-rose-400/30 px-2.5 py-1 flex items-center gap-2 text-[10px] text-rose-200">
          <AlertTriangle className="w-3 h-3 shrink-0 text-rose-400" />
          <span className="truncate">{status.last_error}</span>
        </div>
      )}

      {/* Quick Key Service Indicators (Pure RTT + DPI Status) */}
      <div className="space-y-1">
        <div className="flex items-center justify-between px-0.5">
          <span className="text-[9.5px] uppercase tracking-wider text-white/45 font-medium">
            Быстрая сводка (RTT)
          </span>
          {latestReport && (
            <span className="text-[9.5px] text-white/45 tabular-nums">
              {latestReport.timestamp_text}
            </span>
          )}
        </div>

        {/* YouTube */}
        <div
          className="glass-tile px-2.5 py-1.5 flex items-center justify-between"
          title={
            latestReport
              ? `TCP RTT: ${formatMs(ytRTT)} | Полный HTTPS: ${formatMs(latestReport.youtube.latency_ms)}`
              : undefined
          }
        >
          <div className="flex items-center gap-2 min-w-0">
            <Youtube className="w-3.5 h-3.5 text-rose-400 shrink-0" />
            <span className="text-[11.5px] font-medium text-white/90">YouTube</span>
          </div>
          <div className="flex items-center gap-2 tabular-nums text-[10.5px]">
            {latestReport ? (
              <>
                <span className={rttColorClass(ytRTT, latestReport.youtube.ok)}>
                  {latestReport.youtube.ok ? formatMs(ytRTT) : '—'}
                </span>
                <StatusPill ok={latestReport.youtube.ok} />
              </>
            ) : (
              <span className="text-white/35">Нет замера</span>
            )}
          </div>
        </div>

        {/* Discord Web + Voice UDP */}
        <div
          className="glass-tile px-2.5 py-1 flex items-center justify-between"
          title={
            latestReport
              ? `Web TCP RTT: ${formatMs(dwRTT)} (HTTPS ${formatMs(latestReport.discord_web.latency_ms)}) | Voice UDP: ${formatMs(dvRTT)}`
              : undefined
          }
        >
          <div className="flex items-center gap-2 min-w-0">
            <Headphones className="w-3.5 h-3.5 text-indigo-400 shrink-0" />
            <div className="min-w-0">
              <div className="text-[11.5px] font-medium text-white/90 leading-tight">Discord</div>
              {latestReport && (
                <div className="text-[9.5px] text-white/50 tabular-nums leading-tight">
                  Web{' '}
                  <span className={rttColorClass(dwRTT, latestReport.discord_web.ok)}>
                    {latestReport.discord_web.ok ? formatMs(dwRTT) : 'ERR'}
                  </span>{' '}
                  · Voice{' '}
                  <span className={rttColorClass(dvRTT, latestReport.discord_voice.ok)}>
                    {latestReport.discord_voice.ok ? formatMs(dvRTT) : 'ERR'}
                  </span>
                </div>
              )}
            </div>
          </div>
          <div className="flex items-center gap-2 tabular-nums text-[10.5px]">
            {latestReport ? (
              <StatusPill ok={discordBothOK} warn={!discordBothOK && discordPartial} />
            ) : (
              <span className="text-white/35">Нет замера</span>
            )}
          </div>
        </div>

        {/* Spotify Web + Covers CDN */}
        <div
          className="glass-tile px-2.5 py-1 flex items-center justify-between"
          title={
            hasSpotifyData
              ? `Web: ${spWeb?.ok ? formatMs(spWebRTT) : 'ERR'} | i.scdn.co: ${spCovers?.ok ? formatMs(pickDisplayRTT(spCovers.rtt_ms, spCovers.latency_ms)) : 'ERR'} | Playlist CDN: ${spPlaylist?.ok ? formatMs(pickDisplayRTT(spPlaylist.rtt_ms, spPlaylist.latency_ms)) : 'ERR'}`
              : undefined
          }
        >
          <div className="flex items-center gap-2 min-w-0">
            <Music className="w-3.5 h-3.5 text-emerald-400 shrink-0" />
            <div className="min-w-0">
              <div className="text-[11.5px] font-medium text-white/90 leading-tight">Spotify</div>
              {hasSpotifyData && (
                <div className="text-[9.5px] text-white/50 tabular-nums leading-tight">
                  Web{' '}
                  <span className={rttColorClass(spWebRTT, Boolean(spWeb?.ok))}>
                    {spWeb?.ok ? formatMs(spWebRTT) : 'ERR'}
                  </span>{' '}
                  · CDN{' '}
                  <span
                    className={
                      spCdnOK
                        ? 'text-emerald-300'
                        : spCdnPartial
                          ? 'text-amber-300'
                          : 'text-rose-300'
                    }
                  >
                    {spCdnOK ? 'OK' : spCdnPartial ? 'ЧАСТ.' : 'ERR'}
                  </span>
                </div>
              )}
            </div>
          </div>
          <div className="flex items-center gap-2 tabular-nums text-[10.5px]">
            {hasSpotifyData ? (
              <StatusPill ok={spAllOK} warn={!spAllOK && spAnyOK} />
            ) : (
              <span className="text-white/35">Нет замера</span>
            )}
          </div>
        </div>

        {/* Riot Auth + Best Valorant Server */}
        <div
          className="glass-tile px-2.5 py-1 flex items-center justify-between"
          title={
            latestReport
              ? `Riot Auth TCP RTT: ${formatMs(riotRTT)} (HTTPS ${formatMs(latestReport.riot_auth.latency_ms)})`
              : undefined
          }
        >
          <div className="flex items-center gap-2 min-w-0">
            <Gamepad2 className="w-3.5 h-3.5 text-amber-400 shrink-0" />
            <div className="min-w-0">
              <div className="text-[11.5px] font-medium text-white/90 leading-tight">
                Riot Auth & Valorant
              </div>
              {latestReport && (
                <div className="text-[9.5px] text-white/50 tabular-nums leading-tight truncate">
                  {bestVal ? (
                    <>
                      Лучший: {bestVal.name.replace(/^Valorant\s+/i, '')}{' '}
                      <span className={rttColorClass(bestVal.stats.avg_ms, bestVal.stats.received > 0)}>
                        ({Math.round(bestVal.stats.avg_ms)} мс)
                      </span>
                    </>
                  ) : (
                    'Valorant недоступен'
                  )}
                </div>
              )}
            </div>
          </div>
          <div className="flex items-center gap-2 tabular-nums text-[10.5px]">
            {latestReport ? (
              <>
                <span className={rttColorClass(riotRTT, latestReport.riot_auth.ok)}>
                  {latestReport.riot_auth.ok ? formatMs(riotRTT) : '—'}
                </span>
                <StatusPill ok={latestReport.riot_auth.ok} />
              </>
            ) : (
              <span className="text-white/35">Нет замера</span>
            )}
          </div>
        </div>
      </div>

      {/* Check Current Strategy Button */}
      <button
        type="button"
        disabled={checking || benchRunning}
        onClick={onCheckCurrent}
        className="no-drag w-full h-8 rounded-[12px] font-medium text-[11.5px] text-white flex items-center justify-center gap-2 transition-all border border-white/15 hover:brightness-110 active:scale-[0.99] disabled:opacity-50"
        style={{
          background: 'linear-gradient(135deg, rgba(var(--accent-rgb), 0.34), rgba(var(--accent-rgb), 0.16))',
          borderColor: 'rgba(var(--accent-rgb), 0.45)',
        }}
      >
        {checking ? (
          <>
            <Loader2 className="w-3.5 h-3.5 animate-spin" />
            <span>Проверка сервисов...</span>
          </>
        ) : (
          <>
            <CheckCircle2 className="w-3.5 h-3.5" />
            <span>Проверить текущую</span>
          </>
        )}
      </button>
    </div>
  )
}

function StatusPill({ ok, warn }: { ok: boolean; warn?: boolean }) {
  if (ok) {
    return (
      <span className="px-2 py-0.5 rounded-full text-[9px] font-semibold bg-emerald-500/20 text-emerald-300 border border-emerald-400/30">
        OK
      </span>
    )
  }
  if (warn) {
    return (
      <span className="px-2 py-0.5 rounded-full text-[9px] font-semibold bg-amber-500/20 text-amber-300 border border-amber-400/30">
        ЧАСТ.
      </span>
    )
  }
  return (
    <span className="px-2 py-0.5 rounded-full text-[9px] font-semibold bg-rose-500/20 text-rose-300 border border-rose-400/30">
      FAIL
    </span>
  )
}
