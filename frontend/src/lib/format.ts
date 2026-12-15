export interface ThemePreset {
  id: string
  name: string
  hex: string
}

export const THEME_PRESETS: ThemePreset[] = [
  { id: 'crimson', name: 'Crimson', hex: '#F43F5E' },
  { id: 'emerald', name: 'Emerald', hex: '#10B981' },
  { id: 'ice-blue', name: 'Ice Blue', hex: '#38BDF8' },
  { id: 'violet', name: 'Violet', hex: '#8B5CF6' },
  { id: 'amber', name: 'Amber', hex: '#F59E0B' },
  { id: 'cyan', name: 'Cyan', hex: '#06B6D4' },
  { id: 'rose', name: 'Rose', hex: '#EC4899' },
  { id: 'monochrome', name: 'Monochrome', hex: '#CBD5E1' },
]

export interface AnimSpeedPreset {
  value: number
  label: string
  title: string
}

export const ANIM_SPEED_PRESETS: AnimSpeedPreset[] = [
  { value: 0, label: '0x', title: 'Мгновенно' },
  { value: 0.5, label: '0.5x', title: 'Быстро' },
  { value: 1, label: '1x', title: 'Норм' },
  { value: 1.5, label: '1.5x', title: 'Плавно' },
]

export function formatUptime(totalSec: number): string {
  const s = Math.max(0, Math.floor(totalSec))
  const hrs = Math.floor(s / 3600)
  const mins = Math.floor((s % 3600) / 60)
  const secs = s % 60
  const mm = String(mins).padStart(2, '0')
  const ss = String(secs).padStart(2, '0')
  if (hrs > 0) {
    return `${String(hrs).padStart(2, '0')}:${mm}:${ss}`
  }
  return `${mm}:${ss}`
}

export function formatMs(ms: number | undefined): string {
  if (ms === undefined || ms === null || ms <= 0) {
    return '—'
  }
  return `${Math.round(ms)} мс`
}

/** Calibrated ICMP / pure TCP RTT thresholds: <=100 green, 101-150 yellow, >150 or fail red */
export function rttColorClass(ms: number | undefined, ok = true): string {
  if (!ok || ms === undefined || ms === null || ms <= 0) {
    return 'text-rose-300'
  }
  if (ms <= 100) {
    return 'text-emerald-300'
  }
  if (ms <= 150) {
    return 'text-amber-300'
  }
  return 'text-rose-300'
}

/** Calibrated full HTTPS check thresholds: <=350 green, 351-700 yellow, >700 or fail red */
export function httpsColorClass(ms: number | undefined, ok = true): string {
  if (!ok || ms === undefined || ms === null || ms <= 0) {
    return 'text-rose-300'
  }
  if (ms <= 350) {
    return 'text-emerald-300'
  }
  if (ms <= 700) {
    return 'text-amber-300'
  }
  return 'text-rose-300'
}

export function formatMbps(mbps: number | undefined): string {
  if (mbps === undefined || mbps === null || mbps < 0) {
    return '0.00'
  }
  if (mbps >= 100) {
    return mbps.toFixed(1)
  }
  return mbps.toFixed(2)
}

export function hexToRgbCsv(hex: string): string | null {
  const clean = hex.trim().replace(/^#/, '')
  const full =
    clean.length === 3
      ? `${clean[0]}${clean[0]}${clean[1]}${clean[1]}${clean[2]}${clean[2]}`
      : clean
  if (!/^[0-9a-fA-F]{6}$/.test(full)) {
    return null
  }
  const r = parseInt(full.slice(0, 2), 16)
  const g = parseInt(full.slice(2, 4), 16)
  const b = parseInt(full.slice(4, 6), 16)
  return `${r}, ${g}, ${b}`
}

export function fileBaseName(path: string | undefined): string {
  if (!path) return ''
  const parts = path.split(/[\\/]/)
  return parts[parts.length - 1] || path
}

export function pickDisplayRTT(rttMs: number | undefined, latencyMs: number | undefined): number {
  if (rttMs !== undefined && rttMs > 0) return rttMs
  return latencyMs || 0
}
