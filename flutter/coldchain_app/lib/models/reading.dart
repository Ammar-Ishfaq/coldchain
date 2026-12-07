import 'dart:convert';
import 'package:http/http.dart' as http;

class Sensor {
  final String id;
  final String name;
  final String location;
  final String type;
  final double minTemp;
  final double maxTemp;
  final String createdAt;
  final Reading? lastReading;

  Sensor({
    required this.id,
    required this.name,
    required this.location,
    required this.type,
    required this.minTemp,
    required this.maxTemp,
    required this.createdAt,
    this.lastReading,
  });

  factory Sensor.fromJson(Map<String, dynamic> json) {
    return Sensor(
      id: json['id'],
      name: json['name'],
      location: json['location'] ?? '',
      type: json['type'] ?? 'cold_room',
      minTemp: (json['min_temp'] as num?)?.toDouble() ?? 2.0,
      maxTemp: (json['max_temp'] as num?)?.toDouble() ?? 8.0,
      createdAt: json['created_at'] ?? '',
      lastReading: json['last_reading'] != null
          ? Reading.fromJson(json['last_reading'])
          : null,
    );
  }

  String get status {
    if (lastReading == null) return 'unknown';
    if (lastReading!.temp > maxTemp) return 'hot';
    if (lastReading!.temp < minTemp) return 'cold';
    if (lastReading!.doorOpen) return 'door_open';
    if (lastReading!.battery < 20) return 'low_battery';
    return 'normal';
  }
}

class Reading {
  final int id;
  final String sensorId;
  final double temp;
  final bool doorOpen;
  final int battery;
  final String timestamp;

  Reading({
    required this.id,
    required this.sensorId,
    required this.temp,
    required this.doorOpen,
    required this.battery,
    required this.timestamp,
  });

  factory Reading.fromJson(Map<String, dynamic> json) {
    return Reading(
      id: json['id'] ?? 0,
      sensorId: json['sensor_id'],
      temp: (json['temp'] as num).toDouble(),
      doorOpen: json['door_open'] ?? false,
      battery: json['battery'] ?? 100,
      timestamp: json['timestamp'] ?? '',
    );
  }
}

class Alert {
  final int id;
  final String sensorId;
  final String type;
  final String message;
  final double? temp;
  final bool resolved;
  final String createdAt;

  Alert({
    required this.id,
    required this.sensorId,
    required this.type,
    required this.message,
    this.temp,
    required this.resolved,
    required this.createdAt,
  });

  factory Alert.fromJson(Map<String, dynamic> json) {
    return Alert(
      id: json['id'] ?? 0,
      sensorId: json['sensor_id'],
      type: json['type'],
      message: json['message'] ?? '',
      temp: (json['temp'] as num?)?.toDouble(),
      resolved: json['resolved'] ?? false,
      createdAt: json['created_at'] ?? '',
    );
  }
}
