import type {
  AppConfig,
  AutostartMode,
  BenchProgress,
  Report,
  ResultsFile,
  RunnerStatus,
  Strategy,
  ThemeConfig,
  ThemeInfo,
  TweaksStatus,
  ValorantSnapshot,
  ValorantStressSnapshot,
  WindowLayout,
} from '../types/api'

interface WailsAppBindings {
  GetConfig(): Promise<AppConfig>
  SaveConfig(cfg: AppConfig): Promise<void>
  SelectZapretDir(): Promise<string>
  GetStrategies(): Promise<Strategy[]>
  RescanStrategies(): Promise<Strategy[]>
  StartStrategy(fileName: string): Promise<void>
  StopStrategy(): Promise<void>
  ToggleActive(): Promise<void>
  GetRunnerStatus(): Promise<RunnerStatus>
  IsWidgetVisible(): Promise<boolean>
  IsInitialExpanded(): Promise<boolean>
  GetAutostartMode(): Promise<AutostartMode>
  SetAutostartMode(mode: AutostartMode): Promise<AutostartMode>
  SetIslandMode(expanded: boolean): Promise<void>
  ApplyWindowShape(isPill: boolean, radiusDIP: number): Promise<void>
  CheckCurrent(): Promise<Report>
  TestStrategy(fileName: string): Promise<Report>
  MeasureValorant(): Promise<ValorantSnapshot>
  StartValorantStress(durationSec: number): Promise<void>
  StopValorantStress(): Promise<void>
  GetValorantStressStatus(): Promise<ValorantStressSnapshot>
  StartBenchmark(): Promise<void>
  StopBenchmark(): Promise<void>
  GetBenchmarkProgress(): Promise<BenchProgress>
  GetResults(): Promise<ResultsFile>
  GetTheme(): Promise<ThemeInfo>
  RefreshWallpaperTheme(): Promise<ThemeInfo>
  SaveTheme(t: ThemeConfig): Promise<ThemeInfo>
  GetBlurredWallpaper(): Promise<string>
  GetWindowLayout(): Promise<WindowLayout>
  GetTweaksStatus(): Promise<TweaksStatus>
  SetSpotifyFix(enabled: boolean): Promise<TweaksStatus>
  SetGameFilter(enabled: boolean): Promise<TweaksStatus>
}

declare global {
  interface Window {
    go?: {
      main?: {
        App?: Partial<WailsAppBindings>
      }
    }
    runtime?: {
      EventsOn?: (eventName: string, cb: (...data: unknown[]) => void) => () => void
    }
  }
}

function getApp(): Partial<WailsAppBindings> | undefined {
  return window.go?.main?.App
}

export function onWailsEvent<T>(eventName: string, handler: (payload: T) => void): () => void {
  const eventsOn = window.runtime?.EventsOn
  if (!eventsOn) {
    return () => {}
  }
  return eventsOn(eventName, (data: unknown) => {
    handler(data as T)
  })
}

export const DEFAULT_CONFIG: AppConfig = {
  zapret_dir: '',
  last_strategy: '',
  auto_start: false,
  autostart_mode: 'off',
  game_filter: '',
  custom_domains: ['https://www.youtube.com', 'https://discord.com'],
  stun_servers: ['stun.cloudflare.com:3478', 'stun.l.google.com:19302'],
  general_ping_host: '1.1.1.1',
  services: [
    { id: 'youtube', name: 'YouTube', urls: ['https://www.youtube.com'], require_tls13: true, core: true },
    { id: 'youtube_media', name: 'YouTube Media', urls: ['https://i.ytimg.com'], require_tls13: true },
    { id: 'google', name: 'Google', urls: ['https://www.google.com'] },
    { id: 'cloudflare', name: 'Cloudflare', urls: ['https://www.cloudflare.com', 'https://1.1.1.1'] },
    { id: 'discord_web', name: 'Discord Web', urls: ['https://discord.com/api/v10/gateway'], core: true },
    { id: 'discord_media', name: 'Discord Media', urls: ['https://cdn.discordapp.com'] },
    { id: 'roblox_web', name: 'Roblox Web', urls: ['https://www.roblox.com'] },
    { id: 'roblox_cdn1', name: 'Roblox CDN (tr)', urls: ['https://tr.rbxcdn.com'] },
    { id: 'roblox_cdn2', name: 'Roblox CDN (t0)', urls: ['https://t0.rbxcdn.com'] },
    { id: 'roblox_api', name: 'Roblox API', urls: ['https://thumbnails.roblox.com'] },
    { id: 'riot_auth', name: 'Riot Auth', urls: ['https://auth.riotgames.com'], core: true },
    { id: 'github', name: 'GitHub', urls: ['https://github.com'] },
    { id: 'twitch', name: 'Twitch', urls: ['https://www.twitch.tv'] },
    { id: 'steam', name: 'Steam', urls: ['https://store.steampowered.com'] },
    { id: 'spotify_web', name: 'Spotify Web / API', urls: ['https://open.spotify.com'] },
    { id: 'spotify_covers', name: 'Spotify Covers (i.scdn.co)', urls: ['https://i.scdn.co'] },
    { id: 'spotify_playlist_cdn', name: 'Spotify Playlist CDN', urls: ['https://mosaic.scdn.co', 'https://image-cdn-fa.spotifycdn.com'] },
  ],
  valorant_servers: [
    { id: 'stockholm', name: 'Stockholm', region: 'SE', host: '185.76.9.135', tcp_port: 0 },
    { id: 'frankfurt', name: 'Frankfurt', region: 'DE', host: '185.102.219.93', tcp_port: 0 },
    { id: 'warsaw', name: 'Warsaw', region: 'PL', host: '185.246.208.67', tcp_port: 0 },
  ],
  theme: {
    mode: 'wallpaper',
    accent_hex: '#38BDF8',
    glass_opacity: 0.72,
    glass_tint: 0.14,
    glass_blur: 28,
    glass_style: 'smooth',
    anim_speed: 1,
    hide_from_taskbar: false,
    preset: 'ice-blue',
  },
}

export const DEFAULT_RUNNER_STATUS: RunnerStatus = {
  running: false,
  strategy_name: '',
  file_name: '',
  binary_name: 'winws.exe',
  pid: 0,
  started_at: 0,
  uptime_sec: 0,
  win_divert: {
    installed: false,
    running: false,
    service_name: 'WinDivert',
    state: 'Stopped',
  },
}

export const DEFAULT_THEME_INFO: ThemeInfo = {
  mode: 'wallpaper',
  source: 'fallback',
  accent_hex: '#38BDF8',
  accent_rgb: '56, 189, 248',
  glass_opacity: 0.72,
  glass_tint: 0.14,
  glass_blur: 28,
  glass_style: 'smooth',
  anim_speed: 1,
  hide_from_taskbar: false,
  preset: 'ice-blue',
}

export const DEFAULT_WINDOW_LAYOUT: WindowLayout = {
  x: 0,
  y: 0,
  width: 420,
  height: 540,
  monitor_width: 1920,
  monitor_height: 1080,
  scale: 1,
}

export const DEFAULT_TWEAKS: TweaksStatus = {
  spotify_fix: false,
  game_filter: false,
  list_path: '',
  filter_path: '',
}

export const api = {
  async getConfig(): Promise<AppConfig> {
    const fn = getApp()?.GetConfig
    return fn ? fn() : DEFAULT_CONFIG
  },
  async saveConfig(cfg: AppConfig): Promise<void> {
    const fn = getApp()?.SaveConfig
    if (fn) await fn(cfg)
  },
  async selectZapretDir(): Promise<string> {
    const fn = getApp()?.SelectZapretDir
    return fn ? fn() : ''
  },
  async getStrategies(): Promise<Strategy[]> {
    const fn = getApp()?.GetStrategies
    return (await fn?.()) ?? []
  },
  async rescanStrategies(): Promise<Strategy[]> {
    const fn = getApp()?.RescanStrategies
    return (await fn?.()) ?? []
  },
  async startStrategy(fileName: string): Promise<void> {
    const fn = getApp()?.StartStrategy
    if (fn) await fn(fileName)
  },
  async stopStrategy(): Promise<void> {
    const fn = getApp()?.StopStrategy
    if (fn) await fn()
  },
  async toggleActive(): Promise<void> {
    const fn = getApp()?.ToggleActive
    if (fn) await fn()
  },
  async getRunnerStatus(): Promise<RunnerStatus> {
    const fn = getApp()?.GetRunnerStatus
    return fn ? fn() : DEFAULT_RUNNER_STATUS
  },
  async isWidgetVisible(): Promise<boolean> {
    const fn = getApp()?.IsWidgetVisible
    return fn ? fn() : true
  },
  async isInitialExpanded(): Promise<boolean> {
    const fn = getApp()?.IsInitialExpanded
    return fn ? fn() : true
  },
  async getAutostartMode(): Promise<AutostartMode> {
    const fn = getApp()?.GetAutostartMode
    return fn ? fn() : 'off'
  },
  async setAutostartMode(mode: AutostartMode): Promise<AutostartMode> {
    const fn = getApp()?.SetAutostartMode
    return fn ? fn(mode) : mode
  },
  async setIslandMode(expanded: boolean): Promise<void> {
    const fn = getApp()?.SetIslandMode
    if (fn) await fn(expanded)
  },
  async applyWindowShape(isPill: boolean, radiusDIP = 28): Promise<void> {
    const fn = getApp()?.ApplyWindowShape
    if (fn) await fn(isPill, radiusDIP)
  },
  async checkCurrent(): Promise<Report | null> {
    const fn = getApp()?.CheckCurrent
    return fn ? fn() : null
  },
  async testStrategy(fileName: string): Promise<Report | null> {
    const fn = getApp()?.TestStrategy
    return fn ? fn(fileName) : null
  },
  async measureValorant(): Promise<ValorantSnapshot | null> {
    const fn = getApp()?.MeasureValorant
    return fn ? fn() : null
  },
  async startValorantStress(durationSec: number): Promise<void> {
    const fn = getApp()?.StartValorantStress
    if (fn) await fn(durationSec)
  },
  async stopValorantStress(): Promise<void> {
    const fn = getApp()?.StopValorantStress
    if (fn) await fn()
  },
  async getValorantStressStatus(): Promise<ValorantStressSnapshot> {
    const fn = getApp()?.GetValorantStressStatus
    return fn
      ? fn()
      : {
          running: false,
          elapsedSec: 0,
          totalSec: 60,
          strategyLabel: 'Zapret ВЫКЛ',
          zapretActive: false,
          servers: [],
        }
  },
  async startBenchmark(): Promise<void> {
    const fn = getApp()?.StartBenchmark
    if (fn) await fn()
  },
  async stopBenchmark(): Promise<void> {
    const fn = getApp()?.StopBenchmark
    if (fn) await fn()
  },
  async getBenchmarkProgress(): Promise<BenchProgress> {
    const fn = getApp()?.GetBenchmarkProgress
    return fn ? fn() : { running: false, index: 0, total: 0, file_name: '', phase: '' }
  },
  async getResults(): Promise<ResultsFile> {
    const fn = getApp()?.GetResults
    return fn ? fn() : { updated_at: 0, strategies: {} }
  },
  async getTheme(): Promise<ThemeInfo> {
    const fn = getApp()?.GetTheme
    return fn ? fn() : DEFAULT_THEME_INFO
  },
  async refreshWallpaperTheme(): Promise<ThemeInfo> {
    const fn = getApp()?.RefreshWallpaperTheme
    return fn ? fn() : DEFAULT_THEME_INFO
  },
  async saveTheme(t: ThemeConfig): Promise<ThemeInfo> {
    const fn = getApp()?.SaveTheme
    return fn ? fn(t) : { ...DEFAULT_THEME_INFO, ...t }
  },
  async getBlurredWallpaper(): Promise<string> {
    const fn = getApp()?.GetBlurredWallpaper
    return fn ? fn() : ''
  },
  async getWindowLayout(): Promise<WindowLayout> {
    const fn = getApp()?.GetWindowLayout
    return fn ? fn() : DEFAULT_WINDOW_LAYOUT
  },
  async getTweaksStatus(): Promise<TweaksStatus> {
    const fn = getApp()?.GetTweaksStatus
    return fn ? fn() : DEFAULT_TWEAKS
  },
  async setSpotifyFix(enabled: boolean): Promise<TweaksStatus> {
    const fn = getApp()?.SetSpotifyFix
    return fn ? fn(enabled) : { ...DEFAULT_TWEAKS, spotify_fix: enabled }
  },
  async setGameFilter(enabled: boolean): Promise<TweaksStatus> {
    const fn = getApp()?.SetGameFilter
    return fn ? fn(enabled) : { ...DEFAULT_TWEAKS, game_filter: enabled }
  },
}
