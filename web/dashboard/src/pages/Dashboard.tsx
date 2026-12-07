import React from 'react'
import { Sensor, Alert, Reading } from '../App'
import SensorTable from '../components/SensorTable'
import TempChart from '../components/TempChart'

interface DashboardProps {
  sensors: Sensor[]
  alerts: Alert[]
  stats: Record<string, any>
  onRefresh: () => void
}

const Dashboard: React.FC<DashboardProps> = ({ sensors, alerts, stats, onRefresh }) => {
  const activeAlerts = alerts.length

  const getStatusColor = (status: string) => {
    switch (status) {
      case 'normal': return 'bg-green-100 text-green-800'
      case 'hot': return 'bg-red-100 text-red-800'
      case 'cold': return 'bg-blue-100 text-blue-800'
      case 'door_open': return 'bg-orange-100 text-orange-800'
      case 'low_battery': return 'bg-yellow-100 text-yellow-800'
      default: return 'bg-gray-100 text-gray-800'
    }
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">ColdChain Monitor</h1>
            <p className="text-sm text-gray-500">Real-time temperature monitoring</p>
          </div>
          <div className="flex items-center gap-4">
            {activeAlerts > 0 && (
              <div className="px-3 py-1 bg-red-100 text-red-800 rounded-full text-sm font-medium">
                {activeAlerts} Active Alert{activeAlerts !== 1 ? 's' : ''}
              </div>
            )}
            <button
              onClick={onRefresh}
              className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition"
            >
              Refresh
            </button>
          </div>
        </div>
      </header>

      <div className="max-w-7xl mx-auto px-4 py-6">
        {/* Stats Cards */}
        <div className="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
          <StatCard
            title="Total Sensors"
            value={stats.total_sensors || sensors.length}
            color="blue"
          />
          <StatCard
            title="Active Alerts"
            value={activeAlerts}
            color={activeAlerts > 0 ? 'red' : 'green'}
          />
          <StatCard
            title="Avg Temp (1h)"
            value={`${(stats.avg_temp_last_hour || 0).toFixed(1)}°C`}
            color="blue"
          />
          <StatCard
            title="Readings Today"
            value={stats.readings_today || 0}
            color="purple"
          />
        </div>

        {/* Alerts Section */}
        {alerts.length > 0 && (
          <div className="mb-6">
            <h2 className="text-lg font-semibold text-gray-900 mb-3">Active Alerts</h2>
            <div className="bg-white rounded-lg shadow-sm border border-red-200 overflow-hidden">
              {alerts.map((alert) => (
                <div
                  key={alert.id}
                  className="p-4 border-b border-red-100 flex items-center gap-3"
                >
                  <div className="w-2 h-2 rounded-full bg-red-500"></div>
                  <div className="flex-1">
                    <div className="font-medium text-gray-900">{alert.type}</div>
                    <div className="text-sm text-gray-600">{alert.message}</div>
                  </div>
                  <div className="text-sm text-gray-500">{alert.sensor_id}</div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Main Content Grid */}
        <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
          {/* Sensor Table */}
          <div className="lg:col-span-2">
            <h2 className="text-lg font-semibold text-gray-900 mb-3">Sensors</h2>
            <SensorTable sensors={sensors} />
          </div>

          {/* Charts */}
          <div>
            <h2 className="text-lg font-semibold text-gray-900 mb-3">Temperature Trend</h2>
            <TempChart sensors={sensors} />
          </div>
        </div>
      </div>
    </div>
  )
}

const StatCard: React.FC<{ title: string; value: string | number; color: string }> = ({
  title,
  value,
  color,
}) => {
  const colorMap: Record<string, string> = {
    blue: 'bg-blue-50 border-blue-200 text-blue-800',
    green: 'bg-green-50 border-green-200 text-green-800',
    red: 'bg-red-50 border-red-200 text-red-800',
    purple: 'bg-purple-50 border-purple-200 text-purple-800',
  }

  return (
    <div className={`rounded-lg border p-4 ${colorMap[color] || colorMap.blue}`}>
      <div className="text-sm font-medium opacity-80">{title}</div>
      <div className="text-2xl font-bold mt-1">{value}</div>
    </div>
  )
}

export default Dashboard
