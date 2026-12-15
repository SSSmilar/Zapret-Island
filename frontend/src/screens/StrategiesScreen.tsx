import { useState } from 'react'
import { AnimatePresence, motion } from 'framer-motion'
import {
  Check,
  ChevronDown,
  Copy,
  FlaskConical,
  FolderOpen,
  Loader2,
  Play,
  RefreshCw,
  Sparkles,
  Square,
  Terminal,
} from 'lucide-react'
import { formatMs, pickDisplayRTT, rttColorClass } from '../lib/format'
import type { BenchProgress, ResultsFile, RunnerStatus, ServiceResult, Strategy } from '../types/api'

interface StrategiesScreenProps {
  strategies: Strategy[]
  status: RunnerStatus
  results: ResultsFile
  benchProgress: BenchProgress
  testingFile: string | null
  animScale: number
  onRescan: () => void
  onSelectDir: () => void
  onStartStrategy: (fileName: string) => void
  onTestStrategy: (fileName: string) => void
  onStartBenchmark: () => void
  onStopBenchmark: () => void
}

const PHASE_LABELS: Record<string, string> = {
  stopping: 'Остановка текущего...',
  starting: 'Инициализация WinDivert...',
  checking: 'Проверка сервисов...',
  done: 'Завершено',
  error: 'Ошибка запуска',
}

export function StrategiesScreen({
  strategies,
  status,
  results,
  benchProgress,
  testingFile,
  animScale,
  onRescan,
  onSelectDir,
  onStartStrategy,
  onTestStrategy,
  onStartBenchmark,
  onStopBenchmark,
}: StrategiesScreenProps) {
  const [expandedFile, setExpandedFile] = useState<string | null>(null)
  const [cmdVisibleFile, setCmdVisibleFile] = useState<string | null>(null)
  const [copiedFile, setCopiedFile] = useState<string | null>(null)
  const isBusy = benchProgress.running || testingFile !== null

  const progressPct =
    benchProgress.total > 0
      ? Math.min(100, Math.round((benchProgress.index / benchProgress.total) * 100))
      : 0

  const handleCopyCommand = (fileName: string, cmd: string) => {
    void navigator.clipboard?.writeText(cmd)
    setCopiedFile(fileName)
    window.setTimeout(() => {
      setCopiedFile((cur) => (cur === fileName ? null : cur))
    }, 1200)
  }

  return (
    <div className="h-full flex flex-col gap-2.5 pr-1 min-h-0">
      {/* Header Toolbar */}
      <div className="flex items-center justify-between gap-2 shrink-0">
        <div className="flex items-center gap-1.5">
          <span className="text-[11px] uppercase tracking-wider text-white/50 font-medium">
            Стратегии
          </span>
          <span className="px-1.5 py-0.5 rounded-md bg-white/10 text-[10.5px] text-white/75 tabular-nums font-medium">
            {strategies.length}
          </span>
        </div>

        <div className="no-drag flex items-center gap-1.5">
          <button
            type="button"
            onClick={onSelectDir}
            disabled={benchProgress.running}
            title="Выбрать папку с .bat"
            className="h-7 w-7 rounded-[10px] glass-tile flex items-center justify-center text-white/70 hover:text-white hover:bg-white/10 transition-colors disabled:opacity-40"
          >
            <FolderOpen className="w-3.5 h-3.5" />
          </button>

          <button
            type="button"
            onClick={onRescan}
            disabled={benchProgress.running}
            title="Обновить список .bat"
            className="h-7 px-2 rounded-[10px] glass-tile flex items-center gap-1 text-[11px] text-white/80 hover:text-white hover:bg-white/10 transition-colors disabled:opacity-40"
          >
            <RefreshCw className="w-3 h-3" />
            <span>Обновить</span>
          </button>

          {benchProgress.running ? (
            <button
              type="button"
              onClick={onStopBenchmark}
              className="h-7 px-2.5 rounded-[10px] bg-rose-500/25 border border-rose-400/40 text-rose-200 text-[11px] font-medium flex items-center gap-1 hover:bg-rose-500/35 transition-colors"
            >
              <Square className="w-3 h-3 fill-current" />
              <span>Отмена</span>
            </button>
          ) : (
            <button
              type="button"
              disabled={strategies.length === 0 || testingFile !== null}
              onClick={onStartBenchmark}
              className="h-7 px-2.5 rounded-[10px] text-[11px] font-medium text-white flex items-center gap-1 border transition-all hover:brightness-110 disabled:opacity-40"
              style={{
                background: 'rgba(var(--accent-rgb), 0.25)',
                borderColor: 'rgba(var(--accent-rgb), 0.45)',
              }}
            >
              <Sparkles className="w-3 h-3" />
              <span>Автопрогон всех</span>
            </button>
          )}
        </div>
      </div>

      {/* Benchmark Progress Banner */}
      <AnimatePresence initial={false}>
        {benchProgress.running && (
          <motion.div
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: 'auto' }}
            exit={{ opacity: 0, height: 0 }}
            className="glass-tile-accent px-3 py-2 shrink-0 overflow-hidden"
          >
            <div className="flex items-center justify-between text-[11px]">
              <span className="font-medium text-white truncate max-w-[210px]">
                {benchProgress.file_name || 'Подготовка...'}
              </span>
              <span className="tabular-nums text-white/80 font-semibold">
                {benchProgress.index}/{benchProgress.total}
              </span>
            </div>
            <div className="w-full h-1.5 rounded-full bg-white/10 mt-1.5 overflow-hidden">
              <div
                className="h-full rounded-full transition-all duration-300"
                style={{
                  width: `${progressPct}%`,
                  backgroundColor: 'rgb(var(--accent-rgb))',
                }}
              />
            </div>
            <div className="text-[10px] text-white/60 mt-1">
              {PHASE_LABELS[benchProgress.phase] || benchProgress.phase}
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Scrollable Strategy List */}
      <div
        data-scrollable="true"
        className="no-drag flex-1 min-h-0 overflow-y-auto glass-scroll space-y-1.5 pr-1"
      >
        {strategies.length === 0 ? (
          <div className="glass-tile p-5 text-center text-[12px] text-white/55">
            В выбранной папке не найдены `.bat` файлы с запуском `winws.exe` или `winws2.exe`.
          </div>
        ) : (
          strategies.map((st) => {
            const isActive = status.running && status.file_name.toLowerCase() === st.file_name.toLowerCase()
            const isBest =
              results.best_strategy &&
              results.best_strategy.toLowerCase() === st.file_name.toLowerCase()
            const res = results.strategies?.[st.file_name]
            const report = res?.report
            const isExpanded = expandedFile === st.file_name
            const isCmdShown = cmdVisibleFile === st.file_name
            const isTestingThis = testingFile === st.file_name

            const serviceList: ServiceResult[] = report
              ? report.services && report.services.length > 0
                ? report.services
                : [report.youtube, report.discord_web, report.discord_voice, report.riot_auth]
              : []

            return (
              <div
                key={st.file_name}
                className={`rounded-[12px] border transition-colors ${
                  isActive
                    ? 'glass-tile-accent'
                    : 'bg-white/[0.04] border-white/[0.075] hover:bg-white/[0.065]'
                }`}
              >
                <button
                  type="button"
                  onClick={() => setExpandedFile(isExpanded ? null : st.file_name)}
                  className="w-full px-3 py-2 flex items-center justify-between gap-2 text-left"
                >
                  <div className="flex items-center gap-2 min-w-0 flex-1">
                    <span
                      className={`w-2 h-2 rounded-full shrink-0 ${
                        isActive ? 'bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.8)]' : 'bg-white/20'
                      }`}
                    />
                    <span className="text-[12px] font-medium text-white/95 truncate">
                      {st.file_name}
                    </span>
                    {isBest && (
                      <span className="px-1.5 py-0.5 rounded text-[9px] font-semibold bg-amber-400/20 text-amber-300 border border-amber-400/30 shrink-0">
                        Лучшая
                      </span>
                    )}
                  </div>

                  <div className="flex items-center gap-1.5 shrink-0 tabular-nums">
                    {report ? (
                      <>
                        <span className="text-[10.5px] text-white/60">
                          {report.avg_ping_ms > 0 ? `${Math.round(report.avg_ping_ms)} мс` : '—'}
                        </span>
                        <ScoreBadge score={report.score} max={report.max_score} />
                      </>
                    ) : (
                      <span className="text-[10.5px] text-white/35">Нет теста</span>
                    )}
                    <ChevronDown
                      className={`w-3.5 h-3.5 text-white/40 transition-transform ${
                        isExpanded ? 'rotate-180' : ''
                      }`}
                    />
                  </div>
                </button>

                <AnimatePresence initial={false}>
                  {isExpanded && (
                    <motion.div
                      initial={{ opacity: 0, height: 0 }}
                      animate={{ opacity: 1, height: 'auto' }}
                      exit={{ opacity: 0, height: 0 }}
                      transition={
                        animScale === 0
                          ? { duration: 0 }
                          : { duration: 0.14 * animScale, ease: 'easeOut' }
                      }
                      className="overflow-hidden"
                    >
                      <div className="px-3 pb-2.5 pt-1.5 border-t border-white/[0.06] space-y-2">
                        {report ? (
                          <>
                            <div className="flex items-center justify-between text-[10px] text-white/50 tabular-nums">
                              <span>Последний замер:</span>
                              <span>{res.last_run_text || report.timestamp_text}</span>
                            </div>

                            <div className="grid grid-cols-2 gap-1 text-[10px] tabular-nums">
                              {serviceList.map((svc) => (
                                <MiniCheck
                                  key={svc.id || svc.name}
                                  label={svc.name}
                                  ok={svc.ok}
                                  ms={pickDisplayRTT(svc.rtt_ms, svc.latency_ms)}
                                  httpsMs={svc.latency_ms}
                                />
                              ))}
                            </div>
                          </>
                        ) : (
                          <div className="text-[11px] text-white/45">
                            Замер для этой стратегии ещё не выполнялся.
                          </div>
                        )}

                        {/* Action Buttons */}
                        <div className="flex items-center gap-1.5 pt-0.5">
                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => onStartStrategy(st.file_name)}
                            className="flex-1 h-7 rounded-[9px] text-[11px] font-medium text-white flex items-center justify-center gap-1 border transition-all hover:brightness-110 disabled:opacity-45"
                            style={{
                              background: 'rgba(var(--accent-rgb), 0.28)',
                              borderColor: 'rgba(var(--accent-rgb), 0.45)',
                            }}
                          >
                            <Play className="w-3 h-3 fill-current" />
                            <span>Запустить</span>
                          </button>

                          <button
                            type="button"
                            disabled={isBusy}
                            onClick={() => onTestStrategy(st.file_name)}
                            className="flex-1 h-7 rounded-[9px] bg-white/10 border border-white/15 text-[11px] font-medium text-white/90 flex items-center justify-center gap-1 hover:bg-white/15 transition-colors disabled:opacity-45"
                          >
                            {isTestingThis ? (
                              <Loader2 className="w-3 h-3 animate-spin" />
                            ) : (
                              <FlaskConical className="w-3 h-3" />
                            )}
                            <span>{isTestingThis ? 'Тест...' : 'Тест'}</span>
                          </button>

                          <button
                            type="button"
                            onClick={() => setCmdVisibleFile(isCmdShown ? null : st.file_name)}
                            title="Показать собранную команду запуска winws/winws2"
                            className={`h-7 px-2 rounded-[9px] border text-[10.5px] font-medium flex items-center gap-1 transition-colors ${
                              isCmdShown
                                ? 'bg-white/20 border-white/30 text-white'
                                : 'bg-white/5 border-white/10 text-white/70 hover:text-white hover:bg-white/10'
                            }`}
                          >
                            <Terminal className="w-3 h-3" />
                            <span>CMD</span>
                          </button>
                        </div>

                        {/* Assembled Command Preview */}
                        {isCmdShown && (
                          <div className="rounded-lg bg-black/45 border border-white/10 p-2 space-y-1.5">
                            <div className="flex items-center justify-between text-[9.5px] text-white/55">
                              <span>
                                {st.binary_name} · {st.args.length} арг. · Dir: {st.work_dir}
                              </span>
                              <button
                                type="button"
                                onClick={() => handleCopyCommand(st.file_name, st.full_command)}
                                className="flex items-center gap-1 text-white/75 hover:text-white"
                              >
                                {copiedFile === st.file_name ? (
                                  <>
                                    <Check className="w-3 h-3 text-emerald-300" />
                                    <span className="text-emerald-300">Скопировано</span>
                                  </>
                                ) : (
                                  <>
                                    <Copy className="w-3 h-3" />
                                    <span>Копировать</span>
                                  </>
                                )}
                              </button>
                            </div>
                            <pre className="text-[9.5px] leading-relaxed text-white/80 font-mono whitespace-pre-wrap break-all max-h-28 overflow-y-auto glass-scroll select-text">
                              {st.full_command}
                            </pre>
                          </div>
                        )}
                      </div>
                    </motion.div>
                  )}
                </AnimatePresence>
              </div>
            )
          })
        )}
      </div>
    </div>
  )
}

function ScoreBadge({ score, max }: { score: number; max: number }) {
  const ratio = max > 0 ? score / max : 0
  const cls =
    ratio >= 0.85
      ? 'bg-emerald-500/20 text-emerald-300 border-emerald-400/30'
      : ratio >= 0.5
        ? 'bg-amber-500/20 text-amber-300 border-amber-400/30'
        : 'bg-rose-500/20 text-rose-300 border-rose-400/30'
  return (
    <span className={`px-1.5 py-0.5 rounded-md text-[10px] font-semibold border ${cls}`}>
      {score}/{max} OK
    </span>
  )
}

function MiniCheck({
  label,
  ok,
  ms,
  httpsMs,
}: {
  label: string
  ok: boolean
  ms: number
  httpsMs?: number
}) {
  return (
    <div
      className="px-2 py-1 rounded-lg bg-white/[0.04] border border-white/[0.05] flex items-center justify-between gap-1"
      title={ok ? `RTT: ${formatMs(ms)} | HTTPS: ${formatMs(httpsMs)}` : 'Ошибка / таймаут / сброс DPI'}
    >
      <div className="flex items-center gap-1.5 min-w-0">
        <span className={`w-1.5 h-1.5 rounded-full shrink-0 ${ok ? 'bg-emerald-400' : 'bg-rose-400'}`} />
        <span className="text-white/80 truncate">{label}</span>
      </div>
      <span className={`shrink-0 font-medium ${rttColorClass(ms, ok)}`}>
        {ok ? formatMs(ms) : 'FAIL'}
      </span>
    </div>
  )
}
