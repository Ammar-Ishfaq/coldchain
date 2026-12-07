import React, { useState, useEffect } from 'react'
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

function App() {
  const [sensors, setSensors] = useState<Sensor[]>([])
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [stats, setStats] = useState<Record<string, any>>({})
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const fetchData = async () => {
    try {
      setLoading(true)
      setError('')

      const [sensorsRes, alertsRes, statsRes] = await Promise.all([
        fetch(`${API_BASE}/sensors`),
        fetch(`${API_BASE}/alerts/active`),
        fetch(`${API_BASE}/stats`),
      ])

      if (!sensorsRes.ok) throw new Error('Failed to fetch sensors')

      const sensorsData = await sensorsRes.json()
      const alertsData = await alertsRes.json()
      const statsData = await statsRes.json()

      setSensors(sensorsData.sensors || [])
      setAlerts(alertsData.alerts || [])
      setStats(statsData)
    } catch (err: any) {
      setError(err.message || 'Failed to load data')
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

  if (loading) {
    return (
      <div className="flex items-center justify-center min-h-screen bg-gray-50">
        <div className="text-lg text-gray-600">Loading ColdChain Dashboard...</div>
      </div>
    )
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen bg-gray-50">
        <div className="text-center">
          <div className="text-red-600 text-lg mb-2">Error: {error}</div>
          <button
            onClick={fetchData}
            className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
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
    />
  )
}

export default App
