// ColdChain ESP32 sensor: temperature (DS18B20) + door reed switch + battery.
//
// MQTT contract with the Go backend (QoS 1 via 256dpi/arduino-mqtt):
//   coldchain/sensor/{id}/reading  -> {"sensor_id","temp","door_open","battery","timestamp","buffered"?}
//     - "timestamp" is RFC3339 UTC and is OMITTED until the NTP clock is synced.
//     - "buffered" is present (true) only on replayed offline readings.
//   coldchain/sensor/{id}/status   -> retained, QoS 1: {"online":true} on connect,
//                                     last-will {"online":false} on ungraceful disconnect.
//
// Design goals:
//   - non-blocking WiFi + MQTT reconnect with exponential backoff (no delay() loops in loop())
//   - non-blocking DS18B20 conversion (12-bit, 750 ms, driven by a state machine)
//   - NTP-synced RFC3339 UTC timestamps
//   - fixed-size RAM ring buffer of readings taken while offline, replayed oldest-first at a limited rate
//   - immediate (debounced) publish on door state change
//   - real battery voltage read from an ADC pin through a voltage divider
//   - hardware watchdog (esp_task_wdt)
//   - rejects DS18B20 error values (-127 = DEVICE_DISCONNECTED_C and 85.0 = power-on default)

#include <Arduino.h>
#include <math.h>
#include <WiFi.h>
#include <time.h>
#include "esp_task_wdt.h"
#include "esp32-hal-adc.h"
#include <OneWire.h>
#include <DallasTemperature.h>
#include <MQTTClient.h>

// ---- Secrets -----------------------------------------------------------------
// Real credentials live in secrets.h (never commit it). If it is missing we fall
// back to the committed template so the sketch still compiles.
#if __has_include("secrets.h")
  #include "secrets.h"
#else
  #include "secrets.example.h"
#endif

// ---- Device / hardware configuration ----------------------------------------
static const char* SENSOR_ID = "S001";   // unique per device

// Pins
static const int ONE_WIRE_PIN   = 4;     // DS18B20 data line (needs a 4.7 kOhm pull-up to 3V3)
static const int DOOR_PIN        = 5;     // reed switch, INPUT_PULLUP
static const int LED_PIN         = 2;     // on-board LED of most ESP32 DevKits
static const int BATTERY_ADC_PIN = 34;    // ADC1_CH6 (input-only, no pull-up). Use ADC1 (GPIO 32-39):
                                          // ADC2 pins conflict with the WiFi radio.

// Door reed switch wiring:
//   The reed switch is wired between DOOR_PIN and GND.
//   Door CLOSED -> magnet holds the reed closed -> the pin reads LOW.
//   Door OPEN   -> reed open -> the internal pull-up drives the pin HIGH.
// The "open" logic level is captured in one named constant so the wiring
// assumption is explicit and easy to flip if your mounting is the other way round.
static const int DOOR_OPEN_LEVEL = HIGH;

// Battery voltage divider (R1 from battery to the ADC junction, R2 from the
// junction to GND, ADC tap at the junction):
//   Vbatt = Vadc * (R1 + R2) / R2
static const float BATTERY_R1_OHM      = 100000.0f; // battery -> ADC
static const float BATTERY_R2_OHM      = 100000.0f; // ADC -> GND
static const float BATTERY_FULL_V      = 4.2f;      // 100% (Li-Ion/LiPo)
static const float BATTERY_EMPTY_V     = 3.0f;      // 0%
static const int   BATTERY_ADC_SAMPLES = 8;         // ADC samples to average

// Timing (milliseconds)
static const uint32_t READ_INTERVAL_MS        = 30000; // periodic temperature reading
static const uint32_t DS18B20_CONVERSION_MS   = 750;   // 12-bit conversion time
static const uint32_t DOOR_DEBOUNCE_MS        = 50;    // reed switch debounce
static const uint32_t REPLAY_INTERVAL_MS      = 500;   // min spacing between replayed readings
static const uint32_t WIFI_CONNECT_TIMEOUT_MS = 15000; // give up an in-flight WiFi attempt after this
static const uint32_t BACKOFF_MIN_MS          = 1000;
static const uint32_t BACKOFF_MAX_MS          = 60000;
static const uint32_t WDT_TIMEOUT_S           = 30;    // hardware watchdog

// NTP
static const char*    NTP_SERVER_1     = "pool.ntp.org";
static const char*    NTP_SERVER_2     = "time.nist.gov";
static const uint64_t NTP_SYNCED_EPOCH = 1577836800ULL; // 2020-01-01T00:00:00Z

// Ring buffer of readings taken while offline
static const size_t RING_BUFFER_SIZE = 64;

// ---- Runtime state -----------------------------------------------------------
WiFiClient wifiClient;
MQTTClient mqttClient(512); // 512-byte packet buffer
OneWire oneWire(ONE_WIRE_PIN);
DallasTemperature sensors(&oneWire);

struct Reading {
  float    temp;
  bool     doorOpen;
  uint8_t  battery;
  bool     hasTimestamp;
  uint64_t timestampEpoch; // unix seconds; valid only when hasTimestamp
};

Reading ringBuffer[RING_BUFFER_SIZE];
size_t ringHead  = 0; // index of the oldest buffered reading
size_t ringCount = 0; // number of buffered readings

// WiFi
bool     wifiConnecting  = false;
uint32_t wifiLastAttempt = 0;
uint32_t wifiBackoff     = BACKOFF_MIN_MS;

// MQTT
bool     mqttConfigured  = false;
uint32_t mqttLastAttempt = 0;
uint32_t mqttBackoff     = BACKOFF_MIN_MS;

// Temperature state machine
enum TempState { TEMP_IDLE, TEMP_CONVERTING };
TempState tempState         = TEMP_IDLE;
uint32_t  tempConvertStart  = 0;
uint32_t  lastReadScheduled = 0;
float     lastTemp          = NAN;
bool      lastTempValid     = false;

// Door debounce
bool     doorRaw           = false;
bool     doorDebounced     = false;
bool     doorDebouncedInit = false;
uint32_t doorLastRawChange = 0;

// Replay pacing
uint32_t lastReplayAt = 0;

// ---- Small helpers -----------------------------------------------------------
static inline uint32_t min32(uint32_t a, uint32_t b) { return a < b ? a : b; }

String readingTopic() { return "coldchain/sensor/" + String(SENSOR_ID) + "/reading"; }
String statusTopic()  { return "coldchain/sensor/" + String(SENSOR_ID) + "/status"; }

bool ntpNow(uint64_t* epochOut) {
  time_t now = time(nullptr);
  if (now < (time_t)NTP_SYNCED_EPOCH) return false; // clock not yet NTP-synced
  *epochOut = (uint64_t)now;
  return true;
}

void formatEpoch(uint64_t epoch, char* buf, size_t len) {
  struct tm tmv;
  time_t t = (time_t)epoch;
  gmtime_r(&t, &tmv);
  strftime(buf, len, "%Y-%m-%dT%H:%M:%SZ", &tmv); // RFC3339 UTC
}

bool isValidTemp(float t) {
  if (isnan(t)) return false;
  if (t <= DEVICE_DISCONNECTED_C + 0.5f) return false; // -127.0: no device / bad read
  if (fabsf(t - 85.0f) < 0.25f) return false;          // 85.0: DS18B20 power-on default
  if (t < -55.0f || t > 125.0f) return false;          // outside DS18B20 range
  return true;
}

uint8_t readBatteryPercent() {
  uint32_t sum = 0;
  for (int i = 0; i < BATTERY_ADC_SAMPLES; i++) {
    sum += analogReadMilliVolts(BATTERY_ADC_PIN);
    delayMicroseconds(200);
  }
  float adcV  = (sum / (float)BATTERY_ADC_SAMPLES) / 1000.0f;
  float battV = adcV * (BATTERY_R1_OHM + BATTERY_R2_OHM) / BATTERY_R2_OHM;
  if (battV >= BATTERY_FULL_V)  return 100;
  if (battV <= BATTERY_EMPTY_V) return 0;
  return (uint8_t)roundf((battV - BATTERY_EMPTY_V) / (BATTERY_FULL_V - BATTERY_EMPTY_V) * 100.0f);
}

// ---- Ring buffer -------------------------------------------------------------
bool ringPush(const Reading& r) {
  if (ringCount == RING_BUFFER_SIZE) {
    // Full: evict the oldest slot so we keep the most recent RING_BUFFER_SIZE readings.
    ringHead = (ringHead + 1) % RING_BUFFER_SIZE;
    ringCount--;
  }
  ringBuffer[(ringHead + ringCount) % RING_BUFFER_SIZE] = r;
  ringCount++;
  return true;
}

bool ringPop(Reading& out) {
  if (ringCount == 0) return false;
  out = ringBuffer[ringHead];
  ringHead = (ringHead + 1) % RING_BUFFER_SIZE;
  ringCount--;
  return true;
}

// ---- Publishing --------------------------------------------------------------
void buildReadingPayload(const Reading& r, bool buffered, char* buf, size_t len) {
  char tempStr[16];
  snprintf(tempStr, sizeof(tempStr), "%.2f", r.temp);

  int n = snprintf(buf, len,
      "{\"sensor_id\":\"%s\",\"temp\":%s,\"door_open\":%s,\"battery\":%u",
      SENSOR_ID, tempStr, r.doorOpen ? "true" : "false", (unsigned)r.battery);
  if (n < 0 || (size_t)n >= len) { buf[0] = '\0'; return; }
  size_t off = (size_t)n;

  if (r.hasTimestamp) {
    char ts[32];
    formatEpoch(r.timestampEpoch, ts, sizeof(ts));
    n = snprintf(buf + off, len - off, ",\"timestamp\":\"%s\"", ts);
    if (n < 0 || (size_t)n >= len - off) { buf[0] = '\0'; return; }
    off += (size_t)n;
  }

  if (buffered) {
    n = snprintf(buf + off, len - off, ",\"buffered\":true");
    if (n < 0 || (size_t)n >= len - off) { buf[0] = '\0'; return; }
    off += (size_t)n;
  }

  snprintf(buf + off, len - off, "}");
}

bool publishReading(const Reading& r, bool buffered) {
  char payload[256];
  buildReadingPayload(r, buffered, payload, sizeof(payload));
  if (payload[0] == '\0') {
    Serial.println("MQTT: payload overflow, dropping reading");
    return true; // retrying could never succeed
  }
  String topic = readingTopic();
  bool ok = mqttClient.publish(topic.c_str(), payload, false, 1); // QoS 1, not retained
  Serial.printf("MQTT: publish %s [qos1%s] %s -> %s\n",
                topic.c_str(), buffered ? ",buffered" : "", payload, ok ? "ok" : "FAILED");
  return ok;
}

void publishStatus(bool online) {
  char payload[16];
  snprintf(payload, sizeof(payload), "{\"online\":%s}", online ? "true" : "false");
  String topic = statusTopic();
  mqttClient.publish(topic.c_str(), payload, true, 1); // QoS 1, retained
  Serial.printf("MQTT: status %s -> %s\n", topic.c_str(), payload);
}

// ---- Readings ----------------------------------------------------------------
Reading makeReading() {
  Reading r;
  r.temp        = lastTemp;
  r.doorOpen    = doorDebounced;
  r.battery     = readBatteryPercent();
  r.hasTimestamp = ntpNow(&r.timestampEpoch);
  return r;
}

void handleReading(Reading& r) {
  if (!mqttClient.connected() || !publishReading(r, false)) {
    ringPush(r);
    Serial.printf("Offline: buffered reading (buffer %u/%u)\n",
                  (unsigned)ringCount, (unsigned)RING_BUFFER_SIZE);
  }
}

void maybeStartReading(uint32_t now) {
  if (now - lastReadScheduled >= READ_INTERVAL_MS) {
    lastReadScheduled = now;
    sensors.requestTemperatures(); // non-blocking: starts a conversion
    tempState = TEMP_CONVERTING;
    tempConvertStart = now;
  }
}

void maybeFinishReading(uint32_t now) {
  if (tempState != TEMP_CONVERTING) return;
  if (now - tempConvertStart < DS18B20_CONVERSION_MS) return;
  tempState = TEMP_IDLE;

  float t = sensors.getTempCByIndex(0);
  if (isValidTemp(t)) {
    lastTemp = t;
    lastTempValid = true;
    Reading r = makeReading();
    handleReading(r);
  } else {
    Serial.printf("Temp: rejected invalid reading %.2f C\n", t);
  }
}

// ---- Door --------------------------------------------------------------------
void updateDoor(uint32_t now) {
  bool raw = (digitalRead(DOOR_PIN) == DOOR_OPEN_LEVEL);
  if (raw != doorRaw) {
    doorRaw = raw;
    doorLastRawChange = now;
  }
  if (!doorDebouncedInit) {
    doorDebounced = raw;
    doorDebouncedInit = true;
    return;
  }
  if (raw != doorDebounced && now - doorLastRawChange >= DOOR_DEBOUNCE_MS) {
    doorDebounced = raw;
    Serial.printf("Door: %s\n", doorDebounced ? "OPEN" : "CLOSED");
    // Publish immediately on a door state change.
    // Offline changes are buffered so the door history has no holes.
    if (lastTempValid) {
      Reading r = makeReading();
      handleReading(r);
    }
  }
}

// ---- WiFi ---------------------------------------------------------------------
void wifiStartConnect() {
  Serial.printf("WiFi: connecting to '%s'\n", WIFI_SSID);
  WiFi.persistent(false);
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASSWORD); // non-blocking
  wifiConnecting = true;
  wifiLastAttempt = millis();
}

void ntpStart() {
  configTime(0, 0, NTP_SERVER_1, NTP_SERVER_2); // offset 0 -> localtime == UTC
  Serial.println("NTP: sync requested");
}

// ---- MQTT ---------------------------------------------------------------------
bool mqttTryConnect() {
  if (!mqttConfigured) {
    mqttClient.begin(MQTT_HOST, MQTT_PORT, wifiClient);
    mqttClient.setOptions(5000, true, 30); // 5 s TCP timeout, clean session, 30 s keep-alive
    mqttConfigured = true;
  }

  String topic = statusTopic();
  String will  = "{\"online\":false}"; // last will, retained QoS 1
  String mac   = WiFi.macAddress();
  mac.replace(":", "");
  String id    = "coldchain-" + String(SENSOR_ID) + "-" + mac.substring(6); // last 3 MAC bytes

  mqttClient.setWill(topic.c_str(), will.c_str(), true, 1); // retained, QoS 1
#ifdef MQTT_USERNAME
  bool ok = mqttClient.connect(id.c_str(), MQTT_USERNAME, MQTT_PASSWORD);
#else
  bool ok = mqttClient.connect(id.c_str());
#endif
  if (ok) Serial.printf("MQTT: connected as %s\n", id.c_str());
  return ok;
}

void mqttOnConnected() {
  publishStatus(true);
}

// ---- LED heartbeat (cosmetic) --------------------------------------------------
void updateLed() {
  bool wifiOk = (WiFi.status() == WL_CONNECTED);
  bool mqttOk = mqttClient.connected();
  if (mqttOk) {
    digitalWrite(LED_PIN, (millis() / 1000) % 2 == 0 ? HIGH : LOW); // 1 s blink: all good
  } else if (wifiOk) {
    digitalWrite(LED_PIN, (millis() / 250) % 2 == 0 ? HIGH : LOW);  // 250 ms blink: wifi up, mqtt down
  } else {
    digitalWrite(LED_PIN, HIGH);                                    // solid: no wifi
  }
}

// ---- setup / loop ----------------------------------------------------------------
void setup() {
  Serial.begin(115200);
  Serial.println();
  Serial.println("ColdChain ESP32 sensor");
  Serial.printf("sensor_id=%s\n", SENSOR_ID);

  esp_task_wdt_init(WDT_TIMEOUT_S, true); // panic on timeout
  esp_task_wdt_add(NULL);                 // watch the loop task

  pinMode(DOOR_PIN, INPUT_PULLUP);
  pinMode(BATTERY_ADC_PIN, INPUT);
  pinMode(LED_PIN, OUTPUT);

  sensors.begin();
  sensors.setResolution(12);           // best accuracy; 750 ms conversion
  sensors.setWaitForConversion(false); // non-blocking requestTemperatures()

  // Kick off the first reading immediately (completes ~750 ms after boot).
  sensors.requestTemperatures();
  tempState = TEMP_CONVERTING;
  tempConvertStart = millis();
  lastReadScheduled = millis();

  Serial.printf("Battery: %u%%\n", (unsigned)readBatteryPercent());
}

void loop() {
  esp_task_wdt_reset();
  uint32_t now = millis();

  // --- WiFi (non-blocking, exponential backoff) ---
  if (WiFi.status() != WL_CONNECTED) {
    if (!wifiConnecting) {
      if (now - wifiLastAttempt >= wifiBackoff) {
        wifiStartConnect();
      }
    } else if (now - wifiLastAttempt >= WIFI_CONNECT_TIMEOUT_MS) {
      WiFi.disconnect(true);
      wifiConnecting = false;
      wifiBackoff = min32(wifiBackoff * 2, BACKOFF_MAX_MS);
      Serial.printf("WiFi: attempt timed out, next retry in %lu ms\n", (unsigned long)wifiBackoff);
    }
  } else {
    if (wifiConnecting) {
      wifiConnecting = false;
      wifiBackoff = BACKOFF_MIN_MS;
      Serial.printf("WiFi: connected, IP %s\n", WiFi.localIP().toString().c_str());
      ntpStart();
    }

    // --- MQTT (non-blocking, exponential backoff) ---
    if (!mqttClient.connected()) {
      if (now - mqttLastAttempt >= mqttBackoff) {
        mqttLastAttempt = now;
        if (mqttTryConnect()) {
          mqttBackoff = BACKOFF_MIN_MS;
          mqttOnConnected();
        } else {
          mqttBackoff = min32(mqttBackoff * 2, BACKOFF_MAX_MS);
          Serial.printf("MQTT: connect failed, next retry in %lu ms\n", (unsigned long)mqttBackoff);
        }
      }
    } else {
      mqttClient.loop();
      // Replay buffered readings oldest-first at a limited rate.
      if (ringCount > 0 && now - lastReplayAt >= REPLAY_INTERVAL_MS) {
        lastReplayAt = now;
        // Remove it only once the broker has acknowledged it.
        Reading sent;
        if (publishReading(ringBuffer[ringHead], true)) ringPop(sent);
      }
    }
  }

  // --- Sensor pipeline (runs regardless of connectivity) ---
  maybeStartReading(now);
  maybeFinishReading(now);
  updateDoor(now);

  updateLed();
}
