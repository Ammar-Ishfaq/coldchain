import 'package:flutter/material.dart';

class Reading {
  const Reading({required this.sensorId, required this.temp, required this.doorOpen, required this.battery, required this.time});
  final String sensorId;
  final double temp;
  final bool doorOpen;
  final int battery;
  final DateTime time;

  factory Reading.fromJson(Map<String, dynamic> j) => Reading(
    sensorId: j['sensor_id'] as String,
    temp: (j['temp'] as num).toDouble(),
    doorOpen: j['door_open'] as bool? ?? false,
    battery: j['battery'] as int? ?? 0,
    time: DateTime.parse(j['timestamp'] as String).toLocal(),
  );
}

enum Status {
  ok('In range', Color(0xFF14B8A6)),
  hot('Too warm', Color(0xFFF43F5E)),
  cold('Too cold', Color(0xFF3B82F6)),
  door('Door open', Color(0xFFF59E0B)),
  battery('Low battery', Color(0xFFF59E0B)),
  offline('Offline', Color(0xFF94A3B8));

  const Status(this.label, this.color);
  final String label;
  final Color color;
  bool get alarming => this == hot || this == cold || this == door;
}

class Sensor {
  const Sensor({
    required this.id,
    required this.name,
    required this.location,
    required this.type,
    required this.minTemp,
    required this.maxTemp,
    required this.online,
    this.last,
  });
  final String id, name, location, type;
  final double minTemp, maxTemp;
  final bool online;
  final Reading? last;

  factory Sensor.fromJson(Map<String, dynamic> j) => Sensor(
    id: j['id'] as String,
    name: j['name'] as String,
    location: j['location'] as String? ?? '',
    type: j['type'] as String? ?? 'cold_room',
    minTemp: (j['min_temp'] as num).toDouble(),
    maxTemp: (j['max_temp'] as num).toDouble(),
    online: j['online'] as bool? ?? false,
    last: j['last_reading'] == null ? null : Reading.fromJson(j['last_reading'] as Map<String, dynamic>),
  );

  Sensor withReading(Reading r) => Sensor(id: id, name: name, location: location, type: type, minTemp: minTemp, maxTemp: maxTemp, online: true, last: r);

  Status get status {
    final r = last;
    if (r == null || !online) return Status.offline;
    if (r.temp > maxTemp) return Status.hot;
    if (r.temp < minTemp) return Status.cold;
    if (r.doorOpen) return Status.door;
    if (r.battery < 20) return Status.battery;
    return Status.ok;
  }

  IconData get icon => switch (type) {
    'truck' => Icons.local_shipping_outlined,
    'vaccine_fridge' => Icons.vaccines_outlined,
    'freezer' => Icons.ac_unit,
    _ => Icons.warehouse_outlined,
  };
}

class Alert {
  const Alert({required this.id, required this.sensorId, required this.type, required this.message, required this.createdAt, required this.acknowledged});
  final int id;
  final String sensorId, type, message;
  final DateTime createdAt;
  final bool acknowledged;

  factory Alert.fromJson(Map<String, dynamic> j) => Alert(
    id: j['id'] as int,
    sensorId: j['sensor_id'] as String,
    type: j['type'] as String,
    message: j['message'] as String? ?? '',
    createdAt: DateTime.parse(j['created_at'] as String).toLocal(),
    acknowledged: j['acknowledged_at'] != null,
  );

  IconData get icon => switch (type) {
    'HIGH_TEMP' => Icons.local_fire_department_outlined,
    'LOW_TEMP' => Icons.ac_unit,
    'DOOR_OPEN' => Icons.meeting_room_outlined,
    'BATTERY_LOW' => Icons.battery_alert_outlined,
    _ => Icons.sensors_off_outlined,
  };
}

class Report {
  const Report(this.json);
  final Map<String, dynamic> json;
  double value(String key) => (json[key] as num).toDouble();
  int get samples => json['samples'] as int;
}

/// Server time minus this device's time. Phone clocks are often off.
Duration serverSkew = Duration.zero;
DateTime serverNow() => DateTime.now().add(serverSkew);

String ago(DateTime t) {
  final d = serverNow().difference(t);
  if (d.inSeconds < 60) return '${d.inSeconds < 0 ? 0 : d.inSeconds}s ago';
  if (d.inMinutes < 60) return '${d.inMinutes}m ago';
  if (d.inHours < 24) return '${d.inHours}h ago';
  return '${d.inDays}d ago';
}
