import 'package:flutter/material.dart';
import '../models/reading.dart';
import '../services/api_service.dart';

class DashboardScreen extends StatefulWidget {
  const DashboardScreen({super.key});

  @override
  State<DashboardScreen> createState() => _DashboardScreenState();
}

class _DashboardScreenState extends State<DashboardScreen> {
  List<Sensor> _sensors = [];
  List<Alert> _alerts = [];
  bool _loading = true;

  @override
  void initState() {
    super.initState();
    _loadData();
  }

  Future<void> _loadData() async {
    final sensors = await ApiService.fetchSensors();
    final alerts = await ApiService.fetchActiveAlerts();
    setState(() {
      _sensors = sensors;
      _alerts = alerts;
      _loading = false;
    });
  }

  Color _statusColor(String status) {
    switch (status) {
      case 'normal':
        return Colors.green;
      case 'hot':
        return Colors.red;
      case 'cold':
        return Colors.blue;
      case 'door_open':
        return Colors.orange;
      case 'low_battery':
        return Colors.yellow.shade800;
      default:
        return Colors.grey;
    }
  }

  IconData _statusIcon(String status) {
    switch (status) {
      case 'normal':
        return Icons.check_circle;
      case 'hot':
        return Icons.thermostat;
      case 'cold':
        return Icons.ac_unit;
      case 'door_open':
        return Icons.sensor_door_outlined;
      case 'low_battery':
        return Icons.battery_alert;
      default:
        return Icons.help;
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('ColdChain Monitor'),
        backgroundColor: Theme.of(context).colorScheme.primary,
        foregroundColor: Colors.white,
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            onPressed: _loadData,
          ),
        ],
      ),
      body: _loading
          ? const Center(child: CircularProgressIndicator())
          : RefreshIndicator(
              onRefresh: _loadData,
              child: SingleChildScrollView(
                physics: const AlwaysScrollableScrollPhysics(),
                child: Padding(
                  padding: const EdgeInsets.all(16.0),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // Alerts Section
                      if (_alerts.isNotEmpty) ...[
                        const Text(
                          'Active Alerts',
                          style: TextStyle(
                            fontSize: 20,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        const SizedBox(height: 8),
                        ..._alerts.map((alert) => Card(
                              color: Colors.red.shade50,
                              child: ListTile(
                                leading: const Icon(Icons.warning, color: Colors.red),
                                title: Text(alert.type),
                                subtitle: Text(alert.message),
                                trailing: Text(
                                  alert.sensorId,
                                  style: const TextStyle(fontSize: 12),
                                ),
                              ),
                            )),
                        const SizedBox(height: 24),
                      ],

                      // Sensors Section
                      Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          const Text(
                            'Sensors',
                            style: TextStyle(
                              fontSize: 20,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                          Chip(
                            label: Text('${_sensors.length} total'),
                            backgroundColor: Colors.grey.shade200,
                          ),
                        ],
                      ),
                      const SizedBox(height: 8),
                      ..._sensors.map((sensor) => _buildSensorCard(sensor)),
                    ],
                  ),
                ),
              ),
            ),
    );
  }

  Widget _buildSensorCard(Sensor sensor) {
    final status = sensor.status;
    final temp = sensor.lastReading?.temp;

    return Card(
      elevation: 2,
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(16.0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(_statusIcon(status), color: _statusColor(status), size: 28),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        sensor.name,
                        style: const TextStyle(
                          fontSize: 16,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      Text(
                        sensor.location,
                        style: TextStyle(
                          fontSize: 13,
                          color: Colors.grey.shade600,
                        ),
                      ),
                    ],
                  ),
                ),
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                  decoration: BoxDecoration(
                    color: _statusColor(status).withOpacity(0.15),
                    borderRadius: BorderRadius.circular(12),
                  ),
                  child: Text(
                    status.toUpperCase(),
                    style: TextStyle(
                      color: _statusColor(status),
                      fontSize: 11,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                ),
              ],
            ),
            if (temp != null) ...[
              const SizedBox(height: 12),
              Row(
                children: [
                  _buildMetric('Temperature', '${temp.toStringAsFixed(1)}°C', _statusColor(status)),
                  _buildMetric('Battery', '${sensor.lastReading?.battery ?? 0}%', Colors.grey.shade700),
                  _buildMetric('Door', sensor.lastReading?.doorOpen == true ? 'Open' : 'Closed', Colors.grey.shade700),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildMetric(String label, String value, Color color) {
    return Expanded(
      child: Column(
        children: [
          Text(
            value,
            style: TextStyle(
              fontSize: 18,
              fontWeight: FontWeight.bold,
              color: color,
            ),
          ),
          Text(
            label,
            style: TextStyle(
              fontSize: 12,
              color: Colors.grey.shade600,
            ),
          ),
        ],
      ),
    );
  }
}
