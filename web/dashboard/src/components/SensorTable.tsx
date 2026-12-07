import React from 'react'
import { Sensor } from '../App'

interface SensorTableProps {
  sensors: Sensor[]
}

const SensorTable: React.FC<SensorTableProps> = ({ sensors }) => {
  const getStatus = (sensor: Sensor): string => {
    if (!sensor.last_reading) return 'unknown'
    const temp = sensor.last_reading.temp
    if (temp > sensor.max_temp) return 'hot'
    if (temp < sensor.min_temp) return 'cold'
    if (sensor.last_reading.door_open) return 'door_open'
    if (sensor.last_reading.battery < 20) return 'low_battery'
    return 'normal'
  }

  const statusColors: Record<string, string> = {
    normal: 'bg-green-100 text-green-800',
    hot: 'bg-red-100 text-red-800',
    cold: 'bg-blue-100 text-blue-800',
    door_open: 'bg-orange-100 text-orange-800',
    low_battery: 'bg-yellow-100 text-yellow-800',
    unknown: 'bg-gray-100 text-gray-800',
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full text-left">
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th className="px-4 py-3 text-xs font-medium text-gray-500 uppercase">Sensor</th>
              <th className="px-4 py-3 text-xs font-medium text-gray-500 uppercase">Location</th>
              <th className="px-4 py-3 text-xs font-medium text-gray-500 uppercase">Temp</th>
              <th className="px-4 py-3 text-xs font-medium text-gray-500 uppercase">Status</th>
              <th className="px-4 py-3 text-xs font-medium text-gray-500 uppercase">Battery</th>
              <th className="px-4 py-3 text-xs font-medium text-gray-500 uppercase">Door</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {sensors.map((sensor) => {
              const status = getStatus(sensor)
              const lr = sensor.last_reading
              return (
                <tr key={sensor.id} className="hover:bg-gray-50">
                  <td className="px-4 py-3">
                    <div className="font-medium text-gray-900">{sensor.name}</div>
                    <div className="text-xs text-gray-500">{sensor.id}</div>
                  </td>
                  <td className="px-4 py-3 text-sm text-gray-600">{sensor.location}</td>
                  <td className="px-4 py-3">
                    <span className="font-mono font-medium">
                      {lr ? `${lr.temp.toFixed(1)}°C` : '---'}
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    <span className={`inline-block px-2 py-1 rounded-full text-xs font-medium ${statusColors[status]}`}>
                      {status.replace('_', ' ')}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-sm">
                    {lr ? `${lr.battery}%` : '---'}
                  </td>
                  <td className="px-4 py-3">
                    {lr?.door_open ? (
                      <span className="text-orange-600 font-medium">Open</span>
                    ) : (
                      <span className="text-gray-500">Closed</span>
                    )}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>
    </div>
  )
}

export default SensorTable
