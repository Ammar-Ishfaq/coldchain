import 'dart:async';

import 'package:flutter/material.dart';

import '../api.dart';
import '../models.dart';
import '../store.dart';
import '../widgets.dart';

class DetailScreen extends StatefulWidget {
  const DetailScreen({super.key, required this.store, required this.id, this.embedded = false});

  /// True when shown as the second pane beside the sensor list.
  final bool embedded;
  final Store store;
  final String id;

  @override
  State<DetailScreen> createState() => _DetailScreenState();
}

class _DetailScreenState extends State<DetailScreen> {
  int _hours = 24;
  (List<Reading>, Report)? _data;
  String? _error;
  DateTime? _latest, _loadedAt;
  int _request = 0;

  @override
  void initState() {
    super.initState();
    widget.store.addListener(_onLive);
    _load();
  }

  @override
  void dispose() {
    widget.store.removeListener(_onLive);
    super.dispose();
  }

  /// Keeps the chart and report moving with new readings, at most every 5 s.
  void _onLive() {
    final time = widget.store.sensor(widget.id)?.last?.time;
    if (time == null || time == _latest) return;
    if (_loadedAt != null && DateTime.now().difference(_loadedAt!) < const Duration(seconds: 5)) return;
    _load();
  }

  Future<void> _load() async {
    final api = widget.store.api, request = ++_request;
    _loadedAt = DateTime.now();
    _latest = widget.store.sensor(widget.id)?.last?.time;
    try {
      final data = await (api.history(widget.id, _hours), api.report(widget.id, _hours)).wait;
      // A slower, older request must not overwrite a newer range.
      if (!mounted || request != _request) return;
      setState(() {
        _data = data;
        _error = null;
      });
    } on ParallelWaitError<dynamic, (AsyncError?, AsyncError?)> catch (e) {
      final cause = (e.errors.$1 ?? e.errors.$2)?.error;
      if (!mounted || request != _request) return;
      setState(() => _error = cause is ApiException ? cause.message : 'Could not load history');
    }
  }

  Widget _history(BuildContext context, Sensor s) {
    final theme = Theme.of(context);
    final data = _data;
    if (data == null) {
      final error = _error;
      if (error == null) return const SizedBox(height: 220, child: Center(child: CircularProgressIndicator()));
      return Column(
        children: [
          Text(error),
          TextButton(
            onPressed: () {
              setState(() => _error = null);
              _load();
            },
            child: const Text('Retry'),
          ),
        ],
      );
    }
    final (readings, report) = data;
    if (report.samples == 0) return const SizedBox(height: 120, child: Center(child: Text('No readings in this period')));
    const tiles = [
      ('In range', 'in_range_pct', 1, '%'),
      ('Mean kinetic', 'mkt', 2, '°C'),
      ('Average', 'avg', 2, '°C'),
      ('Min', 'min', 1, '°C'),
      ('Max', 'max', 1, '°C'),
      ('Excursions', 'excursions', 0, ''),
      ('Minutes outside', 'minutes_outside', 0, ''),
    ];
    return Column(
      children: [
        SizedBox(
          height: 220,
          width: double.infinity,
          child: TempChart(key: ValueKey(_hours), readings: readings, min: s.minTemp, max: s.maxTemp, color: s.status.color, height: 220, interactive: true),
        ),
        const SizedBox(height: 16),
        GridView(
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(maxCrossAxisExtent: 200, mainAxisExtent: 84, mainAxisSpacing: 8, crossAxisSpacing: 8),
          children: [
            for (final (i, (label, key, digits, unit)) in tiles.indexed)
              Entrance(
                index: i,
                child: Card(
                  margin: EdgeInsets.zero,
                  child: Padding(
                    padding: const EdgeInsets.all(12),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Text(label, maxLines: 1, overflow: TextOverflow.ellipsis, style: theme.textTheme.bodySmall),
                        Flexible(
                          child: FittedBox(
                            fit: BoxFit.scaleDown,
                            child: Rolling(
                              report.value(key),
                              digits: digits,
                              suffix: unit,
                              style: theme.textTheme.titleLarge?.copyWith(fontWeight: FontWeight.w700),
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ),
          ],
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.store,
    builder: (context, _) {
      final s = widget.store.sensor(widget.id);
      if (s == null) {
        return Scaffold(
          appBar: AppBar(),
          body: const Center(child: Text('Sensor not found')),
        );
      }
      final theme = Theme.of(context);
      return Scaffold(
        appBar: widget.embedded ? null : AppBar(title: Text(s.name)),
        body: RefreshIndicator(
          onRefresh: _load,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              if (widget.embedded) ...[
                Text(
                  s.name,
                  textAlign: TextAlign.center,
                  style: theme.textTheme.titleLarge?.copyWith(fontWeight: FontWeight.w700),
                ),
                const SizedBox(height: 12),
              ],
              Center(
                child: HeroMode(
                  enabled: !widget.embedded,
                  child: Hero(
                    tag: 'gauge-${s.id}',
                    child: LiquidGauge(sensor: s, size: 180),
                  ),
                ),
              ),
              const SizedBox(height: 12),
              if (s.last case final r?)
                Center(
                  child: Rolling(
                    r.temp,
                    digits: 2,
                    suffix: ' °C',
                    style: theme.textTheme.displaySmall?.copyWith(fontWeight: FontWeight.w800),
                  ),
                ),
              const SizedBox(height: 8),
              Center(child: StatusChip(s.status)),
              const SizedBox(height: 20),
              SegmentedButton<int>(
                showSelectedIcon: false,
                segments: const [
                  ButtonSegment(value: 1, label: Text('1h')),
                  ButtonSegment(value: 6, label: Text('6h')),
                  ButtonSegment(value: 24, label: Text('24h')),
                  ButtonSegment(value: 168, label: Text('7d')),
                ],
                selected: {_hours},
                onSelectionChanged: (v) {
                  setState(() {
                    _hours = v.first;
                    _data = null;
                    _error = null;
                  });
                  _load();
                },
              ),
              const SizedBox(height: 16),
              _history(context, s),
            ],
          ),
        ),
      );
    },
  );
}
