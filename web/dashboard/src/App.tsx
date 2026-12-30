import { AnimatePresence, motion, MotionConfig } from 'motion/react'
import { FormEvent, lazy, Suspense, useCallback, useEffect, useState } from 'react'
import { Alert, getKey, Sensor, setKey } from './api'
import AlertFeed from './components/AlertFeed'
import SensorCard from './components/SensorCard'
import SensorForm from './components/SensorForm'
import { Modal, Num, statusOf } from './ui'
import { useLive } from './useLive'

// The charting library is only needed once a sensor is opened.
const Detail = lazy(() => import('./components/Detail'))

export default function App() {
  const [authed, setAuthed] = useState(() => !!getKey())
  const [rejected, setRejected] = useState(false)
  const signOut = useCallback(() => { setKey(''); setAuthed(false) }, [])
  const unauthorized = useCallback(() => { setRejected(true); signOut() }, [signOut])
  return (
    <MotionConfig reducedMotion="user">
      {authed
        ? <Dashboard onUnauthorized={unauthorized} onSignOut={() => { setRejected(false); signOut() }} />
        : <Login rejected={rejected} onLogin={(k) => { setKey(k); setAuthed(true) }} />}
    </MotionConfig>
  )
}

function Login({ onLogin, rejected }: { onLogin: (k: string) => void; rejected: boolean }) {
  const [v, setV] = useState('')
  const submit = (e: FormEvent) => { e.preventDefault(); if (v.trim()) onLogin(v.trim()) }
  return (
    <main className="grid min-h-dvh place-items-center p-4">
      <motion.form onSubmit={submit} initial={{ opacity: 0, y: 30 }} animate={{ opacity: 1, y: 0 }} className="card w-full max-w-sm p-8 text-center">
        <motion.img src="/icon.svg" alt="" className="mx-auto mb-4 h-20 w-20" initial={{ scale: 0.6, rotate: -12 }} animate={{ scale: 1, rotate: 0 }} transition={{ type: 'spring', bounce: 0.5 }} />
        <h1 className="text-2xl font-bold">ColdChain</h1>
        <p className="mb-6 text-sm text-muted">Enter your API key to open the control room.</p>
        <label className="sr-only" htmlFor="key">API key</label>
        <input id="key" type="password" autoFocus className="input" placeholder="API key" value={v} onChange={(e) => setV(e.target.value)} />
        {rejected && <motion.p role="alert" animate={{ x: [0, -8, 8, -4, 4, 0] }} className="mt-2 text-sm text-rose-500">That key was rejected.</motion.p>}
        <button className="mt-4 w-full rounded-lg bg-sky-600 py-2 font-medium text-white hover:bg-sky-500">Connect</button>
      </motion.form>
    </main>
  )
}

function Dashboard({ onUnauthorized, onSignOut }: { onUnauthorized: () => void; onSignOut: () => void }) {
  const [toasts, setToasts] = useState<Alert[]>([])
  const toast = useCallback((a: Alert) => {
    setToasts((t) => [...t.filter((x) => x.id !== a.id), a].slice(-3))
    setTimeout(() => setToasts((t) => t.filter((x) => x.id !== a.id)), 6000)
  }, [])
  const { sensors, alerts, stats, history, live, error, refresh } = useLive(onUnauthorized, toast)
  const [selected, setSelected] = useState<string | null>(null)
  const [editing, setEditing] = useState<{ sensor?: Sensor } | null>(null)
  const [theme, setTheme] = useState(() => localStorage.getItem('coldchain.theme') ?? 'dark')
  useEffect(() => { document.documentElement.dataset.theme = theme; localStorage.setItem('coldchain.theme', theme) }, [theme])
  const current = sensors?.find((s) => s.id === selected)
  // Retain the last selection so the drawer can animate out with its content.
  const [shown, setShown] = useState<Sensor>()
  if (current && current !== shown) setShown(current)

  const kpis = stats && [
    { label: 'Sensors online', value: sensors?.filter((s) => s.online).length ?? 0, suffix: ` / ${stats.total_sensors}`, digits: 0 },
    { label: 'Active alerts', value: stats.active_alerts, digits: 0, warn: stats.active_alerts > 0 },
    { label: 'In range now', value: sensors?.filter((s) => statusOf(s) === 'ok').length ?? 0, suffix: ` / ${stats.total_sensors}`, digits: 0 },
    { label: 'Readings today', value: stats.readings_today, digits: 0 },
  ]

  return (
    <div className="mx-auto max-w-7xl p-4 sm:p-6">
      <header className="mb-6 flex flex-wrap items-center gap-3">
        <h1 className="mr-auto flex items-center gap-2.5 text-2xl font-bold"><img src="/icon.svg" alt="" className="h-9 w-9" />ColdChain</h1>
        <span className="flex items-center gap-2 text-sm text-muted" role="status">
          <span className="relative flex h-2.5 w-2.5">
            {live && <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-teal-400 opacity-75 motion-reduce:hidden" />}
            <span className={`relative h-2.5 w-2.5 rounded-full ${live ? 'bg-teal-400' : 'bg-rose-500'}`} />
          </span>
          {live ? (stats?.mqtt_connected === false ? 'MQTT broker down' : 'Live') : 'Reconnecting…'}
        </span>
        <button className="btn" onClick={() => setEditing({})}>+ Sensor</button>
        <button className="btn" onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')} aria-label="Toggle theme">{theme === 'dark' ? '☀️' : '🌙'}</button>
        <button className="btn" onClick={onSignOut}>Sign out</button>
      </header>

      {error && <p role="alert" className="card mb-4 border-rose-500 p-3 text-sm text-rose-500">{error}. Showing the last data received.</p>}

      <div className="mb-6 grid grid-cols-2 gap-4 lg:grid-cols-4">
        {kpis ? kpis.map((k, i) => (
          <motion.div key={k.label} initial={{ opacity: 0, y: 16 }} animate={{ opacity: 1, y: 0 }} transition={{ delay: i * 0.08 }} className="card p-4">
            <p className="text-sm text-muted">{k.label}</p>
            <p className={`text-3xl font-bold ${k.warn ? 'text-rose-500' : ''}`}><Num value={k.value} digits={k.digits} /><span className="text-lg text-muted">{k.suffix}</span></p>
          </motion.div>
        )) : [0, 1, 2, 3].map((i) => <div key={i} className="card h-24 animate-pulse" />)}
      </div>

      <main className="grid gap-6 lg:grid-cols-[1fr_22rem]">
        <div className="grid content-start gap-4 sm:grid-cols-2">
          {sensors === null && [0, 1, 2, 3].map((i) => <div key={i} className="card h-64 animate-pulse" />)}
          {sensors?.length === 0 && <p className="card p-8 text-center text-muted sm:col-span-2">No sensors yet. Add one to begin.</p>}
          {sensors?.map((s, i) => <SensorCard key={s.id} sensor={s} index={i} history={history[s.id] ?? []} onOpen={() => setSelected(s.id)} />)}
        </div>
        <aside><AlertFeed alerts={alerts} sensors={sensors ?? []} onChange={refresh} /></aside>
      </main>

      <Modal side open={!!current} onClose={() => setSelected(null)} title={shown?.name ?? ''}>
        {shown && <Suspense fallback={<div className="h-72 animate-pulse" />}><Detail key={shown.id} sensor={current ?? shown} history={history[shown.id] ?? []} onEdit={() => { setSelected(null); setEditing({ sensor: current }) }} /></Suspense>}
      </Modal>
      <Modal open={!!editing} onClose={() => setEditing(null)} title={editing?.sensor ? 'Edit sensor' : 'Add sensor'}>
        {editing && <SensorForm sensor={editing.sensor} onDone={() => { setEditing(null); refresh() }} />}
      </Modal>

      <div className="pointer-events-none fixed bottom-4 right-4 z-50 w-80 max-w-[calc(100vw-2rem)] space-y-2" aria-live="assertive">
        <AnimatePresence>
          {toasts.map((a) => (
            <motion.div key={a.id} layout initial={{ opacity: 0, y: 40, scale: 0.9 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0, x: 80 }}
              className="card border-rose-500/60 p-3 text-sm shadow-xl">
              <p className="font-semibold">{sensors?.find((s) => s.id === a.sensor_id)?.name ?? a.sensor_id}</p>
              <p className="text-muted">{a.message}</p>
            </motion.div>
          ))}
        </AnimatePresence>
      </div>
    </div>
  )
}
