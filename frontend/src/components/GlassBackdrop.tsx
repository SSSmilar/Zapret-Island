import type { WindowLayout } from '../types/api'

interface GlassBackdropProps {
  wallpaperUrl: string
  layout: WindowLayout
  blurPx: number
}

export function GlassBackdrop({ wallpaperUrl, layout, blurPx }: GlassBackdropProps) {
  const showWallpaper = Boolean(wallpaperUrl) && blurPx > 0 && layout.monitor_width > 0

  return (
    <div className="pointer-events-none absolute inset-0 overflow-hidden rounded-[inherit]">
      {showWallpaper && (
        <img
          src={wallpaperUrl}
          alt=""
          draggable={false}
          className="pointer-events-none select-none max-w-none absolute top-0 left-0 object-cover"
          style={{
            width: `${layout.monitor_width}px`,
            height: `${layout.monitor_height}px`,
            transformOrigin: 'top left',
            transform: `translate3d(${-layout.x}px, ${-layout.y}px, 0)`,
            filter: `blur(${blurPx}px) saturate(1.45) brightness(0.75)`,
          }}
        />
      )}

      {/* Translucent dark tint + accent wash */}
      <div
        className="absolute inset-0"
        style={{
          background:
            'linear-gradient(155deg, rgba(var(--accent-rgb), var(--glass-tint)) 0%, rgba(14, 16, 22, var(--glass-opacity)) 54%, rgba(10, 12, 18, calc(var(--glass-opacity) + 0.05)) 100%)',
        }}
      />

      {/* Crisp specular top rim + inset 1px glass edge */}
      <div
        className="absolute inset-0 rounded-[inherit]"
        style={{
          boxShadow:
            'inset 0 0 0 1px rgba(255, 255, 255, 0.14), inset 0 1px 0 rgba(255, 255, 255, 0.18)',
        }}
      />
    </div>
  )
}
