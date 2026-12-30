import 'dart:convert';

import 'package:coldchain/api.dart';
import 'package:coldchain/screens/home_screen.dart';
import 'package:coldchain/store.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main() {
  final reading = {'sensor_id': 'S1', 'temp': -20.5, 'battery': 100, 'door_open': true, 'timestamp': '2026-01-01T10:00:00Z'};
  final server = MockClient((req) async {
    final path = req.url.path;
    final Object body = path.endsWith('/sensors')
        ? {
            'sensors': [
              {'id': 'S1', 'name': 'A rather long sensor name for a cold room', 'min_temp': -25, 'max_temp': -15, 'online': true, 'last_reading': reading},
            ],
          }
        : path.endsWith('/alerts/active')
        ? {'alerts': <Object>[]}
        : path.endsWith('/report')
        ? {
            'report': {'samples': 2, 'min': -21, 'max': -19, 'avg': -20, 'mkt': -20, 'in_range_pct': 100, 'excursions': 0, 'minutes_outside': 0},
          }
        : {
            'readings': [reading, reading],
          };
    return http.Response(jsonEncode(body), 200);
  });

  for (final (name, size, twoPane) in [
    ('phone', const Size(360, 780), false),
    ('unfolded foldable', const Size(673, 841), true),
    ('tablet portrait', const Size(800, 1280), true),
    ('tablet landscape', const Size(1280, 800), true),
  ]) {
    testWidgets('$name lays out without overflow', (tester) async {
      tester.view
        ..physicalSize = size
        ..devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final store = Store(Api('http://x', 'k', client: server));
      await tester.pumpWidget(
        MaterialApp(
          home: HomeScreen(store: store, onSignOut: () {}),
        ),
      );
      for (var i = 0; i < 6; i++) {
        await tester.pump(const Duration(milliseconds: 500));
      }
      expect(tester.takeException(), isNull);
      expect(find.byType(NavigationRail), twoPane ? findsOneWidget : findsNothing);
      expect(find.text('24h'), twoPane ? findsOneWidget : findsNothing);
      await tester.pumpWidget(const SizedBox());
      store.dispose();
      await tester.pump(const Duration(seconds: 20));
    });
  }
}
