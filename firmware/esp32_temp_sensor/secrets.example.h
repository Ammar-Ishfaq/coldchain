// secrets.example.h - template for secrets.h
//
// Copy this file to secrets.h in the same directory and fill in real values.
// secrets.h is never committed; the sketch falls back to this template via
// #if __has_include("secrets.h") so it still compiles without it.
//
// The placeholder values below are intentionally invalid: leave them until you
// replace secrets.h with your own credentials.

#ifndef SECRETS_EXAMPLE_H
#define SECRETS_EXAMPLE_H

// ---- WiFi ---------------------------------------------------------------------
#define WIFI_SSID     "YOUR_WIFI_SSID"
#define WIFI_PASSWORD "YOUR_WIFI_PASSWORD"

// ---- MQTT broker (your Go backend) --------------------------------------------
#define MQTT_HOST     "192.168.1.100"
#define MQTT_PORT     1883

// Optional: uncomment (and fill in) only if your broker requires authentication.
// #define MQTT_USERNAME "sensor"
// #define MQTT_PASSWORD "secret"

#endif // SECRETS_EXAMPLE_H
