import { useCallback, useEffect, useRef, useState } from 'react'
import { Alert, api, ApiError, openStream, Reading, Sensor, Stats } from './api'

const HISTORY = 60

export function useLive(onUnauthorized: () => void, onNewAlert: (a: Alert) => void) {
  const [sensors, setSensors] = useState<Sensor[] | null>(null)
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [stats, setStats] = useState<Stats | null>(null)
  const [history, setHistory] = useState<Record<string, Reading[]>>({})
  const [live, setLive] = useState(false)
  const [error, setError] = useState('')
  const loaded = useRef(new Set<string>())
  const notify = useRef(onNewAlert)
  notify.current = onNewAlert

  const refresh = useCallback(async () => {
    try {
      const [s, a, st] = await Promise.all([api.sensors(), api.alerts(), api.stats()])
      setSensors(s); setAlerts(a); setStats(st); setError('')
      for (const x of s) {
        if (loaded.current.has(x.id)) continue
        loaded.current.add(x.id)
        api.readings(x.id, HISTORY).then((r) => setHistory((h) => ({ ...h, [x.id]: r })), () => loaded.current.delete(x.id))
      }
    } catch (e) {
      if (e instanceof ApiError && e.status === 401) onUnauthorized()
      else setError(e instanceof Error ? e.message : 'Cannot reach the server')
    }
  }, [onUnauthorized])

  useEffect(() => {
    refresh()
    const close = openStream((ev) => {
      if (ev.type === 'reading') {
        const r = ev.data
        setSensors((list) => list && list.map((s) =>
          s.id === r.sensor_id && (!s.last_reading || Date.parse(r.timestamp) >= Date.parse(s.last_reading.timestamp))
            ? { ...s, last_reading: r, online: true } : s))
        setHistory((h) => ({ ...h, [r.sensor_id]: [...(h[r.sensor_id] ?? []), r].slice(-HISTORY) }))
      } else {
        if (ev.type === 'alert' && 'type' in ev.data && !ev.data.resolved) notify.current(ev.data)
        refresh()
      }
    }, (up) => {
      setLive(up)
      if (up) { loaded.current.clear(); refresh() } // catch up on anything missed
    })
    // Online/offline and aggregates change without an event.
    const poll = setInterval(refresh, 15_000)
    return () => { close(); clearInterval(poll) }
  }, [refresh])

  return { sensors, alerts, stats, history, live, error, refresh }
}
