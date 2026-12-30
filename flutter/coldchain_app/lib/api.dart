import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http_parser/http_parser.dart';

import 'models.dart';

class ApiException implements Exception {
  ApiException(this.message, [this.status]);
  final String message;
  final int? status;
  @override
  String toString() => message;
}

class Api {
  Api(String baseUrl, this.apiKey, {http.Client? client}) : base = Uri.parse(baseUrl.trim().replaceAll(RegExp(r'/+$'), '')), _client = client ?? http.Client();

  final Uri base;
  final String apiKey;
  final http.Client _client;

  Uri _uri(String path) => Uri.parse('$base/api/v1$path');
  Map<String, String> get _headers => {'X-API-Key': apiKey};

  Future<Map<String, dynamic>> _send(Future<http.Response> Function() call) async {
    final http.Response res;
    try {
      res = await call().timeout(const Duration(seconds: 10));
    } on Exception {
      throw ApiException('Cannot reach ${base.host}');
    }
    final date = res.headers['date'];
    if (date != null) {
      try {
        final skew = parseHttpDate(date).difference(DateTime.now());
        // The header has one-second resolution; ignore differences that small.
        serverSkew = skew.abs() > const Duration(seconds: 2) ? skew : Duration.zero;
      } on FormatException {
        // Keep the previous estimate.
      }
    }
    if (res.statusCode == 401) throw ApiException('The API key was rejected', 401);
    if (res.statusCode >= 300) throw ApiException('Server error ${res.statusCode}', res.statusCode);
    try {
      return jsonDecode(utf8.decode(res.bodyBytes)) as Map<String, dynamic>;
    } on FormatException {
      throw ApiException('This address is not a ColdChain server');
    }
  }

  Future<Map<String, dynamic>> _get(String path) => _send(() => _client.get(_uri(path), headers: _headers));

  List<T> _list<T>(Map<String, dynamic> j, String key, T Function(Map<String, dynamic>) parse) => [
    for (final e in (j[key] as List? ?? const [])) parse(e as Map<String, dynamic>),
  ];

  Future<List<Sensor>> sensors() async => _list(await _get('/sensors'), 'sensors', Sensor.fromJson);
  Future<List<Alert>> alerts() async => _list(await _get('/alerts/active'), 'alerts', Alert.fromJson);

  /// Oldest first.
  Future<List<Reading>> readings(String id, {int limit = 60}) async =>
      _list(await _get('/sensors/$id/readings?limit=$limit'), 'readings', Reading.fromJson).reversed.toList();

  /// The whole period, thinned by the server for charting. Oldest first.
  Future<List<Reading>> history(String id, int hours) async =>
      _list(await _get('/sensors/$id/readings?hours=$hours'), 'readings', Reading.fromJson).reversed.toList();

  Future<Report> report(String id, int hours) async => Report((await _get('/sensors/$id/report?hours=$hours'))['report'] as Map<String, dynamic>);

  Future<void> alertAction(int id, String action) => _send(() => _client.post(_uri('/alerts/$id/$action'), headers: _headers));

  /// Live events (Server-Sent Events). The stream ends or errors when the link
  /// drops; the server pings every 15 s, so 40 s of silence is a dead link.
  Stream<Map<String, dynamic>> events() async* {
    final client = http.Client();
    try {
      final req = http.Request('GET', _uri('/stream'))..headers.addAll(_headers);
      final res = await client.send(req).timeout(const Duration(seconds: 10));
      if (res.statusCode != 200) throw ApiException('Stream refused', res.statusCode);
      yield {'type': 'open'};
      final lines = res.stream.timeout(const Duration(seconds: 40)).transform(utf8.decoder).transform(const LineSplitter());
      await for (final line in lines) {
        if (line.startsWith('data: ')) yield jsonDecode(line.substring(6)) as Map<String, dynamic>;
      }
    } finally {
      client.close();
    }
  }

  void close() => _client.close();
}
