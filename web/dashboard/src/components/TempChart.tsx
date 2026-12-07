import React, { useState, useEffect, useMemo } from 'react'
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  ReferenceLine,
} from 'recharts'
import { Sensor, Reading } from '../App'

const COLORS = ['#2563eb', '#dc2626', '#059669', '#d97706', '#7c3aed']

interface TempChartProps {
  sensors: Sensor[]
}

const TempChart: React.FC<TempChartProps> = ({ sensors }) => {
  const [readingsMap, setReadingsMap] = useState<Record<string, Reading[]>>({})
  const [loading, setLoading] = useState(true)

  const apiKey = (import.meta as any).env?.VITE_API_KEY || 'dev-key-change-in-production'

  useEffect(() => {
    const controller = new AbortController()

    async function fetchReadings() {
      setLoading(true)
      const headers = { 'X-API-Key': apiKey }
      const newMap: Record<string, Reading[]> = {}

      await Promise.all(
        sensors.map(async (sensor) => {
          try {
            const res = await fetch(`/api/v1/sensors/${sensor.id}/readings?limit=24`, {
              headers,
              signal: controller.signal,
            })
            if (!res.ok) return
            const data = await res.json()
            newMap[sensor.id] = (data.readings || []).reverse()
          } catch (e) {
            // ignore fetch errors for chart
          }
        })
      )

      setReadingsMap(newMap)
      setLoading(false)
    }

    if (sensors.length > 0) {
      fetchReadings()
    }

    return () => controller.abort()
  }, [sensors])

  const chartData = useMemo(() => {
    if (Object.keys(readingsMap).length === 0) return []

    const timeSet = new Set<string>()
    Object.values(readingsMap).forEach((readings) => {
      readings.forEach((r) => {
        const t = new Date(r.timestamp)
        const label = `${t.getHours().toString().padStart(2, '0')}:${t.getMinutes().toString().padStart(2, '0')}`
        timeSet.add(label)
      })
    })

    const times = Array.from(timeSet).sort()
    return times.map((timeLabel) => {
      const point: Record<string, string | number> = { time: timeLabel }
      sensors.forEach((sensor) => {
        const reading = readingsMap[sensor.id]?.find((r) => {
          const t = new Date(r.timestamp)
          const label = `${t.getHours().toString().padStart(2, '0')}:${t.getMinutes().toString().padStart(2, '0')}`
          return label === timeLabel
        })
        if (reading) {
          point[sensor.id] = reading.temp
        }
      })
      return point
    })
  }, [readingsMap, sensors])

  // Calculate threshold lines from first sensor (simplified)
  const thresholdMin = sensors.length > 0 ? sensors[0].min_temp : undefined
  const thresholdMax = sensors.length > 0 ? sensors[0].max_temp : undefined

  if (loading) {
    return (
      <div
        className="bg-white rounded-lg shadow-sm border border-gray-200 p-8 text-center text-gray-500"
        role="status"
        aria-live="polite"
      >
        <div className="flex flex-col items-center gap-2">
          <div className="w-6 h-6 border-3 border-gray-200 border-t-blue-600 rounded-full animate-spin"
            aria-hidden="true"
          ></div>
          Loading chart data...
        </div>
      </div>
    )
  }

  if (chartData.length === 0) {
    return (
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-8 text-center text-gray-500"
        role="status"
      >
        No temperature data available yet.
      </div>
    )
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-4">
      <div className="sr-only" role="img" aria-label="Temperature trend line chart showing readings for all sensors">
        Temperature trend chart with {sensors.length} sensor lines
      </div>
      <ResponsiveContainer width="100%" height={320}>
        <LineChart data={chartData} aria-hidden="true">
          <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
          <XAxis
            dataKey="time"
            tick={{ fontSize: 11, fill: '#6b7280' }}
            tickLine={false}
            axisLine={{ stroke: '#e5e7eb' }}
          />
          <YAxis
            tick={{ fontSize: 11, fill: '#6b7280' }}
            tickLine={false}
            axisLine={{ stroke: '#e5e7eb' }}
            unit="°C"
            domain={['dataMin - 2', 'dataMax + 2']}
          />
          <Tooltip
            contentStyle={{
              backgroundColor: '#fff',
              border: '1px solid #e5e7eb',
              borderRadius: '8px',
              fontSize: '13px',
              boxShadow: '0 4px 6px -1px rgba(0,0,0,0.1)',
            }}
            labelStyle={{ color: '#374151', fontWeight: 600 }}
          />
          <Legend
            wrapperStyle={{ fontSize: '12px', paddingTop: '12px' }}
          />

          {/* Threshold lines */}
          {thresholdMax !== undefined && (
            <ReferenceLine
              y={thresholdMax}
              stroke="#dc2626"
              strokeDasharray="5 5"
              strokeWidth={1}
              label={{ value: `Max ${thresholdMax}°C`, position: 'right', fill: '#dc2626', fontSize: 11 }}
            />
          )}
          {thresholdMin !== undefined && (
            <ReferenceLine
              y={thresholdMin}
              stroke="#2563eb"
              strokeDasharray="5 5"
              strokeWidth={1}
              label={{ value: `Min ${thresholdMin}°C`, position: 'right', fill: '#2563eb', fontSize: 11 }}
            />
          )}

          {sensors.map((sensor, idx) => (
            <Line
              key={sensor.id}
              type="monotone"
              dataKey={sensor.id}
              stroke={COLORS[idx % COLORS.length]}
              strokeWidth={2.5}
              dot={{ r: 3, fill: COLORS[idx % COLORS.length], strokeWidth: 0 }}
              activeDot={{ r: 5, strokeWidth: 2, stroke: '#fff' }}
              name={sensor.name}
              connectNulls
            />
          ))}
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}

export default TempChart
