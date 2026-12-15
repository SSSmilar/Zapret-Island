import { useEffect, useRef } from 'react'
import { motion } from 'framer-motion'

export interface ScreenDef {
  id: string
  label: string
}

interface VerticalNavDotsProps {
  screens: ScreenDef[]
  activeIndex: number
  animScale: number
  onSelect: (index: number) => void
  onWheel: (e: React.WheelEvent<HTMLDivElement>) => void
}

export function VerticalNavDots({
  screens,
  activeIndex,
  animScale,
  onSelect,
  onWheel,
}: VerticalNavDotsProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    const el = containerRef.current
    if (!el) return
    const blockNativeScroll = (ev: WheelEvent) => {
      ev.preventDefault()
    }
    el.addEventListener('wheel', blockNativeScroll, { passive: false })
    return () => {
      el.removeEventListener('wheel', blockNativeScroll)
    }
  }, [])

  return (
    <div
      ref={containerRef}
      onWheel={onWheel}
      title="Прокрутите колесом мыши для переключения вкладок"
      className="no-drag group/nav w-8 -mr-3 self-stretch flex items-center justify-center select-none cursor-ns-resize shrink-0"
    >
      <div className="flex flex-col items-center justify-center gap-2 py-2.5 px-1.5 rounded-full border border-transparent transition-all duration-150 group-hover/nav:bg-white/[0.07] group-hover/nav:border-white/[0.12] group-hover/nav:shadow-[0_0_14px_rgba(var(--accent-rgb),0.16)]">
        {screens.map((scr, idx) => {
          const active = idx === activeIndex
          return (
            <button
              key={scr.id}
              type="button"
              title={scr.label}
              aria-label={scr.label}
              onClick={() => onSelect(idx)}
              className="group relative flex items-center justify-center p-1 cursor-pointer focus:outline-none"
            >
              <motion.span
                animate={{
                  height: active ? 20 : 6,
                  opacity: active ? 1 : 0.36,
                }}
                transition={
                  animScale === 0
                    ? { duration: 0 }
                    : { type: 'spring', stiffness: Math.round(520 / Math.max(0.5, animScale)), damping: 36 }
                }
                className="w-1.5 rounded-full block transition-colors group-hover:opacity-85 group-hover/nav:opacity-75"
                style={{
                  backgroundColor: active ? 'rgb(var(--accent-rgb))' : '#ffffff',
                  boxShadow: active ? '0 0 10px rgba(var(--accent-rgb), 0.7)' : 'none',
                }}
              />
            </button>
          )
        })}
      </div>
    </div>
  )
}
