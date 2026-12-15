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
}

export function VerticalNavDots({ screens, activeIndex, animScale, onSelect }: VerticalNavDotsProps) {
  return (
    <div className="no-drag flex flex-col items-center justify-center gap-2 py-2 px-1">
      {screens.map((scr, idx) => {
        const active = idx === activeIndex
        return (
          <button
            key={scr.id}
            type="button"
            title={scr.label}
            aria-label={scr.label}
            onClick={() => onSelect(idx)}
            className="group relative flex items-center justify-center p-1 focus:outline-none"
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
              className="w-1.5 rounded-full block transition-colors group-hover:opacity-80"
              style={{
                backgroundColor: active ? 'rgb(var(--accent-rgb))' : '#ffffff',
                boxShadow: active ? '0 0 10px rgba(var(--accent-rgb), 0.7)' : 'none',
              }}
            />
          </button>
        )
      })}
    </div>
  )
}
