# ColdChain mobile

Flutter app for Android and iOS: live sensor gauges, history charts, reports and alert triage, with a two-pane layout on tablets and foldables.

```bash
flutter run --dart-define=SERVER=http://127.0.0.1:8080 --dart-define=API_KEY=demo-key
flutter test
```

See the [project README](../../README.md) for the server, the demo data and device-specific addresses.

| Path | Contents |
|---|---|
| `lib/api.dart` | REST client and Server-Sent Events stream |
| `lib/store.dart` | Session state: refresh, live updates, reconnect with backoff |
| `lib/screens/` | Connect, home (sensors and alerts) and sensor detail |
| `lib/widgets.dart` | Liquid gauge, touch chart and animations, drawn with `CustomPainter` |
