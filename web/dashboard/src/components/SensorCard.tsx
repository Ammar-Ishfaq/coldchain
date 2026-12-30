import { motion } from 'motion/react'
import { Reading, Sensor } from '../api'
import { ago, Battery, Door, Num, Sparkline, STATUS, statusOf, Thermometer, TYPE_LABEL } from '../ui'

export default function SensorCard({ sensor: s, history, index, onOpen }: { sensor: Sensor; history: Reading[]; index: number; onOpen: () => void }) {
  const status = statusOf(s)
  const { color, label } = STATUS[status]
  const r = s.last_reading
  const alarming = status === 'hot' || status === 'cold' || status === 'door'
  return (
    <motion.button layout onClick={onOpen} initial={{ opacity: 0, y: 24 }} animate={{ opacity: 1, y: 0 }}
      transition={{ delay: index * 0.07, type: 'spring', damping: 22 }} whileHover={{ y: -4 }} whileTap={{ scale: 0.98 }}
      className="card relative overflow-hidden p-5 text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-sky-400">
      {alarming && (
        <motion.span aria-hidden className="pointer-events-none absolute inset-0 rounded-2xl border-2" style={{ borderColor: color }}
          animate={{ opacity: [0.9, 0.15, 0.9] }} transition={{ duration: 1.8, repeat: Infinity }} />
      )}
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <h3 className="truncate font-semibold">{s.name}</h3>
          <p className="truncate text-sm text-muted">{TYPE_LABEL[s.type]} · {s.location || s.id}</p>
        </div>
        <span className="shrink-0 rounded-full px-2.5 py-1 text-xs font-medium" style={{ color, background: `${color}22` }}>{label}</span>
      </div>
      <div className="mt-4 flex items-center gap-4">
        <Thermometer temp={r?.temp ?? s.min_temp} min={s.min_temp} max={s.max_temp} color={color} />
        <div className="min-w-0 flex-1">
          <div className="text-4xl font-bold tracking-tight">
            {r ? <Num value={r.temp} /> : '—'}<span className="ml-1 text-lg font-medium text-muted">°C</span>
          </div>
          <p className="text-xs text-muted">Limit {s.min_temp} to {s.max_temp} °C</p>
          <Sparkline values={history.map((x) => x.temp)} color={color} />
        </div>
      </div>
      <div className="mt-3 flex items-center justify-between border-t border-line pt-3 text-xs text-muted">
        {r ? <><Door open={r.door_open} /><Battery pct={r.battery} /><span>{ago(r.timestamp)}</span></> : <span>Waiting for first reading</span>}
      </div>
    </motion.button>
  )
}
