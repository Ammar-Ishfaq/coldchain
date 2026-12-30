export interface Reading { id: number; sensor_id: string; temp: number; door_open: boolean; battery: number; timestamp: string }
export interface Sensor {
  id: string; name: string; location: string; type: string
  min_temp: number; max_temp: number; online: boolean; last_reading?: Reading
}
export interface Alert {
  id: number; sensor_id: string; type: string; message: string; temp: number
  resolved: boolean; created_at: string; acknowledged_at?: string
}
export interface Stats { total_sensors: number; active_alerts: number; avg_temp_last_hour: number; readings_today: number; mqtt_connected: boolean }
export interface Report { samples: number; min: number; max: number; avg: number; mkt: number; in_range_pct: number; excursions: number; minutes_outside: number }
export type LiveEvent =
  | { type: 'reading'; data: Reading }
  | { type: 'alert'; data: Alert | { id: number; status: string } }
  | { type: 'sensor'; data: Sensor }

export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message) }
}

const KEY = 'coldchain.apiKey'
export const getKey = () => localStorage.getItem(KEY) ?? ''
export const setKey = (k: string) => (k ? localStorage.setItem(KEY, k) : localStorage.removeItem(KEY))

/** Server time minus this machine's time, in ms. */
let skew = 0
export const serverNow = () => Date.now() + skew

async function request(path: string, init: RequestInit = {}) {
  const res = await fetch(`/api/v1${path}`, {
    signal: AbortSignal.timeout(10_000),
    ...init,
    headers: { 'X-API-Key': getKey(), 'Content-Type': 'application/json' },
  })
  const date = Date.parse(res.headers.get('date') ?? '')
  if (date) skew = Math.abs(date - Date.now()) > 2000 ? date - Date.now() : 0
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new ApiError(res.status, body.error ?? `Request failed (${res.status})`)
  }
  return res
}
const get = <T,>(path: string) => request(path).then((r) => r.json() as Promise<T>)

export const api = {
  sensors: () => get<{ sensors: Sensor[] }>('/sensors').then((d) => d.sensors),
  alerts: () => get<{ alerts: Alert[] }>('/alerts/active').then((d) => d.alerts),
  stats: () => get<Stats>('/stats'),
  readings: (id: string, limit: number) =>
    get<{ readings: Reading[] }>(`/sensors/${id}/readings?limit=${limit}`).then((d) => d.readings.reverse()),
  history: (id: string, hours: number) =>
    get<{ readings: Reading[] }>(`/sensors/${id}/readings?hours=${hours}`).then((d) => d.readings.reverse()),
  report: (id: string, hours: number) => get<{ report: Report }>(`/sensors/${id}/report?hours=${hours}`).then((d) => d.report),
  save: (s: Partial<Sensor>, isNew: boolean) =>
    request(isNew ? '/sensors' : `/sensors/${s.id}`, { method: isNew ? 'POST' : 'PUT', body: JSON.stringify(s) }),
  alert: (id: number, action: 'acknowledge' | 'resolve') => request(`/alerts/${id}/${action}`, { method: 'POST' }),
  async exportCsv(id: string, hours: number) {
    const blob = await (await request(`/sensors/${id}/export.csv?hours=${hours}`)).blob()
    const a = Object.assign(document.createElement('a'), { href: URL.createObjectURL(blob), download: `${id}.csv` })
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 1000)
  },
}

/** Server-Sent Events over fetch, because EventSource cannot send an API key header. */
export function openStream(onEvent: (e: LiveEvent) => void, onState: (up: boolean) => void) {
  const ctl = new AbortController()
  let delay = 1000
  ;(async () => {
    while (!ctl.signal.aborted) {
      const attempt = new AbortController()
      const stop = () => attempt.abort()
      ctl.signal.addEventListener('abort', stop)
      // The server pings every 15 s; silence means the link is dead.
      let watchdog = window.setTimeout(stop, 40_000)
      try {
        const res = await fetch('/api/v1/stream', { headers: { 'X-API-Key': getKey() }, signal: attempt.signal })
        if (!res.ok || !res.body) throw new Error('stream refused')
        onState(true)
        delay = 1000
        const reader = res.body.pipeThrough(new TextDecoderStream()).getReader()
        let buf = ''
        for (;;) {
          const { value, done } = await reader.read()
          if (done) break
          clearTimeout(watchdog)
          watchdog = window.setTimeout(stop, 40_000)
          buf += value
          const frames = buf.split('\n\n')
          buf = frames.pop()!
          for (const f of frames) if (f.startsWith('data: ')) onEvent(JSON.parse(f.slice(6)))
        }
      } catch {
        /* reconnect below */
      }
      clearTimeout(watchdog)
      ctl.signal.removeEventListener('abort', stop)
      if (ctl.signal.aborted) break
      onState(false)
      await new Promise((r) => setTimeout(r, delay))
      delay = Math.min(delay * 2, 15_000)
    }
  })()
  return () => ctl.abort()
}
