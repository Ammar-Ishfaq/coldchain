import { useState, useEffect } from 'react'
import Dashboard from './pages/Dashboard'

const API_BASE = '/api/v1'

export interface Sensor {
  id: string
  name: string
  location: string
  type: string
  min_temp: number
  max_temp: number
  created_at: string
  last_reading?: Reading
}

export interface Reading {
  id: number
  sensor_id: string
  temp: number
  door_open: boolean
  battery: number
  timestamp: string
}

export interface Alert {
  id: number
  sensor_id: string
  type: string
  message: string
  temp?: number
  resolved: boolean
  created_at: string
}

export interface DashboardStats {
  total_sensors: number
  active_alerts: number
  avg_temp_last_hour: number
  readings_today: number
}

function App() {
  const [sensors, setSensors] = useState<Sensor[]>([])
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [stats, setStats] = useState<DashboardStats>({
    total_sensors: 0,
    active_alerts: 0,
    avg_temp_last_hour: 0,
    readings_today: 0,
  })
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null)

  const apiKey = (import.meta as any).env?.VITE_API_KEY || 'dev-key-change-in-production' // See .env.example

  const fetchData = async () => {
    const controller = new AbortController()
    const timeoutId = setTimeout(() => controller.abort(), 10000)

    try {
      setLoading(true)
      setError('')

      const headers: Record<string, string> = {
        'Content-Type': 'application/json',
        'X-API-Key': apiKey,
      }

      const [sensorsRes, alertsRes, statsRes] = await Promise.all([
        fetch(`${API_BASE}/sensors`, { headers, signal: controller.signal }),
        fetch(`${API_BASE}/alerts/active`, { headers }),
        fetch(`${API_BASE}/stats`, { headers }),
      ])
      clearTimeout(timeoutId)

      if (!sensorsRes.ok) {
        const data = await sensorsRes.json().catch(() => ({} as { error?: string }))
        throw new Error(data.error || `Sensors fetch failed: ${sensorsRes.status}`)
      }
      if (!alertsRes.ok) {
        throw new Error(`Alerts fetch failed: ${alertsRes.status}`)
      }
      if (!statsRes.ok) {
        throw new Error(`Stats fetch failed: ${statsRes.status}`)
      }

      const sensorsData = await sensorsRes.json()
      const alertsData = await alertsRes.json()
      const statsData = await statsRes.json()

      setSensors(sensorsData.sensors || [])
      setAlerts(alertsData.alerts || [])
      setStats({
        total_sensors: statsData.total_sensors || 0,
        active_alerts: statsData.active_alerts || 0,
        avg_temp_last_hour: statsData.avg_temp_last_hour || 0,
        readings_today: statsData.readings_today || 0,
      })
      setLastUpdated(new Date())
    } catch (err: any) {
      if (err.name === 'AbortError') {
        setError('Request timed out')
      } else {
        setError(err.message || 'Failed to load data')
      }
      console.error(err)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
    const interval = setInterval(fetchData, 30000)
    return () => clearInterval(interval)
  }, [])

  if (loading && sensors.length === 0) {
    return (
      <div
        className="flex items-center justify-center min-h-screen bg-gray-50"
        role="status"
        aria-live="polite"
        aria-busy="true"
      >
        <div className="flex flex-col items-center gap-3">
          <div
            className="w-8 h-8 border-4 border-blue-200 border-t-blue-600 rounded-full animate-spin"
            aria-hidden="true"
          ></div>
          <div className="text-lg text-gray-600">Loading ColdChain Dashboard...</div>
        </div>
      </div>
    )
  }

  if (error) {
    return (
      <div
        className="flex items-center justify-center min-h-screen bg-gray-50"
        role="alert"
        aria-live="assertive"
      >
        <div className="text-center max-w-md px-4">
          <div className="text-red-600 text-lg mb-2 font-semibold">Error: {error}</div>
          <button
            onClick={fetchData}
            className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-400 focus:ring-offset-2 transition"
          >
            Retry
          </button>
        </div>
      </div>
    )
  }

  return (
    <Dashboard
      sensors={sensors}
      alerts={alerts}
      stats={stats}
      onRefresh={fetchData}
      lastUpdated={lastUpdated}
      loading={loading}
    />
  )
}

export default App
