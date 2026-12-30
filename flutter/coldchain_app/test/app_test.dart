import 'dart:convert';

import 'package:coldchain/api.dart';
import 'package:coldchain/models.dart';
import 'package:coldchain/store.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

Map<String, dynamic> reading(double temp, String time) => {'sensor_id': 'S1', 'temp': temp, 'battery': 90, 'door_open': false, 'timestamp': time};

void main() {
  final server = MockClient((req) async {
    if (req.headers['X-API-Key'] != 'k') return http.Response('{}', 401);
    final body = switch (req.url.path) {
      '/api/v1/sensors' => {
        'sensors': [
          {'id': 'S1', 'name': 'Fridge', 'min_temp': 0, 'max_temp': 4, 'online': true, 'last_reading': reading(2, '2026-01-01T10:00:00Z')},
        ],
      },
      '/api/v1/alerts/active' => {'alerts': <Object>[]},
      _ => {'readings': <Object>[]},
    };
    return http.Response(jsonEncode(body), 200);
  });

  test('sends the API key and reports rejection', () async {
    expect((await Api('http://x/', 'k', client: server).sensors()).single.status, Status.ok);
    await expectLater(Api('http://x', 'bad', client: server).sensors(), throwsA(isA<ApiException>().having((e) => e.status, 'status', 401)));
  });

  test('live readings update the sensor and ignore older ones', () async {
    final store = Store(Api('http://x', 'k', client: server));
    await store.refresh();
    store.apply({'type': 'reading', 'data': reading(6, '2026-01-01T10:01:00Z')});
    expect(store.sensor('S1')!.status, Status.hot);
    store.apply({'type': 'reading', 'data': reading(1, '2026-01-01T09:00:00Z')});
    expect(store.sensor('S1')!.last!.temp, 6);
    store.dispose();
  });
}
