import { motion } from 'motion/react'
import { useEffect, useState } from 'react'
import { Area, AreaChart, CartesianGrid, ReferenceArea, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { api, Reading, Report, Sensor } from '../api'
import { Num, STATUS, statusOf } from '../ui'

const RANGES = [1, 6, 24, 168]

export default function Detail({ sensor: s, history, onEdit }: { sensor: Sensor; history: Reading[]; onEdit: () => void }) {
  const [hours, setHours] = useState(24)
  const [data, setData] = useState<Reading[]>([])
  const [report, setReport] = useState<Report | null>(null)
  const [error, setError] = useState('')
  const latest = history[history.length - 1]?.timestamp

  useEffect(() => {
    let stale = false
    Promise.all([api.history(s.id, hours), api.report(s.id, hours)]).then(([rs, rep]) => {
      if (stale) return
      setData(rs); setReport(rep); setError('')
    }, (e) => !stale && setError(e.message))
    return () => { stale = true }
  }, [s.id, s.min_temp, s.max_temp, hours, latest])

  const color = STATUS[statusOf(s)].color
  const points = data.map((r) => ({ t: new Date(r.timestamp).getTime(), temp: r.temp }))
  const fmt = (t: number) => new Date(t).toLocaleTimeString([], hours > 24 ? { weekday: 'short', hour: '2-digit' } : { hour: '2-digit', minute: '2-digit' })
  const metrics: [string, number, number, string][] = report ? [
    ['In range', report.in_range_pct, 1, '%'], ['Mean kinetic', report.mkt, 2, '°C'], ['Average', report.avg, 2, '°C'],
    ['Min', report.min, 1, '°C'], ['Max', report.max, 1, '°C'], ['Excursions', report.excursions, 0, ''], ['Time outside', report.minutes_outside, 0, ' min'],
  ] : []

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center gap-2" role="group" aria-label="Time range">
        {RANGES.map((h) => (
          <button key={h} onClick={() => setHours(h)} aria-pressed={h === hours} className="btn relative">
            {h === hours && <motion.span layoutId="range" className="absolute inset-0 rounded-lg bg-sky-500/25" />}
            <span className="relative">{h === 168 ? '7d' : `${h}h`}</span>
          </button>
        ))}
        <span className="flex-1" />
        <button className="btn" onClick={onEdit}>Edit limits</button>
        <button className="btn" onClick={() => api.exportCsv(s.id, hours).catch((e) => setError(e.message))}>Export CSV</button>
      </div>
      {error && <p role="alert" className="text-sm text-rose-500">{error}</p>}
      <div className="h-72">
        <ResponsiveContainer>
          <AreaChart data={points} margin={{ left: -18, right: 8 }}>
            <defs><linearGradient id="fill" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={color} stopOpacity={0.45} /><stop offset="100%" stopColor={color} stopOpacity={0} />
            </linearGradient></defs>
            <CartesianGrid stroke="rgb(var(--line))" vertical={false} />
            <XAxis dataKey="t" type="number" domain={['dataMin', 'dataMax']} tickFormatter={fmt} tick={{ fontSize: 11 }} minTickGap={40} />
            <YAxis tick={{ fontSize: 11 }} unit="°" domain={[(lo: number) => Math.floor(Math.min(lo, s.min_temp) - 1), (hi: number) => Math.ceil(Math.max(hi, s.max_temp) + 1)]} />
            <ReferenceArea y1={s.min_temp} y2={s.max_temp} fill="#2dd4bf" fillOpacity={0.09} />
            <Tooltip labelFormatter={(t: number) => new Date(t).toLocaleString()} formatter={(v: number) => [`${v.toFixed(2)} °C`, 'Temperature']}
              contentStyle={{ background: 'rgb(var(--surface))', border: '1px solid rgb(var(--line))', borderRadius: 10 }} />
            <Area type="monotone" dataKey="temp" stroke={color} strokeWidth={2} fill="url(#fill)" baseValue="dataMin" />
          </AreaChart>
        </ResponsiveContainer>
      </div>
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        {report?.samples ? metrics.map(([label, v, d, unit], i) => (
          <motion.div key={label} initial={{ opacity: 0, y: 8 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: i * 0.04 }} className="rounded-xl border border-line p-3">
            <dt className="text-xs text-muted">{label}</dt>
            <dd className="text-xl font-semibold"><Num value={v} digits={d} />{unit}</dd>
          </motion.div>
        )) : report && <p className="text-sm text-muted">No readings in this period.</p>}
      </dl>
    </div>
  )
}
