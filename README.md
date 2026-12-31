<img src="brand/icon.svg" width="88" alt="ColdChain logo" align="right">

# ColdChain

[![CI](https://github.com/Ammar-Ishfaq/coldchain/actions/workflows/ci.yml/badge.svg)](https://github.com/Ammar-Ishfaq/coldchain/actions/workflows/ci.yml)

An open-source IoT temperature monitoring system for cold rooms, refrigerated transport, and vaccine storage. Built with ESP32, Go, and React.

---

## Overview

ColdChain is a full-stack IoT project that demonstrates end-to-end embedded systems development: from ESP32 firmware reading DS18B20 temperature sensors, through MQTT message ingestion, to a real-time React dashboard with threshold alerts.

## What it demonstrates

| Layer | Stack | Where |
|---|---|---|
| Embedded | ESP32, C++, DS18B20, MQTT QoS 1, offline buffering | [`firmware/`](firmware/) |
| Messaging | MQTT topics, last will, built-in broker | [`backend/internal/mqtt`](backend/internal/mqtt), [`broker`](backend/internal/broker) |
| Backend | Go, REST, Server-Sent Events, SQLite, alert state machine | [`backend/`](backend/) |
| AI | Model Context Protocol server, official Go SDK | [`backend/internal/mcpserver`](backend/internal/mcpserver) |
| Web | React, TypeScript, Vite, Tailwind, Motion, Recharts | [`web/dashboard`](web/dashboard) |
| Mobile | Flutter for Android and iOS, custom painters, adaptive layouts | [`flutter/coldchain_app`](flutter/coldchain_app) |
| Delivery | Single-binary deploy, tests, GitHub Actions | [`Makefile`](Makefile), [`ci.yml`](.github/workflows/ci.yml) |

## Screenshots

![Web dashboard](docs/screenshots/web-dashboard.png)

![Sensor detail with report](docs/screenshots/web-detail.png)

| Phone | Unfolded foldable |
|---|---|
| <img src="docs/screenshots/mobile-phone.png" width="260" alt="Mobile app on a phone"> | <img src="docs/screenshots/mobile-foldable.png" width="440" alt="Two-pane layout on a foldable"> |

![Tablet layout](docs/screenshots/mobile-tablet.png)

## Features

- **Firmware (ESP32)**: QoS 1 publishing, last will, non-blocking reconnect with backoff, offline ring buffer with replay, NTP timestamps, battery ADC, watchdog
- **Backend (Go)**: one binary with an optional built-in MQTT broker, SQLite, embedded dashboard
- **Alerting**: one incident per problem with auto-resolve and hysteresis; high/low temperature, door left open, low battery, silent sensor; acknowledge/resolve; webhook notifications
- **Live updates**: Server-Sent Events to web and mobile
- **Reporting**: mean kinetic temperature, excursions, time out of range, CSV export
- **Web (React)**: animated live dashboard, dark and light themes, reduced-motion support
- **Mobile (Flutter, Android and iOS)**: phone, tablet and foldable layouts, live liquid gauges, scrubbable charts, swipe actions, secure key storage

## Architecture

```
ESP32 ──MQTT QoS1──▶ broker ──▶ Go: ingest ─▶ alert engine ─▶ SQLite
                                                │
                            REST + SSE ◀────────┴──▶ webhook
                           /            \
                    React dashboard   Flutter app
```

## Quick start

Needs Go 1.26+, Node 20.19+.

```bash
make demo       # terminal 1: server, built-in broker, demo data
make simulate   # terminal 2: virtual sensors with scripted incidents
```

Open http://localhost:8080 and enter `demo-key`.

### Mobile

```bash
cd flutter/coldchain_app
flutter run --dart-define=SERVER=http://127.0.0.1:8080 --dart-define=API_KEY=demo-key   # iOS simulator
flutter run --dart-define=SERVER=http://10.0.2.2:8080 --dart-define=API_KEY=demo-key    # Android emulator
```

Without the defines the app asks for the server address and key.

### Real hardware

Copy `firmware/esp32_temp_sensor/secrets.example.h` to `secrets.h`, fill it in, set `SENSOR_ID` in the sketch, register that ID in the dashboard, then `cd firmware && pio run -t upload`.
The built-in broker must listen on the LAN (`--embedded-broker :1883`) with `COLDCHAIN_MQTT_USERNAME` and `COLDCHAIN_MQTT_PASSWORD` set.

## Configuration

| Setting | Meaning |
|---|---|
| `COLDCHAIN_API_KEY` | API key. A temporary one is generated and logged if unset |
| `COLDCHAIN_MQTT_BROKER` / `--mqtt-broker` | External broker (default `tcp://localhost:1883`) |
| `COLDCHAIN_MQTT_USERNAME`, `COLDCHAIN_MQTT_PASSWORD` | Broker credentials |
| `COLDCHAIN_EMBEDDED_BROKER` / `--embedded-broker` | Address for the built-in broker |
| `COLDCHAIN_MCP_WRITE` / `--mcp-write` | Let MCP clients change alerts (off) |
| `COLDCHAIN_WEBHOOK_URL` | POSTed when an alert opens or clears |
| `--offline-after`, `--door-grace` | Alert timings (90s, 30s) |

## API (`X-API-Key` header required)

| Endpoint under `/api/v1` | Method |
|---|---|
| `/sensors` | GET, POST |
| `/sensors/{id}` | PUT |
| `/sensors/{id}/readings?limit=` (latest rows) or `?hours=` (whole period, thinned for charts) | GET |
| `/sensors/{id}/alerts`, `/report?hours=`, `/export.csv?hours=` | GET |
| `/alerts/active` | GET |
| `/alerts/{id}/acknowledge`, `/alerts/{id}/resolve` | POST |
| `/stats`, `/stream` | GET |

## MCP (AI assistants)

The server speaks the [Model Context Protocol](https://modelcontextprotocol.io) at `/mcp` (streamable HTTP). Send the API key as a bearer token or as `X-API-Key`. With `make demo` running:

```bash
claude mcp add --transport http coldchain http://127.0.0.1:8080/mcp --header "Authorization: Bearer demo-key"
```

Then ask, for example, "Which fridges went out of range today?"

| Tool | Does |
|---|---|
| `list_sensors` | Sensors, limits, latest readings and totals |
| `get_report` | MKT, excursions and time out of range |
| `get_readings` | Temperature, door and battery history |
| `get_alerts` | Open alerts, or one sensor's history |
| `acknowledge_alert`, `resolve_alert` | Only with `--mcp-write` or `COLDCHAIN_MCP_WRITE=true` |

With write access on, an assistant can close a real temperature alert. Leave it off where a missed alert matters, such as vaccine storage, unless a person checks each action.

## MQTT topics

| Topic | Payload |
|---|---|
| `coldchain/sensor/{id}/reading` | `{"sensor_id","temp","door_open","battery","timestamp"?,"buffered"?}` |
| `coldchain/sensor/{id}/status` | retained `{"online":bool}`, also the last will |

## Known limits

- The firmware compiles but has not yet been run on physical hardware.
- No TLS built in, and the server listens on all interfaces by default, so the API key travels in clear text. Put a TLS reverse proxy in front on any shared or public network, and use a TLS broker.
- `demo-key` is public and is what `make` uses when `COLDCHAIN_API_KEY` is unset. Set your own key for any real deployment.
- One shared API key; no user accounts.
- Resolving an alert by hand while its cause persists opens a new one.
- No phone push notifications while the app is closed (use the webhook).
- Buffered readings are recorded and appear in reports, but do not raise alerts.
- The firmware buffer is in RAM (64 readings) and is lost on power failure.
- Probes are not calibrated; this is not a validated pharmaceutical system.

## Hardware (per sensor unit)

| Component                     | Approx. cost (USD) |
|-------------------------------|--------------------|
| ESP32 DevKit                  | 3.00               |
| DS18B20 waterproof sensor     | 1.00               |
| 4.7k ohm resistor             | 0.05               |
| Door reed switch              | 0.20               |
| 3.7V Li-ion + charger         | 1.50               |
| Waterproof enclosure          | 1.00               |
| Jumper wires                  | 0.75               |
| **Total**                     | **~7.50**          |

Bulk prices; buying single parts from a local retailer costs more.

## License

GPL-3.0

## Author

Built by Ammar Ishfaq as a portfolio project demonstrating embedded IoT + full-stack development.
