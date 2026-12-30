import { AnimatePresence, motion } from 'motion/react'
import { useState } from 'react'
import { Alert, api, Sensor } from '../api'
import { ago } from '../ui'

const ICON: Record<string, string> = { HIGH_TEMP: '🔥', LOW_TEMP: '❄️', DOOR_OPEN: '🚪', BATTERY_LOW: '🔋', SENSOR_OFFLINE: '📡' }

export default function AlertFeed({ alerts, sensors, onChange }: { alerts: Alert[]; sensors: Sensor[]; onChange: () => void }) {
  const [error, setError] = useState('')
  const act = (id: number, action: 'acknowledge' | 'resolve') =>
    api.alert(id, action).then(() => { setError(''); onChange() }, (e) => setError(e.message))
  return (
    <section className="card p-5" aria-label="Active alerts">
      <h2 className="mb-3 font-semibold">Active alerts <span className="text-muted">({alerts.length})</span></h2>
      {error && <p role="alert" className="mb-2 text-sm text-rose-500">{error}</p>}
      {alerts.length === 0 && <motion.p initial={{ opacity: 0 }} animate={{ opacity: 1 }} className="py-8 text-center text-sm text-muted">✅ All clear</motion.p>}
      <ul className="max-h-[34rem] space-y-2 overflow-y-auto">
        <AnimatePresence initial={false}>
          {alerts.map((a) => (
            <motion.li key={a.id} layout initial={{ opacity: 0, x: 40 }} animate={{ opacity: a.acknowledged_at ? 0.65 : 1, x: 0 }} exit={{ opacity: 0, x: -40, height: 0 }}
              className="rounded-xl border border-line p-3">
              <div className="flex gap-3">
                <span aria-hidden>{ICON[a.type] ?? '⚠️'}</span>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{sensors.find((s) => s.id === a.sensor_id)?.name ?? a.sensor_id}</p>
                  <p className="text-sm text-muted">{a.message}</p>
                  <p className="mt-1 text-xs text-muted">{ago(a.created_at)}{a.acknowledged_at && ' · acknowledged'}</p>
                </div>
              </div>
              <div className="mt-2 flex justify-end gap-2">
                {!a.acknowledged_at && <button className="btn" onClick={() => act(a.id, 'acknowledge')}>Acknowledge</button>}
                <button className="btn" onClick={() => act(a.id, 'resolve')}>Resolve</button>
              </div>
            </motion.li>
          ))}
        </AnimatePresence>
      </ul>
    </section>
  )
}
