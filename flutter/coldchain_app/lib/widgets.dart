import 'dart:math' as math;

import 'package:flutter/material.dart';

import 'models.dart';

bool reduceMotion(BuildContext c) => MediaQuery.of(c).disableAnimations;

/// A number that rolls from its old value to the new one.
class Rolling extends StatelessWidget {
  const Rolling(this.value, {super.key, this.digits = 1, this.suffix = '', this.style});
  final double value;
  final int digits;
  final String suffix;
  final TextStyle? style;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(end: value),
    duration: reduceMotion(context) ? Duration.zero : const Duration(milliseconds: 700),
    curve: Curves.easeOutCubic,
    builder: (_, v, _) =>
        Text('${v.toStringAsFixed(digits)}$suffix', style: (style ?? const TextStyle()).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
  );
}

/// Circular tank whose liquid level tracks temperature against the limits.
class LiquidGauge extends StatefulWidget {
  const LiquidGauge({super.key, required this.sensor, this.size = 76});
  final Sensor sensor;
  final double size;

  @override
  State<LiquidGauge> createState() => _LiquidGaugeState();
}

class _LiquidGaugeState extends State<LiquidGauge> with SingleTickerProviderStateMixin {
  late final _wave = AnimationController(vsync: this, duration: const Duration(seconds: 3));

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    reduceMotion(context) ? _wave.stop() : _wave.repeat();
  }

  @override
  void dispose() {
    _wave.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final s = widget.sensor;
    final pad = math.max((s.maxTemp - s.minTemp) * 0.6, 3);
    final temp = s.last?.temp ?? s.minTemp;
    final level = ((temp - (s.minTemp - pad)) / (s.maxTemp - s.minTemp + 2 * pad)).clamp(0.08, 0.95);
    return TweenAnimationBuilder<double>(
      tween: Tween(end: level.toDouble()),
      duration: const Duration(milliseconds: 900),
      curve: Curves.easeOutBack,
      builder: (context, v, _) => RepaintBoundary(
        child: CustomPaint(size: Size.square(widget.size), painter: _LiquidPainter(v, s.status.color, _wave)),
      ),
    );
  }
}

class _LiquidPainter extends CustomPainter {
  _LiquidPainter(this.level, this.color, this.wave) : super(repaint: wave);
  final double level;
  final Color color;
  final Animation<double> wave;

  @override
  void paint(Canvas canvas, Size size) {
    final r = size.width / 2;
    final c = Offset(r, r);
    canvas.drawCircle(c, r, Paint()..color = color.withValues(alpha: 0.12));
    canvas.save();
    canvas.clipPath(Path()..addOval(Rect.fromCircle(center: c, radius: r - 3)));
    for (final (shift, alpha) in [(0.0, 0.45), (0.5, 0.85)]) {
      final path = Path()..moveTo(0, size.height);
      for (var x = 0.0; x <= size.width; x += 2) {
        final y = size.height * (1 - level) + math.sin((x / size.width + wave.value + shift) * 2 * math.pi) * size.height * 0.035;
        path.lineTo(x, y);
      }
      path
        ..lineTo(size.width, size.height)
        ..close();
      canvas.drawPath(path, Paint()..color = color.withValues(alpha: alpha));
    }
    canvas.restore();
    canvas.drawCircle(
      c,
      r - 1,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..color = color,
    );
  }

  @override
  bool shouldRepaint(_LiquidPainter old) => old.level != level || old.color != color;
}

/// Line chart with an in-range band and, when [interactive], a touch scrubber.
class TempChart extends StatefulWidget {
  const TempChart({super.key, required this.readings, required this.min, required this.max, required this.color, this.height = 40, this.interactive = false});
  final List<Reading> readings;
  final double min, max, height;
  final Color color;
  final bool interactive;

  @override
  State<TempChart> createState() => _TempChartState();
}

class _TempChartState extends State<TempChart> {
  double? _touch;

  @override
  Widget build(BuildContext context) {
    final chart = TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: 1),
      duration: reduceMotion(context) ? Duration.zero : const Duration(milliseconds: 1100),
      curve: Curves.easeInOutCubic,
      builder: (context, reveal, _) =>
          CustomPaint(size: Size(double.infinity, widget.height), painter: _ChartPainter(widget, reveal, _touch, Theme.of(context).colorScheme.onSurface)),
    );
    if (!widget.interactive) return chart;
    return Semantics(
      label: 'Temperature history chart. Drag to inspect.',
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: (d) => setState(() => _touch = d.localPosition.dx),
        onHorizontalDragUpdate: (d) => setState(() => _touch = d.localPosition.dx),
        onHorizontalDragEnd: (_) => setState(() => _touch = null),
        onTapUp: (_) => setState(() => _touch = null),
        child: chart,
      ),
    );
  }
}

class _ChartPainter extends CustomPainter {
  _ChartPainter(this.w, this.reveal, this.touch, this.ink);
  final TempChart w;
  final double reveal;
  final double? touch;
  final Color ink;

  @override
  void paint(Canvas canvas, Size size) {
    final rs = w.readings;
    if (rs.length < 2) return;
    var lo = rs.map((r) => r.temp).reduce(math.min), hi = rs.map((r) => r.temp).reduce(math.max);
    if (w.interactive) {
      lo = math.min(lo, w.min) - 1;
      hi = math.max(hi, w.max) + 1;
    } else if (hi - lo < 1) {
      hi = lo + 1;
    }
    final t0 = rs.first.time.millisecondsSinceEpoch;
    final span = math.max(rs.last.time.millisecondsSinceEpoch - t0, 1);
    double x(Reading r) => (r.time.millisecondsSinceEpoch - t0) / span * size.width;
    // Sparklines space points evenly, like the web dashboard; only the large
    // chart needs a true time axis.
    double px(int i) => w.interactive ? x(rs[i]) : i / (rs.length - 1) * size.width;
    double y(double t) => size.height - 2 - (t - lo) / (hi - lo) * (size.height - 4);

    if (w.interactive) {
      canvas.drawRect(Rect.fromLTRB(0, y(w.max), size.width, y(w.min)), Paint()..color = const Color(0xFF14B8A6).withValues(alpha: 0.1));
      for (final limit in [w.min, w.max]) {
        _label(canvas, '${limit.toStringAsFixed(0)}°', Offset(2, y(limit) - 14), ink.withValues(alpha: 0.5));
      }
    }

    final line = Path()..moveTo(px(0), y(rs.first.temp));
    for (var i = 1; i < rs.length; i++) {
      line.lineTo(px(i), y(rs[i].temp));
    }
    canvas.save();
    canvas.clipRect(Rect.fromLTWH(0, 0, size.width * reveal, size.height));
    canvas.drawPath(
      Path.from(line)
        ..lineTo(size.width, size.height)
        ..lineTo(0, size.height)
        ..close(),
      Paint()
        ..shader = LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [w.color.withValues(alpha: 0.35), w.color.withValues(alpha: 0)],
        ).createShader(Offset.zero & size),
    );
    canvas.drawPath(
      line,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2.2
        ..strokeJoin = StrokeJoin.round
        ..color = w.color,
    );
    canvas.restore();

    if (touch != null) {
      final nearest = rs.reduce((a, b) => (x(a) - touch!).abs() < (x(b) - touch!).abs() ? a : b);
      final p = Offset(x(nearest), y(nearest.temp));
      canvas.drawLine(Offset(p.dx, 0), Offset(p.dx, size.height), Paint()..color = ink.withValues(alpha: 0.4));
      canvas.drawCircle(p, 5, Paint()..color = w.color);
      final time = TimeOfDay.fromDateTime(nearest.time);
      _label(
        canvas,
        '${nearest.temp.toStringAsFixed(2)}°C  ${time.hour}:${time.minute.toString().padLeft(2, '0')}',
        Offset((p.dx - 50).clamp(0, math.max(size.width - 110, 0)), 0),
        ink,
      );
    }
  }

  void _label(Canvas canvas, String text, Offset at, Color color) {
    (TextPainter(
      text: TextSpan(
        text: text,
        style: TextStyle(color: color, fontSize: 11, fontWeight: FontWeight.w600),
      ),
      textDirection: TextDirection.ltr,
    )..layout()).paint(canvas, at);
  }

  @override
  bool shouldRepaint(_ChartPainter old) => old.reveal != reveal || old.touch != touch || old.w.readings != w.readings || old.w.color != w.color;
}

/// Fades and lifts a list item into place, staggered by position.
class Entrance extends StatelessWidget {
  const Entrance({super.key, required this.index, required this.child});
  final int index;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    if (reduceMotion(context)) return child;
    final delay = math.min(index, 6) * 80;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: 1),
      duration: Duration(milliseconds: 450 + delay),
      curve: Interval(delay / (450 + delay), 1, curve: Curves.easeOutCubic),
      builder: (_, v, c) => Opacity(
        opacity: v,
        child: Transform.translate(offset: Offset(0, 24 * (1 - v)), child: c),
      ),
      child: child,
    );
  }
}

class StatusChip extends StatelessWidget {
  const StatusChip(this.status, {super.key});
  final Status status;

  @override
  Widget build(BuildContext context) => AnimatedContainer(
    duration: const Duration(milliseconds: 300),
    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
    decoration: BoxDecoration(color: status.color.withValues(alpha: 0.15), borderRadius: BorderRadius.circular(20)),
    child: Text(
      status.label,
      style: TextStyle(color: status.color, fontSize: 12, fontWeight: FontWeight.w600),
    ),
  );
}
