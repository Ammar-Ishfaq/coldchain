import 'dart:async';

import 'package:flutter/foundation.dart';

import 'api.dart';
import 'models.dart';

/// Single source of truth for the signed-in session.
class Store extends ChangeNotifier {
  Store(this.api);
  final Api api;

  static const historyLength = 60;

  List<Sensor>? sensors;
  List<Alert> alerts = [];
  final Map<String, List<Reading>> history = {};
  bool live = false;
  String? error;

  StreamSubscription<Map<String, dynamic>>? _events;
  Timer? _poll, _retry;
  Duration _backoff = const Duration(seconds: 1);
  final _newAlerts = StreamController<Alert>.broadcast();
  Stream<Alert> get newAlerts => _newAlerts.stream;
  bool _disposed = false;

  Sensor? sensor(String id) => sensors?.where((s) => s.id == id).firstOrNull;

  void start() {
    stop();
    refresh();
    _connect();
    // Online/offline changes arrive without an event.
    _poll = Timer.periodic(const Duration(seconds: 15), (_) => refresh());
  }

  /// Called when the app is backgrounded, to save battery and data.
  void stop() {
    _events?.cancel();
    _poll?.cancel();
    _retry?.cancel();
    live = false;
  }

  Future<void> refresh() async {
    try {
      final results = await Future.wait([api.sensors(), api.alerts()]);
      sensors = results[0] as List<Sensor>;
      alerts = results[1] as List<Alert>;
      error = null;
      await Future.wait([
        for (final s in sensors!)
          if (!history.containsKey(s.id)) api.readings(s.id).then((r) => history[s.id] = r),
      ]);
    } on ApiException catch (e) {
      error = e.message;
    }
    _notify();
  }

  void _connect() {
    _events = api.events().listen(apply, onError: (Object _) => _reconnect(), onDone: _reconnect, cancelOnError: true);
  }

  void _reconnect() {
    live = false;
    _notify();
    _retry = Timer(_backoff, _connect);
    _backoff = Duration(seconds: (_backoff.inSeconds * 2).clamp(1, 15));
  }

  @visibleForTesting
  void apply(Map<String, dynamic> event) {
    final data = event['data'];
    switch (event['type']) {
      case 'open':
        live = true;
        _backoff = const Duration(seconds: 1);
        history.clear(); // refetch anything missed while disconnected
        refresh();
      case 'reading':
        final r = Reading.fromJson(data as Map<String, dynamic>);
        sensors = sensors?.map((s) => s.id == r.sensorId && !(s.last?.time.isAfter(r.time) ?? false) ? s.withReading(r) : s).toList();
        final list = [...?history[r.sensorId], r];
        history[r.sensorId] = list.length > historyLength ? list.sublist(list.length - historyLength) : list;
      case 'alert':
        final map = data as Map<String, dynamic>;
        if (map.containsKey('type') && map['resolved'] != true) _newAlerts.add(Alert.fromJson(map));
        refresh();
      case 'sensor':
        refresh();
    }
    _notify();
  }

  Future<void> alertAction(Alert a, String action) async {
    await api.alertAction(a.id, action);
    await refresh();
  }

  void _notify() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    stop();
    _newAlerts.close();
    api.close();
    super.dispose();
  }
}
