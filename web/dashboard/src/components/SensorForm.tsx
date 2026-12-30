import { FormEvent, useState } from 'react'
import { api, Sensor } from '../api'
import { TYPE_LABEL } from '../ui'

export default function SensorForm({ sensor, onDone }: { sensor?: Sensor; onDone: () => void }) {
  const [v, setV] = useState({
    id: sensor?.id ?? '', name: sensor?.name ?? '', location: sensor?.location ?? '', type: sensor?.type ?? 'cold_room',
    min_temp: String(sensor?.min_temp ?? 2), max_temp: String(sensor?.max_temp ?? 8),
  })
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setBusy(true); setError('')
    try {
      await api.save({ ...v, min_temp: Number(v.min_temp), max_temp: Number(v.max_temp) }, !sensor)
      onDone()
    } catch (err) {
      setError((err as Error).message)
    } finally { setBusy(false) }
  }
  const field = (key: keyof typeof v, label: string, props = {}) => (
    <label className="block text-sm"><span className="text-muted">{label}</span>
      <input className="input" value={v[key]} onChange={(e) => setV({ ...v, [key]: e.target.value })} {...props} />
    </label>
  )
  return (
    <form onSubmit={submit} className="space-y-3">
      {field('id', 'Sensor ID (matches the firmware)', { required: true, disabled: !!sensor, pattern: '[A-Za-z0-9_\\-]{1,64}' })}
      {field('name', 'Name', { required: true, maxLength: 128 })}
      {field('location', 'Location', { maxLength: 128 })}
      <label className="block text-sm"><span className="text-muted">Type</span>
        <select className="input" value={v.type} onChange={(e) => setV({ ...v, type: e.target.value })}>
          {Object.entries(TYPE_LABEL).map(([k, l]) => <option key={k} value={k}>{l}</option>)}
        </select>
      </label>
      <div className="grid grid-cols-2 gap-3">
        {field('min_temp', 'Minimum °C', { type: 'number', step: '0.1', required: true })}
        {field('max_temp', 'Maximum °C', { type: 'number', step: '0.1', required: true })}
      </div>
      {error && <p role="alert" className="text-sm text-rose-500">{error}</p>}
      <button disabled={busy} className="w-full rounded-lg bg-sky-600 py-2 font-medium text-white hover:bg-sky-500 disabled:opacity-60">{busy ? 'Saving…' : 'Save sensor'}</button>
    </form>
  )
}
