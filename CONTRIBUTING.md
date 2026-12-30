# Contributing to ColdChain

Thank you for your interest in this project. ColdChain is a portfolio project demonstrating embedded IoT + full-stack development.

## Development Setup

```bash
make demo        # builds the dashboard and server, runs with demo data
make simulate    # in a second terminal
make test        # Go, web and Flutter checks

cd web/dashboard && npm run dev   # dashboard with hot reload
cd firmware && pio run            # compile the ESP32 sketch
```

The dev server on :5173 needs `/api` proxied to the backend (see `vite.config.ts`).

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

- Ensure `make test` succeeds
- Update README.md if adding features

## License

GPL-3.0
