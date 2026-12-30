import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../api.dart';
import '../models.dart';
import '../store.dart';
import '../widgets.dart';
import 'detail_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key, required this.store, required this.onSignOut});
  final Store store;
  final VoidCallback onSignOut;

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  int _tab = 0;
  late final AppLifecycleListener _lifecycle;
  StreamSubscription<Alert>? _alerts;

  @override
  void initState() {
    super.initState();
    final store = widget.store..start();
    _lifecycle = AppLifecycleListener(onHide: store.stop, onShow: store.start);
    _alerts = store.newAlerts.listen((a) {
      if (!mounted) return;
      HapticFeedback.heavyImpact();
      ScaffoldMessenger.of(context)
        ..hideCurrentSnackBar()
        ..showSnackBar(SnackBar(behavior: SnackBarBehavior.floating, content: Text('${store.sensor(a.sensorId)?.name ?? a.sensorId}: ${a.message}')));
    });
  }

  @override
  void dispose() {
    _alerts?.cancel();
    _lifecycle.dispose();
    super.dispose();
  }

  String? _selected;

  Widget _sensorsBody(Store store, bool wide) => LayoutBuilder(
    builder: (context, box) {
      if (!wide || box.maxWidth < 560) return _Sensors(store, onOpen: _push);
      // On a folding device the split follows the hinge.
      final screen = MediaQuery.sizeOf(context);
      final left = screen.width - box.maxWidth;
      final hinge = MediaQuery.of(context).displayFeatures.where((f) => f.bounds.height >= screen.height && f.bounds.left > left + 250).firstOrNull;
      final listWidth = hinge == null ? (box.maxWidth * 0.42).clamp(300.0, 440.0) : hinge.bounds.left - left;
      final selected = _selected ?? store.sensors?.firstOrNull?.id;
      return Row(
        children: [
          SizedBox(
            width: listWidth,
            child: _Sensors(store, selected: selected, onOpen: (id) => setState(() => _selected = id)),
          ),
          SizedBox(width: hinge?.bounds.width ?? 0),
          const VerticalDivider(width: 1),
          Expanded(
            child: AnimatedSwitcher(
              duration: const Duration(milliseconds: 250),
              child: selected == null ? const SizedBox.shrink() : DetailScreen(key: ValueKey(selected), store: store, id: selected, embedded: true),
            ),
          ),
        ],
      );
    },
  );

  void _push(String id) => Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => DetailScreen(store: widget.store, id: id),
    ),
  );

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.store,
    builder: (context, _) {
      final store = widget.store;
      final wide = MediaQuery.sizeOf(context).width >= 600;
      Widget bell() => Badge(isLabelVisible: store.alerts.isNotEmpty, label: Text('${store.alerts.length}'), child: const Icon(Icons.notifications_outlined));
      final content = Column(
        children: [
          if (store.error != null)
            MaterialBanner(
              content: Text(store.error!),
              actions: [TextButton(onPressed: store.refresh, child: const Text('Retry'))],
            ),
          Expanded(
            child: AnimatedSwitcher(
              duration: const Duration(milliseconds: 300),
              child: _tab == 0
                  ? KeyedSubtree(key: const ValueKey(0), child: _sensorsBody(store, wide))
                  : Center(
                      key: const ValueKey(1),
                      child: ConstrainedBox(constraints: const BoxConstraints(maxWidth: 720), child: _Alerts(store)),
                    ),
            ),
          ),
        ],
      );
      return Scaffold(
        appBar: AppBar(
          title: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Image.asset('assets/icon.png', width: 32, height: 32, excludeFromSemantics: true),
              const SizedBox(width: 10),
              const Flexible(
                child: Text('ColdChain', style: TextStyle(fontWeight: FontWeight.w800)),
              ),
            ],
          ),
          actions: [
            _LiveDot(store.live),
            IconButton(tooltip: 'Sign out', onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
          ],
        ),
        body: !wide
            ? content
            : SafeArea(
                top: false,
                child: Row(
                  children: [
                    NavigationRail(
                      selectedIndex: _tab,
                      onDestinationSelected: (i) => setState(() => _tab = i),
                      labelType: NavigationRailLabelType.all,
                      destinations: [
                        const NavigationRailDestination(icon: Icon(Icons.thermostat), label: Text('Sensors')),
                        NavigationRailDestination(icon: bell(), label: const Text('Alerts')),
                      ],
                    ),
                    const VerticalDivider(width: 1),
                    Expanded(child: content),
                  ],
                ),
              ),
        bottomNavigationBar: wide
            ? null
            : NavigationBar(
                selectedIndex: _tab,
                onDestinationSelected: (i) => setState(() => _tab = i),
                destinations: [
                  const NavigationDestination(icon: Icon(Icons.thermostat), label: 'Sensors'),
                  NavigationDestination(icon: bell(), label: 'Alerts'),
                ],
              ),
      );
    },
  );
}

class _LiveDot extends StatelessWidget {
  const _LiveDot(this.live);
  final bool live;

  @override
  Widget build(BuildContext context) => Semantics(
    label: live ? 'Live' : 'Reconnecting',
    child: Row(
      children: [
        AnimatedContainer(
          duration: const Duration(milliseconds: 400),
          width: 9,
          height: 9,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: live ? Status.ok.color : Status.hot.color,
            boxShadow: [BoxShadow(color: (live ? Status.ok.color : Status.hot.color).withValues(alpha: 0.6), blurRadius: 8)],
          ),
        ),
        const SizedBox(width: 6),
        Text(live ? 'Live' : 'Offline', style: const TextStyle(fontSize: 13)),
      ],
    ),
  );
}

class _Sensors extends StatelessWidget {
  const _Sensors(this.store, {required this.onOpen, this.selected});
  final Store store;
  final ValueChanged<String> onOpen;
  final String? selected;

  @override
  Widget build(BuildContext context) {
    final sensors = store.sensors;
    if (sensors == null) {
      return store.error == null ? const Center(child: CircularProgressIndicator()) : const SizedBox.shrink();
    }
    return RefreshIndicator(
      onRefresh: store.refresh,
      child: GridView.builder(
        physics: const AlwaysScrollableScrollPhysics(),
        padding: const EdgeInsets.all(12),
        gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(maxCrossAxisExtent: 520, mainAxisExtent: 196, crossAxisSpacing: 12, mainAxisSpacing: 12),
        itemCount: sensors.length,
        itemBuilder: (context, i) => Entrance(
          index: i,
          child: _SensorCard(store, sensors[i], selected: sensors[i].id == selected, hero: selected == null, onTap: () => onOpen(sensors[i].id)),
        ),
      ),
    );
  }
}

class _SensorCard extends StatelessWidget {
  const _SensorCard(this.store, this.sensor, {required this.onTap, required this.selected, required this.hero});
  final Store store;
  final Sensor sensor;
  final VoidCallback onTap;
  final bool selected, hero;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final status = sensor.status;
    final muted = theme.textTheme.bodySmall?.copyWith(color: theme.colorScheme.onSurfaceVariant);
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(20),
        side: BorderSide(
          color: status.alarming ? status.color : (selected ? theme.colorScheme.primary : theme.colorScheme.outlineVariant),
          width: status.alarming || selected ? 2 : 1,
        ),
      ),
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            children: [
              Row(
                children: [
                  Icon(sensor.icon, size: 20),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      sensor.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: theme.textTheme.titleSmall?.copyWith(fontWeight: FontWeight.w700),
                    ),
                  ),
                  StatusChip(status),
                ],
              ),
              const SizedBox(height: 10),
              Row(
                children: [
                  HeroMode(
                    enabled: hero,
                    child: Hero(
                      tag: 'gauge-${sensor.id}',
                      child: LiquidGauge(sensor: sensor),
                    ),
                  ),
                  const SizedBox(width: 16),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        sensor.last == null
                            ? Text('—', style: theme.textTheme.headlineMedium)
                            : FittedBox(
                                fit: BoxFit.scaleDown,
                                child: Rolling(
                                  sensor.last!.temp,
                                  suffix: ' °C',
                                  style: theme.textTheme.headlineMedium?.copyWith(fontWeight: FontWeight.w800),
                                ),
                              ),
                        Text(
                          'Limit ${sensor.minTemp.toStringAsFixed(0)} to ${sensor.maxTemp.toStringAsFixed(0)} °C',
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: muted,
                        ),
                        const SizedBox(height: 6),
                        SizedBox(
                          height: 32,
                          width: double.infinity,
                          child: TempChart(
                            readings: store.history[sensor.id] ?? const [],
                            min: sensor.minTemp,
                            max: sensor.maxTemp,
                            color: status.color,
                            height: 32,
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
              const Spacer(),
              if (sensor.last case final r?)
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    for (final text in [r.doorOpen ? '🚪 Door open' : 'Door closed', 'Battery ${r.battery}%', ago(r.time)])
                      Flexible(
                        child: Text(text, maxLines: 1, overflow: TextOverflow.ellipsis, style: muted),
                      ),
                  ],
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Alerts extends StatelessWidget {
  const _Alerts(this.store);
  final Store store;

  Future<bool> _act(BuildContext context, Alert a, String action) async {
    final messenger = ScaffoldMessenger.of(context);
    try {
      await store.alertAction(a, action);
      return true;
    } on ApiException catch (e) {
      messenger.showSnackBar(SnackBar(content: Text(e.message)));
      return false;
    }
  }

  @override
  Widget build(BuildContext context) {
    if (store.alerts.isEmpty) {
      return Center(
        child: Entrance(
          index: 0,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(Icons.verified_outlined, size: 64, color: Status.ok.color),
              const SizedBox(height: 12),
              const Text('All clear'),
            ],
          ),
        ),
      );
    }
    return ListView.builder(
      padding: const EdgeInsets.all(12),
      itemCount: store.alerts.length + 1,
      itemBuilder: (context, i) {
        if (i == 0) return const Padding(padding: EdgeInsets.only(bottom: 8), child: Text('Swipe right to acknowledge, left to resolve.'));
        final a = store.alerts[i - 1];
        return Dismissible(
          key: ValueKey(a.id),
          background: _swipeBg(Icons.visibility_outlined, 'Acknowledge', Status.cold.color, Alignment.centerLeft),
          secondaryBackground: _swipeBg(Icons.check, 'Resolve', Status.ok.color, Alignment.centerRight),
          confirmDismiss: (direction) async {
            HapticFeedback.mediumImpact();
            if (direction == DismissDirection.startToEnd) {
              await _act(context, a, 'acknowledge');
            } else {
              await _act(context, a, 'resolve');
            }
            return false; // the refreshed list removes resolved rows
          },
          child: Card(
            child: ListTile(
              leading: Icon(a.icon, color: a.acknowledged ? Status.offline.color : Status.hot.color),
              title: Text(store.sensor(a.sensorId)?.name ?? a.sensorId),
              subtitle: Text('${a.message}\n${ago(a.createdAt)}${a.acknowledged ? ' · acknowledged' : ''}'),
              isThreeLine: true,
              // Buttons as well as swipes, for screen readers and switch access.
              trailing: PopupMenuButton<String>(
                onSelected: (action) => _act(context, a, action),
                itemBuilder: (_) => [
                  if (!a.acknowledged) const PopupMenuItem(value: 'acknowledge', child: Text('Acknowledge')),
                  const PopupMenuItem(value: 'resolve', child: Text('Resolve')),
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _swipeBg(IconData icon, String label, Color color, Alignment align) => Container(
    margin: const EdgeInsets.all(4),
    padding: const EdgeInsets.symmetric(horizontal: 20),
    alignment: align,
    decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(12)),
    child: Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, color: Colors.white),
        const SizedBox(width: 8),
        Text(label, style: const TextStyle(color: Colors.white)),
      ],
    ),
  );
}
