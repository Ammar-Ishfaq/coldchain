# Contributing to ColdChain

Thank you for your interest in this project. ColdChain is a portfolio project demonstrating embedded IoT + full-stack development.

## Development Setup

```bash
# Backend
cd backend/cmd/coldchain
go run main.go --seed-demo

# Frontend
cd web/dashboard
npm install
npm run dev        # Vite dev server on :5173
npm run build      # Production build into backend/internal/web/dist

# Simulator
cd simulator
go run sensor_simulator.go
```

## Architecture Decisions

- **Single binary deployment**: The Go backend embeds the React frontend via `go:embed` so deployment is just one file.
- **SQLite over PostgreSQL**: Chosen for zero-config deployment. For production with >100 sensors, migrate to PostgreSQL or TimescaleDB.
- **MQTT over WebSocket**: Sensors publish via MQTT (lighter protocol for ESP32). The backend subscribes and persists to SQLite.
- **No ORM**: Raw SQL with parameterized queries for simplicity and performance.

## Code Style

- Go: Standard formatting (`go fmt`)
- React/TypeScript: Standard formatting (Prettier)
- Tailwind: Utility-first classes

## Before Submitting

- Ensure `go build ./backend/cmd/coldchain` succeeds
- Ensure `cd web/dashboard && npm run build` succeeds
- Update README.md if adding features

## License

AGPL-3.0
