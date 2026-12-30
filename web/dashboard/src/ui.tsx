import { animate, AnimatePresence, motion, useReducedMotion } from 'motion/react'
import { ReactNode, useEffect, useRef, useState } from 'react'
import { Sensor, serverNow } from './api'

export type Status = 'ok' | 'hot' | 'cold' | 'door' | 'battery' | 'offline'
export function statusOf(s: Sensor): Status {
  const r = s.last_reading
  if (!r || !s.online) return 'offline'
  if (r.temp > s.max_temp) return 'hot'
  if (r.temp < s.min_temp) return 'cold'
  if (r.door_open) return 'door'
  if (r.battery < 20) return 'battery'
  return 'ok'
}
export const STATUS: Record<Status, { label: string; color: string }> = {
  ok: { label: 'In range', color: '#2dd4bf' },
  hot: { label: 'Too warm', color: '#fb7185' },
  cold: { label: 'Too cold', color: '#60a5fa' },
  door: { label: 'Door open', color: '#fbbf24' },
  battery: { label: 'Low battery', color: '#fbbf24' },
  offline: { label: 'Offline', color: '#94a3b8' },
}
export const TYPE_LABEL: Record<string, string> = { cold_room: 'Cold room', truck: 'Reefer truck', vaccine_fridge: 'Vaccine fridge', freezer: 'Freezer' }

export function ago(iso: string) {
  const s = Math.max(0, (serverNow() - new Date(iso).getTime()) / 1000)
  if (s < 60) return `${Math.floor(s)}s ago`
  if (s < 3600) return `${Math.floor(s / 60)}m ago`
  if (s < 86400) return `${Math.floor(s / 3600)}h ago`
  return `${Math.floor(s / 86400)}d ago`
}

/** Counts smoothly from the previous value to the new one. */
export function Num({ value, digits = 1 }: { value: number; digits?: number }) {
  const ref = useRef<HTMLSpanElement>(null)
  const prev = useRef(0)
  const reduced = useReducedMotion()
  useEffect(() => {
    const c = animate(prev.current, value, {
      duration: reduced ? 0 : 0.7, ease: 'easeOut',
      onUpdate: (v) => { prev.current = v; if (ref.current) ref.current.textContent = v.toFixed(digits) },
    })
    return () => c.stop()
  }, [value, digits, reduced])
  return <span ref={ref} className="tabular-nums">{prev.current.toFixed(digits)}</span>
}

export function Thermometer({ temp, min, max, color }: { temp: number; min: number; max: number; color: string }) {
  const pad = Math.max((max - min) * 0.6, 3)
  const pos = (t: number) => Math.min(1, Math.max(0.04, (t - (min - pad)) / (max - min + 2 * pad)))
  return (
    <svg viewBox="0 0 34 132" className="h-32 w-9 shrink-0" aria-hidden>
      <rect x="11" y="6" width="12" height="100" rx="6" className="fill-line" />
      {[min, max].map((t) => <line key={t} x1="4" x2="30" y1={106 - 100 * pos(t)} y2={106 - 100 * pos(t)} strokeDasharray="3 2" className="stroke-muted" />)}
      <motion.rect x="13" width="8" rx="4" initial={{ y: 112, height: 0 }}
        animate={{ y: 106 - 100 * pos(temp), height: 100 * pos(temp) + 6, fill: color }}
        transition={{ type: 'spring', stiffness: 60, damping: 14 }} />
      <motion.circle cx="17" cy="116" r="13" animate={{ fill: color }} />
    </svg>
  )
}

export function Sparkline({ values, color }: { values: number[]; color: string }) {
  if (values.length < 2) return <div className="h-10" />
  const lo = Math.min(...values), span = Math.max(Math.max(...values) - lo, 1)
  const d = values.map((v, i) => `${i ? 'L' : 'M'}${(i / (values.length - 1)) * 100},${36 - ((v - lo) / span) * 32}`).join('')
  return (
    // Revealed by clipping: a dash-offset animation breaks up under non-scaling strokes.
    <motion.svg viewBox="0 0 100 40" preserveAspectRatio="none" className="h-10 w-full" aria-hidden
      initial={{ clipPath: 'inset(0 100% 0 0)' }} animate={{ clipPath: 'inset(0 0% 0 0)' }} transition={{ duration: 1 }}>
      <path d={`${d}L100,40L0,40Z`} fill={color} opacity={0.12} />
      <path d={d} fill="none" stroke={color} strokeWidth="2" vectorEffect="non-scaling-stroke" />
    </motion.svg>
  )
}

export function Battery({ pct }: { pct: number }) {
  return (
    <span className="inline-flex items-center gap-1.5" title={`Battery ${pct}%`}>
      <span className="relative h-3 w-6 rounded-[3px] border border-muted/60 after:absolute after:-right-[3px] after:top-[3px] after:h-1 after:w-[2px] after:bg-muted/60">
        <motion.span className="absolute inset-[1px] origin-left rounded-[1px]" animate={{ scaleX: pct / 100, backgroundColor: pct < 20 ? '#fb7185' : '#2dd4bf' }} />
      </span>
      <span className="tabular-nums">{pct}%</span>
    </span>
  )
}

export function Door({ open }: { open: boolean }) {
  return (
    <span className={`inline-flex items-center gap-1.5 ${open ? 'text-amber-500' : ''}`}>
      <span className="relative h-4 w-3 border border-current [perspective:40px]">
        <motion.span className="absolute inset-0 origin-left bg-current opacity-60" animate={{ rotateY: open ? -70 : 0 }} transition={{ type: 'spring', bounce: 0.5 }} />
      </span>
      {open ? 'Open' : 'Closed'}
    </span>
  )
}

export function Modal({ open, onClose, title, side, children }: { open: boolean; onClose: () => void; title: string; side?: boolean; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  // Keep the dialog mounted until the exit animation has finished.
  const [mounted, setMounted] = useState(open)
  if (open && !mounted) setMounted(true)
  useEffect(() => { if (mounted && !ref.current?.open) ref.current?.showModal() }, [mounted])
  if (!mounted) return null
  return (
    <dialog ref={ref} aria-label={title} onCancel={(e) => { e.preventDefault(); onClose() }}
      className="m-0 h-dvh max-h-none w-screen max-w-none bg-transparent p-0 text-ink backdrop:bg-transparent">
      <AnimatePresence onExitComplete={() => setMounted(false)}>
        {open && (
          <motion.div key="shade" className={`flex h-full bg-black/50 backdrop-blur-sm ${side ? 'justify-end' : 'items-center justify-center p-4'}`}
            initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
            <motion.div className={`overflow-y-auto border-line bg-surface p-6 shadow-2xl ${side ? 'h-full w-full max-w-2xl border-l' : 'max-h-full w-full max-w-md rounded-2xl border'}`}
              initial={side ? { x: '100%' } : { scale: 0.94, y: 16 }} animate={side ? { x: 0 } : { scale: 1, y: 0 }} exit={side ? { x: '100%' } : { scale: 0.96 }}
              transition={{ type: 'spring', damping: 30, stiffness: 300 }}>
              <div className="mb-5 flex items-center justify-between gap-4">
                <h2 className="text-lg font-semibold">{title}</h2>
                <button onClick={onClose} className="btn" aria-label="Close">✕</button>
              </div>
              {children}
            </motion.div>
          </motion.div>
        )}
      </AnimatePresence>
    </dialog>
  )
}
