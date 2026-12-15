import { motion } from 'framer-motion'
import { Maximize2, Power } from 'lucide-react'
import { GlassBackdrop } from './GlassBackdrop'
import type { RunnerStatus, WindowLayout } from '../types/api'

interface PillViewProps {
  status: RunnerStatus
  activeLabel: string
  isVisible: boolean
  busy: boolean
  animScale: number
  wallpaperUrl: string
  windowLayout: WindowLayout
  glassBlur: number
  onExpand: () => void
  onToggleActive: () => void
}

export function PillView({
  status,
  activeLabel,
  isVisible,
  busy,
  animScale,
  wallpaperUrl,
  windowLayout,
  glassBlur,
  onExpand,
  onToggleActive,
}: PillViewProps) {
  const isHealthy = status.running && status.win_divert.running
  const isWarn = (status.running && !status.win_divert.running) || Boolean(status.last_error)

  const dotColor = isHealthy
    ? 'bg-emerald-400 shadow-[0_0_10px_rgba(52,211,153,0.85)]'
    : isWarn
      ? 'bg-amber-400 shadow-[0_0_10px_rgba(251,191,36,0.85)]'
      : 'bg-rose-500 shadow-[0_0_8px_rgba(244,63,94,0.65)]'

  const subText = status.running
    ? status.win_divert.running
      ? `PID ${status.pid}`
      : 'Запуск...'
    : status.last_error
      ? 'Ошибка'
      : 'Остановлен'

  return (
    <motion.div
      layoutId="zapret-island-shell"
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      exit={{ opacity: 0 }}
      transition={
        animScale === 0
          ? { duration: 0 }
          : { duration: 0.14 * animScale, ease: 'easeOut' }
      }
      className="glass-surface drag-region relative overflow-hidden w-full h-full m-0 rounded-full px-3.5 flex items-center justify-between gap-2.5 cursor-pointer"
      onClick={onExpand}
    >
      <GlassBackdrop wallpaperUrl={wallpaperUrl} layout={windowLayout} blurPx={glassBlur} />

      <div className="relative z-10 flex items-center gap-2.5 min-w-0 flex-1">
        <span className="relative flex h-2.5 w-2.5 shrink-0">
          {isHealthy && isVisible && (
            <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-emerald-400 opacity-55" />
          )}
          <span className={`relative inline-flex rounded-full h-2.5 w-2.5 ${dotColor}`} />
        </span>

        <div className="min-w-0 flex-1">
          <div className="text-[12.5px] font-semibold text-white/95 truncate leading-tight">
            {activeLabel || 'Не выбрана'}
          </div>
          <div className="text-[10.5px] text-white/50 tabular-nums truncate leading-tight mt-0.5">
            {subText}
          </div>
        </div>
      </div>

      <div className="relative z-10 no-drag flex items-center gap-1.5 shrink-0">
        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation()
            onExpand()
          }}
          title="Развернуть виджет"
          className="w-7 h-7 rounded-full flex items-center justify-center text-white/55 hover:text-white hover:bg-white/10 transition-colors"
        >
          <Maximize2 className="w-3.5 h-3.5" />
        </button>

        <button
          type="button"
          disabled={busy}
          onClick={(e) => {
            e.stopPropagation()
            onToggleActive()
          }}
          title={status.running ? 'Выключить' : 'Включить'}
          className={`h-8 px-3 rounded-full flex items-center gap-1.5 text-[11.5px] font-medium transition-all ${
            status.running
              ? 'bg-emerald-500/20 text-emerald-300 border border-emerald-400/35 hover:bg-emerald-500/30'
              : 'bg-white/10 text-white/80 border border-white/10 hover:bg-white/15'
          } disabled:opacity-50`}
        >
          <Power className="w-3.5 h-3.5" />
          <span>{status.running ? 'ON' : 'OFF'}</span>
        </button>
      </div>
    </motion.div>
  )
}
