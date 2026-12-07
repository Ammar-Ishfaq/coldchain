# ColdChain

An open-source IoT temperature monitoring system for cold rooms, refrigerated transport, and vaccine storage. Built with ESP32, Go, and React.

---

## Overview

ColdChain is a full-stack IoT project that demonstrates end-to-end embedded systems development: from ESP32 firmware reading DS18B20 temperature sensors, through MQTT message ingestion, to a real-time React dashboard with threshold alerts.

## Features

- **ESP32 Firmware** - Arduino/C++ firmware for ESP32 + DS18B20 temperature sensor
- **MQTT Ingestion** - Go backend subscribes to sensor readings via MQTT with payload validation
- **Real-time Dashboard** - React + Tailwind + Recharts web dashboard with icons and accessibility
- **Alert System** - Automatic threshold violation detection (HIGH_TEMP, LOW_TEMP, DOOR_OPEN, BATTERY_LOW)
- **Simulator** - Virtual sensors for hardware-less development
- **Single Binary Deployment** - Go backend embeds the React frontend via `go:embed`
- **Flutter App** - Cross-platform mobile companion (scaffolded)
- **Security** - API key auth, input validation, rate limiting, security headers

## Architecture

```
                    HTTP + go:embed
ESP32 Sensor ----MQTT---->  Go Backend  <-------------  React Dashboard
   (DS18B20)              (SQLite + MQTT)
                           
Simulator ----MQTT---->  (same backend)
```

| Layer        | Technology                                              |
|--------------|--------------------------------------------------------|
| Firmware     | Arduino/C++ (ESP32)                                    |
| Backend      | Go 1.22+ (Chi router, SQLite via modernc.org/sqlite)  |
| Database     | SQLite with WAL mode, connection pooling               |
| MQTT         | Eclipse Paho (Go client)                               |
| Web          | React 18 + TypeScript + Vite + Tailwind CSS + Recharts |
| Mobile       | Flutter 3.x (scaffolded)                               |
| Deployment   | Single Go binary with embedded frontend                |

## Quick Start

### Prerequisites

- Go 1.22+
- Node.js 18+
- (Optional) ESP32 + DS18B20 for real hardware

### 1. Clone and build backend

```bash
cd backend/cmd/coldchain
go build -o coldchain .
```

### 2. Build frontend

```bash
cd web/dashboard
npm install
npm run build
```

### 3. Run with simulator (no hardware needed)

```bash
# Terminal 1: start backend with demo data
cd backend/cmd/coldchain
COLDCHAIN_API_KEY=your-secret-key ./coldchain --addr :8080 --db coldchain.db --seed-demo

# Terminal 2: start simulator
go run ../../../simulator/sensor_simulator.go
```

### 4. Open dashboard

Navigate to http://localhost:8080/

API key is required via `X-API-Key` header or `?api_key=` query param.

## API Endpoints

| Endpoint                        | Method | Description                      |
|---------------------------------|--------|----------------------------------|
| `/api/v1/sensors`               | GET    | List all sensors                 |
| `/api/v1/sensors`               | POST   | Register new sensor              |
| `/api/v1/sensors/:id/readings` | GET    | Historical readings (paginated) |
| `/api/v1/sensors/:id/alerts`   | GET    | Alert history (paginated)        |
| `/api/v1/alerts/active`         | GET    | Currently active alerts          |
| `/api/v1/alerts/:id/resolve`    | POST   | Resolve an alert                 |
| `/api/v1/stats`                 | GET    | Dashboard statistics             |
| `/health`                       | GET    | Health check                     |

## MQTT Topics

| Topic                          | Direction     | Payload                                                                 |
|--------------------------------|---------------|-------------------------------------------------------------------------|
| `coldchain/sensor/+/reading` | ESP32 → Backend | `{"sensor_id":"S001","temp":4.2,"door_open":false,"battery":87,"timestamp":"2026-12-07T10:00:00Z"}` |

## Hardware (per sensor unit)

| Component                     | Cost (PKR) |
|-------------------------------|------------|
| ESP32 DevKit                  | ~800       |
| DS18B20 Waterproof Sensor     | ~250       |
| 4.7k ohm resistor             | ~5         |
| Door reed switch              | ~50        |
| 3.7V Li-ion + charger         | ~400       |
| Waterproof enclosure          | ~300       |
| Jumper wires                  | ~200       |
| **Total**                     | **~2,000** |

## Project Structure

```
coldchain/
├── backend/
│   ├── cmd/coldchain/          # Entry point
│   └── internal/
│       ├── api/handlers.go     # REST API with auth + validation
│       ├── db/database.go      # SQLite schema, queries, pagination
│       ├── mqtt/subscriber.go  # MQTT with reconnect + cache
│       └── web/static.go       # go:embed web dashboard
├── firmware/
│   └── esp32_temp_sensor/      # Arduino firmware
├── flutter/
│   └── coldchain_app/          # Mobile app (scaffolded)
├── simulator/
│   └── sensor_simulator.go     # Virtual sensor simulator
├── web/
│   └── dashboard/              # React + Vite + Tailwind
└── README.md
```

## Security

- API key authentication via `X-API-Key` header
- Input validation (sensor ID regex, temp range, type enum)
- Rate limiting via middleware
- Security headers (CSP, X-Frame-Options, X-Content-Type-Options)
- Generic error messages to clients (no DB details leaked)
- SQLite parameterized queries (no SQL injection)

## Future Roadmap

- [ ] GSM cellular fallback (SIM800L module)
- [ ] Solar + extended battery backup
- [ ] Sensor calibration certificates
- [ ] SMS/WhatsApp alert notifications
- [ ] Multi-tenancy and user management
- [ ] PostgreSQL/TimescaleDB migration
- [ ] ESP32 OTA firmware updates
- [ ] Flutter offline caching

## License

AGPL-3.0

## Author

Built by Ammar Ishfaq as a portfolio project demonstrating embedded IoT + full-stack development.
