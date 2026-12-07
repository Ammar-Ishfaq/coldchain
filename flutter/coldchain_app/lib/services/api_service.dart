import 'dart:convert';
import 'package:http/http.dart' as http;
import '../models/reading.dart';

class ApiService {
  static const String baseUrl = 'http://192.168.1.100:8080';  // Change to your backend IP

  static Future<List<Sensor>> fetchSensors() async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/api/v1/sensors'));
      if (response.statusCode == 200) {
        final data = json.decode(response.body);
        final List sensors = data['sensors'] ?? [];
        return sensors.map((s) => Sensor.fromJson(s)).toList();
      }
    } catch (e) {
      print('Error fetching sensors: $e');
    }
    return [];
  }

  static Future<List<Reading>> fetchReadings(String sensorId, {int limit = 100}) async {
    try {
      final response = await http.get(
        Uri.parse('$baseUrl/api/v1/sensors/$sensorId/readings?limit=$limit'),
      );
      if (response.statusCode == 200) {
        final data = json.decode(response.body);
        final List readings = data['readings'] ?? [];
        return readings.map((r) => Reading.fromJson(r)).toList();
      }
    } catch (e) {
      print('Error fetching readings: $e');
    }
    return [];
  }

  static Future<List<Alert>> fetchActiveAlerts() async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/api/v1/alerts/active'));
      if (response.statusCode == 200) {
        final data = json.decode(response.body);
        final List alerts = data['alerts'] ?? [];
        return alerts.map((a) => Alert.fromJson(a)).toList();
      }
    } catch (e) {
      print('Error fetching alerts: $e');
    }
    return [];
  }
}
