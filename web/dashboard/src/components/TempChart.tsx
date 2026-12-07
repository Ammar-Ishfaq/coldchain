import React from 'react'
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts'
import { Sensor } from '../App'

interface TempChartProps {
  sensors: Sensor[]
}

const TempChart: React.FC<TempChartProps> = ({ sensors }) => {
  // Build chart data from sensor readings
  const chartData: any[] = []

  // Get timestamps from first sensor with readings
  const firstSensor = sensors.find((s) => s.last_reading)
  if (!firstSensor || !firstSensor.last_reading) {
    return (
      <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-8 text-center text-gray-500">
        No temperature data available yet.
      </div>
    )
  }

  // For demo, create 24 hourly data points per sensor
  const now = new Date()
  for (let i = 23; i >= 0; i--) {
    const hour = new Date(now.getTime() - i * 60 * 60 * 1000)
    const hourLabel = `${hour.getHours()}:00`

    const point: any = { time: hourLabel }

    sensors.forEach((sensor) => {
      // Simulate realistic temperature curve
      const baseTemp = (sensor.min_temp + sensor.max_temp) / 2
      const variance = Math.sin(i * 0.5) * 2 + (Math.random() - 0.5)
      point[sensor.id] = parseFloat((baseTemp + variance).toFixed(1))
    })

    chartData.push(point)
  }

  const colors = ['#2563eb', '#dc2626', '#059669', '#d97706', '#7c3aed']

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-4">
      <ResponsiveContainer width="100%" height={300}>
        <LineChart data={chartData}>
          <CartesianGrid strokeDasharray="3 3" stroke="#e5e7eb" />
          <XAxis dataKey="time" tick={{ fontSize: 12 }} />
          <YAxis tick={{ fontSize: 12 }} unit="°C" />
          <Tooltip
            contentStyle={{
              backgroundColor: '#fff',
              border: '1px solid #e5e7eb',
              borderRadius: '8px',
              fontSize: '13px',
            }}
          />
          <Legend fontSize={12} />
          {sensors.map((sensor, idx) => (
            <Line
              key={sensor.id}
              type="monotone"
              dataKey={sensor.id}
              stroke={colors[idx % colors.length]}
              strokeWidth={2}
              dot={false}
              name={sensor.name}
            />
          ))}
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}

export default TempChart
