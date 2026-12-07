# ColdChain
## Temperature Monitoring System for Cold Rooms & Refrigerated Transport
### Embedded + Go + Flutter + Web

---

## PROJECT STRUCTURE

```
coldchain/
├── firmware/
│   └── esp32_temp_sensor/
│       └── esp32_temp_sensor.ino          # Arduino/C++ for ESP32 + DS18B20
├── backend/
│   └── cmd/coldchain/
│       └── main.go                         # Entry point
│   └── internal/
│       ├── api/
│       │   └── handlers.go                 # REST API endpoints
│       ├── db/
│       │   └── database.go                 # SQLite schema & queries
│       ├── mqtt/
│       │   └── subscriber.go               # MQTT message handler
│       └── web/
│           └── static.go                   # go:embed web dashboard
├── flutter/coldchain_app/
│   └── lib/
│       ├── main.dart                       # Entry point
│       ├── models/
│       │   └── reading.dart                # Sensor data model
│       ├── screens/
│       │   ├── dashboard_screen.dart       # Main dashboard
│       │   ├── sensor_detail_screen.dart   # Single sensor view
│       │   └── alerts_screen.dart          # Temperature alerts
│       ├── services/
│       │   └── api_service.dart            # HTTP client
│       └── widgets/
│           ├── temp_gauge.dart             # Circular temperature display
│           └── sensor_card.dart            # Sensor list item
├── web/dashboard/
│   └── src/
│       ├── components/
│       │   ├── SensorTable.tsx             # Sensor data table
│       │   ├── TempChart.tsx               # Recharts temperature graph
│       │   └── AlertBadge.tsx              # Alert status badge
│       ├── pages/
│       │   └── Dashboard.tsx               # Main dashboard page
│       └── App.tsx                         # Root component
└── simulator/
    └── sensor_simulator.go                 # Simulates ESP32 sending MQTT data
```

---

## HARDWARE REQUIREMENTS (PER UNIT)

| Component | Purpose | Approx Cost (PKR) |
|-----------|---------|---------------------|
| ESP32 DevKit | WiFi + Bluetooth MCU | 800 |
| DS18B20 Waterproof | Temperature sensor (-55C to +125C) | 250 |
| 4.7k ohm resistor | Pull-up for 1-Wire bus | 5 |
| Door reed switch | Detect if door is open | 50 |
| 3.7V Li-ion battery + charger | Backup power during outage | 400 |
| Enclosure (waterproof) | Protect electronics | 300 |
| Jumper wires + breadboard | Connections | 200 |
| **TOTAL** | | **~2,000 PKR per unit** |

**Note:** The firmware is written for ESP32 (Arduino IDE compatible). No Raspberry Pi needed.

---

## QUICK START (NO HARDWARE)

Run the simulator to generate fake sensor data:

```bash
cd backend/cmd/coldchain
go run ../../../simulator/sensor_simulator.go
```

Then run the backend:

```bash
cd backend/cmd/coldchain
go run main.go
```

The API will be at `http://localhost:8080`
The dashboard at `http://localhost:8080/dashboard`

---

## DEPLOYMENT

### Self-Hosted (Free)
```bash
# Build single binary
cd backend/cmd/coldchain
go build -o coldchain .

# Run
./coldchain --addr :8080 --db coldchain.db
```

### Production (VPS)
```bash
# Build for Linux server
GOOS=linux GOARCH=amd64 go build -o coldchain-linux .

# Upload to VPS and run with systemd
```

---

## API ENDPOINTS

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/v1/sensors` | GET | List all sensors with latest reading |
| `/api/v1/sensors/:id/readings` | GET | Historical readings for sensor |
| `/api/v1/sensors/:id/alerts` | GET | Alert history for sensor |
| `/api/v1/alerts/active` | GET | Currently active alerts |
| `/api/v1/sensors` | POST | Register new sensor |

---

## MQTT TOPICS

| Topic | Direction | Payload |
|-------|-----------|---------|
| `coldchain/sensor/+/reading` | ESP32 → Backend | `{"sensor_id":"S001","temp":4.2,"door_open":false,"battery":87,"timestamp":"2026-12-07T10:00:00Z"}` |
| `coldchain/sensor/+/alert` | Backend → ESP32 | `{"type":"HIGH_TEMP","threshold":8.0,"current":12.5}` |

---

## TECH STACK

| Layer | Technology |
|-------|------------|
| Firmware | Arduino/C++ (ESP32) |
| Backend | Go 1.22+ (Chi router) |
| Database | SQLite (modernc.org/sqlite) |
| MQTT | Eclipse Mosquitto (or embedded Go broker) |
| Mobile | Flutter 3.x (Dart) |
| Web | React 18 + TypeScript + Vite + Tailwind + Recharts |
| Deploy | Single Go binary via go:embed |

---

## LICENSE

AGPL-3.0

---


