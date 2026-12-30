import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import 'api.dart';
import 'screens/connect_screen.dart';
import 'screens/home_screen.dart';
import 'store.dart';

// Optional demo defaults:
//   flutter run --dart-define=SERVER=http://10.0.2.2:8080 --dart-define=API_KEY=demo-key
const _server = String.fromEnvironment('SERVER');
const _apiKey = String.fromEnvironment('API_KEY');

void main() => runApp(const ColdChainApp());

class ColdChainApp extends StatefulWidget {
  const ColdChainApp({super.key});

  @override
  State<ColdChainApp> createState() => _ColdChainAppState();
}

class _ColdChainAppState extends State<ColdChainApp> {
  static const _storage = FlutterSecureStorage();
  Store? _store;
  bool _ready = false;
  String _url = _server;

  @override
  void initState() {
    super.initState();
    _restore();
  }

  Future<void> _restore() async {
    String? url, key;
    try {
      url = await _storage.read(key: 'url');
      key = await _storage.read(key: 'key');
    } catch (e) {
      debugPrint('Secure storage unavailable: $e');
    }
    if (_server.isNotEmpty && _apiKey.isNotEmpty) {
      url = _server;
      key = _apiKey;
    }
    setState(() {
      _url = url ?? (defaultTargetPlatform == TargetPlatform.android ? 'http://10.0.2.2:8080' : 'http://127.0.0.1:8080');
      if (url != null && key != null) _store = Store(Api(url, key));
      _ready = true;
    });
  }

  Future<void> _connected(String url, String key) async {
    try {
      await _storage.write(key: 'url', value: url);
      await _storage.write(key: 'key', value: key);
    } catch (e) {
      debugPrint('Could not save credentials: $e');
    }
    setState(() {
      _url = url;
      _store = Store(Api(url, key));
    });
  }

  Future<void> _signOut() async {
    try {
      await _storage.delete(key: 'key');
    } catch (e) {
      debugPrint('Could not clear credentials: $e');
    }
    final old = _store;
    setState(() => _store = null);
    // Dispose after the screens listening to it have gone.
    WidgetsBinding.instance.addPostFrameCallback((_) => old?.dispose());
  }

  ThemeData _theme(Brightness b) {
    final dark = b == Brightness.dark;
    final scheme = ColorScheme.fromSeed(seedColor: const Color(0xFF0EA5E9), brightness: b, surface: dark ? const Color(0xFF070C18) : const Color(0xFFF4F7FC));
    return ThemeData(
      colorScheme: scheme,
      cardTheme: CardThemeData(color: dark ? const Color(0xFF0F172A) : Colors.white, elevation: 0),
      inputDecorationTheme: const InputDecorationTheme(border: OutlineInputBorder()),
    );
  }

  @override
  Widget build(BuildContext context) => MaterialApp(
    // A new session gets a new navigator, so no route outlives its store.
    key: ValueKey(_store),
    title: 'ColdChain',
    debugShowCheckedModeBanner: false,
    theme: _theme(Brightness.light),
    darkTheme: _theme(Brightness.dark),
    home: !_ready
        ? const Scaffold(body: Center(child: CircularProgressIndicator()))
        : _store == null
        ? ConnectScreen(url: _url, onConnected: _connected)
        : HomeScreen(store: _store!, onSignOut: _signOut),
  );
}
