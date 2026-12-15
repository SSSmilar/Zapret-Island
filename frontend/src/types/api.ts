export interface ValorantServer {
  id: string
  name: string
  region: string
  host: string
  tcp_port: number
  note?: string
}

export interface ServiceProbe {
  id: string
  name: string
  urls: string[]
  require_tls13?: boolean
  core?: boolean
}

export interface ThemeConfig {
  mode: 'wallpaper' | 'windows' | 'manual'
  accent_hex: string
  glass_opacity: number
  glass_tint: number
  glass_blur: number
  glass_style: 'smooth'
  anim_speed: number
  hide_from_taskbar: boolean
  preset: string
}

export interface WindowLayout {
  x: number
  y: number
  width: number
  height: number
  monitor_width: number
  monitor_height: number
  scale: number
}

export type AutostartMode = 'off' | 'last' | 'auto_best'

export interface AppConfig {
  zapret_dir: string
  last_strategy: string
  auto_start: boolean
  autostart_mode: AutostartMode
  game_filter: string
  custom_domains: string[]
  stun_servers: string[]
  general_ping_host: string
  services: ServiceProbe[]
  valorant_servers: ValorantServer[]
  theme: ThemeConfig
}

export interface TweaksStatus {
  spotify_fix: boolean
  game_filter: boolean
  list_path: string
  filter_path: string
}

export interface Strategy {
  name: string
  file_name: string
  file_path: string
  winws_path: string
  binary_name: string
  work_dir: string
  args: string[]
  raw_command: string
  full_command: string
  valid: boolean
  error?: string
}

export interface WinDivertStatus {
  installed: boolean
  running: boolean
  service_name: string
  state: string
}

export interface RunnerStatus {
  running: boolean
  strategy_name: string
  file_name: string
  binary_name: string
  pid: number
  started_at: number
  uptime_sec: number
  win_divert: WinDivertStatus
  last_error?: string
  logs?: string[]
}

export interface EndpointResult {
  url: string
  ok: boolean
  rtt_ms?: number
  latency_ms: number
  status?: number
  tls_version?: string
  error?: string
}

export interface ServiceResult {
  id: string
  name: string
  ok: boolean
  rtt_ms?: number
  latency_ms: number
  endpoints?: EndpointResult[]
  error?: string
}

export interface PingStats {
  host: string
  ip?: string
  method: string // 'icmp' | 'tcp' | 'none'
  sent: number
  received: number
  loss_pct: number
  avg_ms: number
  min_ms: number
  max_ms: number
  jitter_ms: number
  error?: string
}

export interface ValorantResult {
  id: string
  name: string
  region: string
  host: string
  stats: PingStats
}

export interface Report {
  timestamp: number
  timestamp_text: string
  strategy: string
  youtube: ServiceResult
  discord_web: ServiceResult
  discord_voice: ServiceResult
  riot_auth: ServiceResult
  services?: ServiceResult[]
  valorant: ValorantResult[]
  general: PingStats
  custom?: ServiceResult[]
  score: number
  max_score: number
  avg_ping_ms: number
  valorant_avg_loss: number
  best_valorant?: string
}

export interface ValorantSnapshot {
  valorant: ValorantResult[]
  general: PingStats
}

export type StressVerdictCode = '' | 'clean' | 'spikes' | 'loss'

export interface ValorantStressServer {
  id: string
  name: string
  region: string
  host: string
  sent: number
  lost: number
  lossPct: number
  currentMs: number
  minMs: number
  avgMs: number
  maxMs: number
  jitterMs: number
  spikes: number
  history: number[]
  verdict: string
  verdictCode: StressVerdictCode
}

export interface ValorantStressSnapshot {
  running: boolean
  elapsedSec: number
  totalSec: number
  strategyLabel: string
  zapretActive: boolean
  servers: ValorantStressServer[]
}

export interface TrafficSample {
  up_mbps: number
  down_mbps: number
  timestamp: number
}

export interface BenchProgress {
  running: boolean
  index: number
  total: number
  file_name: string
  phase: string // 'stopping' | 'starting' | 'checking' | 'done' | 'error'
  error?: string
  result?: Report
}

export interface BenchSummary {
  cancelled: boolean
  best?: string
  total: number
  completed: number
  results: Record<string, Report>
}

export interface HistoryEntry {
  timestamp: number
  score: number
  max_score: number
  avg_ping_ms: number
}

export interface StrategyResult {
  file_name: string
  name: string
  last_run: number
  last_run_text: string
  report: Report
  history: HistoryEntry[]
}

export interface ResultsFile {
  updated_at: number
  last_benchmark?: number
  last_benchmark_text?: string
  best_strategy?: string
  strategies: Record<string, StrategyResult>
}

export interface ThemeInfo {
  mode: string
  source: string // 'wallpaper' | 'windows' | 'manual' | 'fallback'
  accent_hex: string
  accent_rgb: string
  wallpaper_path?: string
  glass_opacity: number
  glass_tint: number
  glass_blur: number
  glass_style: string
  anim_speed: number
  hide_from_taskbar: boolean
  preset?: string
}
