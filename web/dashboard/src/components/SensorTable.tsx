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

  const statusConfig: Record<
    string,
    { label: string; classes: string; icon: React.ReactNode }
  > = {
    normal: {
      label: 'Normal',
      classes: 'bg-green-100 text-green-800 border-green-200',
      icon: (
        <svg xmlns="http://www.w3.org/2000/svg" className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <polyline points="20 6 9 17 4 12"/>
        </svg>
      ),
    },
    hot: {
      label: 'Hot',
      classes: 'bg-red-100 text-red-800 border-red-200',
      icon: (
        <svg xmlns="http://www.w3.org/2000/svg" className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/>
        </svg>
      ),
    },
    cold: {
      label: 'Cold',
      classes: 'bg-blue-100 text-blue-800 border-blue-200',
      icon: (
        <svg xmlns="http://www.w3.org/2000/svg" className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/>
        </svg>
      ),
    },
    door_open: {
      label: 'Door Open',
      classes: 'bg-orange-100 text-orange-800 border-orange-200',
      icon: (
        <svg xmlns="http://www.w3.org/2000/svg" className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M3 21h18"/>
          <path d="M5 21V7l8-4 8 4v14"/>
          <path d="M14 7v14"/>
        </svg>
      ),
    },
    low_battery: {
      label: 'Low Battery',
      classes: 'bg-yellow-100 text-yellow-800 border-yellow-200',
      icon: (
        <svg xmlns="http://www.w3.org/2000/svg" className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <rect x="1" y="6" width="18" height="12" rx="2" ry="2"/>
          <line x1="23" y1="13" x2="23" y2="11"/>
        </svg>
      ),
    },
    unknown: {
      label: 'Unknown',
      classes: 'bg-gray-100 text-gray-800 border-gray-200',
      icon: (
        <svg xmlns="http://www.w3.org/2000/svg" className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <circle cx="12" cy="12" r="10"/>
          <path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/>
          <line x1="12" y1="17" x2="12.01" y2="17"/>
        </svg>
      ),
    },
  }

  const typeIcons: Record<string, React.ReactNode> = {
    vaccine_fridge: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <rect x="2" y="3" width="20" height="14" rx="2" ry="2"/>
        <line x1="8" y1="21" x2="16" y2="21"/>
        <line x1="12" y1="17" x2="12" y2="21"/>
      </svg>
    ),
    cold_room: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <rect x="3" y="3" width="18" height="18" rx="2" ry="2"/>
        <line x1="3" y1="9" x2="21" y2="9"/>
        <line x1="9" y1="21" x2="9" y2="9"/>
      </svg>
    ),
    truck: (
      <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <rect x="1" y="3" width="15" height="13"/>
        <polygon points="16 8 20 8 23 11 23 16 16 16"/>
        <circle cx="5.5" cy="18.5" r="2.5"/>
        <circle cx="18.5" cy="18.5" r="2.5"/>
      </svg>
    ),
  }

  const getTempColor = (temp: number, min: number, max: number) => {
    if (temp > max) return 'text-red-600 font-semibold'
    if (temp < min) return 'text-blue-600 font-semibold'
    return 'text-gray-900'
  }

  const BatteryBar = ({ level }: { level: number }) => {
    let barColor = 'bg-green-500'
    if (level <= 20) barColor = 'bg-red-500'
    else if (level <= 50) barColor = 'bg-yellow-500'

    return (
      <div className="flex items-center gap-2">
        <div className="w-12 h-2.5 bg-gray-200 rounded-full overflow-hidden flex-shrink-0" aria-hidden="true">
          <div
            className={`h-full ${barColor} rounded-full transition-all`}
            style={{ width: `${level}%` }}
          ></div>
        </div>
        <span className="text-sm text-gray-600 tabular-nums">{level}%</span>
      </div>
    )
  }

  if (sensors.length === 0) {
    return (
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-8 text-center text-gray-500"
        role="status"
      >
        No sensors registered yet.
      </div>
    )
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
      <div className="overflow-x-auto">
        <table className="w-full text-left">
          <caption className="sr-only">Sensor status and readings table</caption>
          <thead className="bg-gray-50 border-b border-gray-200">
            <tr>
              <th scope="col" className="px-4 py-3 text-sm font-semibold text-gray-700 uppercase tracking-wide">Sensor</th>
              <th scope="col" className="px-4 py-3 text-sm font-semibold text-gray-700 uppercase tracking-wide">Location</th>
              <th scope="col" className="px-4 py-3 text-sm font-semibold text-gray-700 uppercase tracking-wide">Temp</th>
              <th scope="col" className="px-4 py-3 text-sm font-semibold text-gray-700 uppercase tracking-wide">Status</th>
              <th scope="col" className="px-4 py-3 text-sm font-semibold text-gray-700 uppercase tracking-wide">Battery</th>
              <th scope="col" className="px-4 py-3 text-sm font-semibold text-gray-700 uppercase tracking-wide">Door</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-gray-100">
            {sensors.map((sensor) => {
              const status = getStatus(sensor)
              const config = statusConfig[status]
              const lr = sensor.last_reading
              return (
                <tr
                  key={sensor.id}
                  className="hover:bg-gray-50 focus-within:bg-blue-50 transition-colors"
                >
                  <td className="px-4 py-3">
                    <div className="flex items-center gap-2">
                      <span className="text-gray-400" title={sensor.type.replace('_', ' ')}>
                        {typeIcons[sensor.type] || typeIcons.cold_room}
                      </span>
                      <div>
                        <div className="font-medium text-gray-900">{sensor.name}</div>
                        <div className="text-xs text-gray-400 tabular-nums">{sensor.id}</div>
                      </div>
                    </div>
                  </td>
                  <td className="px-4 py-3 text-sm text-gray-600">{sensor.location}</td>
                  <td className="px-4 py-3">
                    {lr ? (
                      <span className={`font-mono text-sm tabular-nums ${getTempColor(lr.temp, sensor.min_temp, sensor.max_temp)}`}
                        aria-label={`Temperature ${lr.temp.toFixed(1)} degrees celsius`}
                      >
                        {lr.temp.toFixed(1)}<small className="ml-0.5">°C</small>
                      </span>
                    ) : (
                      <span className="text-gray-400 text-sm">---</span>
                    )}
                  </td>
                  <td className="px-4 py-3">
                    <span
                      className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium border ${config.classes}`}
                      title={`Status: ${config.label}`}
                    >
                      <span aria-hidden="true">{config.icon}</span>
                      {config.label}
                    </span>
                  </td>
                  <td className="px-4 py-3">
                    {lr ? (
                      <BatteryBar level={lr.battery} />
                    ) : (
                      <span className="text-gray-400 text-sm">---</span>
                    )}
                  </td>
                  <td className="px-4 py-3">
                    {lr?.door_open ? (
                      <span className="inline-flex items-center gap-1 text-orange-600 font-medium text-sm"
                        aria-label="Door is open"
                      >
                        <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <path d="M3 21h18"/>
                          <path d="M5 21V7l8-4 8 4v14"/>
                          <path d="M14 7v14"/>
                        </svg>
                        Open
                      </span>
                    ) : (
                      <span className="inline-flex items-center gap-1 text-gray-500 text-sm"
                        aria-label="Door is closed"
                      >
                        <svg xmlns="http://www.w3.org/2000/svg" className="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                          <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
                          <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
                        </svg>
                        Closed
                      </span>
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
