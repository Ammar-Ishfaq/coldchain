import React from 'react'
import { Sensor, Alert, DashboardStats } from '../App'
import SensorTable from '../components/SensorTable'
import TempChart from '../components/TempChart'

interface DashboardProps {
  sensors: Sensor[]
  alerts: Alert[]
  stats: DashboardStats
  onRefresh: () => void
  lastUpdated: Date | null
  loading: boolean
}

const Dashboard: React.FC<DashboardProps> = ({ sensors, alerts, stats, onRefresh, lastUpdated, loading }) => {
  const activeAlerts = alerts.length

  const formatTime = (d: Date) => {
    return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  }

  return (
    <div className="min-h-screen bg-gray-50">
      <a href="#main-content" className="sr-only focus:not-sr-only focus:absolute focus:z-50 focus:bg-blue-600 focus:text-white focus:px-4 focus:py-2 focus:rounded">
        Skip to main content
      </a>

      <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 py-4 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center text-white" aria-hidden="true">
              <svg xmlns="http://www.w3.org/2000/svg" className="w-6 h-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M14 4v10.54a4 4 0 1 1-4 0V4a2 2 0 0 1 4 0Z"/>
                <line x1="12" y1="12" x2="12" y2="12.01"/>
              </svg>
            </div>
            <div>
              <h1 className="text-xl sm:text-2xl font-bold text-gray-900">ColdChain Monitor</h1>
              <p className="text-sm text-gray-500">Real-time temperature monitoring</p>
            </div>
          </div>
          <div className="flex items-center gap-3">
            {activeAlerts > 0 && (
              <div
                className="flex items-center gap-1.5 px-3 py-1.5 bg-red-50 text-red-700 rounded-full text-sm font-medium border border-red-200"
                role="status"
                aria-label={`${activeAlerts} active alerts`}
              >
                <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                  <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/>
                  <line x1="12" y1="9" x2="12" y2="13"/>
                  <line x1="12" y1="17" x2="12.01" y2="17"/>
                </svg>
                {activeAlerts} Alert{activeAlerts !== 1 ? 's' : ''}
              </div>
            )}
            <button
              onClick={onRefresh}
              disabled={loading}
              className="flex items-center gap-1.5 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-400 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed transition min-h-[44px]"
              aria-label="Refresh dashboard data"
            >
              <svg xmlns="http://www.w3.org/2000/svg" className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <polyline points="23 4 23 10 17 10"/>
                <polyline points="1 20 1 14 7 14"/>
                <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>
              </svg>
              Refresh
            </button>
          </div>
        </div>
      </header>

      <main id="main-content" className="max-w-7xl mx-auto px-4 py-6">
        {lastUpdated && (
          <div className="text-xs text-gray-400 mb-4" aria-live="polite">
            Last updated: {formatTime(lastUpdated)}
          </div>
        )}

        {/* Stats Cards */}
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-3 sm:gap-4 mb-6">
          <StatCard
            title="Total Sensors"
            value={stats.total_sensors || sensors.length}
            color="blue"
            icon={
              <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
                <line x1="8" y1="21" x2="16" y2="21"/>
                <line x1="12" y1="17" x2="12" y2="21"/>
              </svg>
            }
          />
          <StatCard
            title="Active Alerts"
            value={activeAlerts}
            color={activeAlerts > 0 ? 'red' : 'green'}
            icon={
              <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"/>
                <line x1="12" y1="9" x2="12" y2="13"/>
                <line x1="12" y1="17" x2="12.01" y2="17"/>
              </svg>
            }
          />
          <StatCard
            title="Avg Temp (1h)"
            value={`${(stats.avg_temp_last_hour || 0).toFixed(1)}°C`}
            color="blue"
            icon={
              <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/>
              </svg>
            }
          />
          <StatCard
            title="Readings Today"
            value={stats.readings_today || 0}
            color="purple"
            icon={
              <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
              </svg>
            }
          />
        </div>

        {/* Alerts Section */}
        {alerts.length > 0 && (
          <section className="mb-6" aria-label="Active alerts">
            <h2 className="text-lg font-semibold text-gray-900 mb-3">Active Alerts</h2>
            <div className="space-y-2">
              {alerts.slice(0, 10).map((alert) => (
                <AlertCard key={alert.id} alert={alert} />
              ))}
              {alerts.length > 10 && (
                <div className="text-sm text-gray-500 px-4">+{alerts.length - 10} more alerts</div>
              )}
            </div>
          </section>
        )}

        {/* Main Content Grid */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2">
            <section aria-label="Sensor list">
              <h2 className="text-lg font-semibold text-gray-900 mb-3">Sensors</h2>
              <SensorTable sensors={sensors} />
            </section>
          </div>

          <div>
            <section aria-label="Temperature chart">
              <h2 className="text-lg font-semibold text-gray-900 mb-3">Temperature Trend</h2>
              <TempChart sensors={sensors} />
            </section>
          </div>
        </div>
      </main>
    </div>
  )
}

const StatCard: React.FC<{ title: string; value: string | number; color: string; icon: React.ReactNode }> = ({
  title,
  value,
  color,
  icon,
}) => {
  const colorMap: Record<string, string> = {
    blue: 'bg-blue-50 border-blue-200 text-blue-700',
    green: 'bg-green-50 border-green-200 text-green-700',
    red: 'bg-red-50 border-red-200 text-red-700',
    purple: 'bg-purple-50 border-purple-200 text-purple-700',
  }

  return (
    <div className={`rounded-lg border p-4 ${colorMap[color] || colorMap.blue}`}>
      <div className="flex items-center gap-2 mb-2">
        <span className="opacity-70" aria-hidden="true">{icon}</span>
        <div className="text-sm font-medium opacity-80">{title}</div>
      </div>
      <div className="text-2xl font-bold">{value}</div>
    </div>
  )
}

const AlertCard: React.FC<{ alert: Alert }> = ({ alert }) => {
  const alertIcons: Record<string, React.ReactNode> = {
    HIGH_TEMP: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/>
      </svg>
    ),
    LOW_TEMP: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/>
      </svg>
    ),
    DOOR_OPEN: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <path d="M3 21h18"/>
        <path d="M5 21V7l8-4 8 4v14"/>
        <path d="M14 7v14"/>
      </svg>
    ),
    BATTERY_LOW: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-5 h-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <rect x="1" y="6" width="18" height="12" rx="2" ry="2"/>
        <line x1="23" y1="13" x2="23" y2="11"/>
      </svg>
    ),
  }

  const alertColors: Record<string, string> = {
    HIGH_TEMP: 'bg-red-50 border-red-200 text-red-800',
    LOW_TEMP: 'bg-blue-50 border-blue-200 text-blue-800',
    DOOR_OPEN: 'bg-orange-50 border-orange-200 text-orange-800',
    BATTERY_LOW: 'bg-yellow-50 border-yellow-200 text-yellow-800',
  }

  return (
    <div
      className={`flex items-center gap-3 p-3 rounded-lg border ${alertColors[alert.type] || 'bg-gray-50 border-gray-200 text-gray-800'}`}
      role="alert"
      aria-label={`${alert.type} alert for ${alert.sensor_id}: ${alert.message}`}
    >
      <div className="flex-shrink-0 opacity-70" aria-hidden="true">
        {alertIcons[alert.type] || alertIcons.HIGH_TEMP}
      </div>
      <div className="flex-1 min-w-0">
        <div className="font-medium text-sm">{alert.type.replace('_', ' ')}</div>
        <div className="text-sm opacity-80 truncate">{alert.message}</div>
      </div>
      <div className="text-xs opacity-60 flex-shrink-0">{alert.sensor_id}</div>
    </div>
  )
}

export default Dashboard
