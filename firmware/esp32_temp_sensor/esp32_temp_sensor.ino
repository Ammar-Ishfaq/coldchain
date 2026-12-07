#include <OneWire.h>
#include <DallasTemperature.h>
#include <WiFi.h>
#include <PubSubClient.h>
#include <ArduinoJson.h>

// WiFi credentials (change these)
const char* ssid = "YOUR_WIFI_SSID";
const char* password = "YOUR_WIFI_PASSWORD";

// MQTT broker (your Go backend or public broker like test.mosquitto.org)
const char* mqtt_server = "test.mosquitto.org";  // Change to your backend IP in production
const int mqtt_port = 1883;

// Sensor configuration
const char* sensor_id = "S001";
const float temp_threshold_high = 8.0;   // Celsius - alert if above
const float temp_threshold_low = 2.0;    // Celsius - alert if below
const unsigned long read_interval = 30000; // 30 seconds

// Pin definitions (ESP32)
#define ONE_WIRE_BUS 4    // DS18B20 data pin
#define DOOR_PIN 5        // Reed switch (HIGH = closed, LOW = open)
#define LED_PIN 2         // Built-in LED for status

// Globals
OneWire oneWire(ONE_WIRE_BUS);
DallasTemperature sensors(&oneWire);
WiFiClient wifiClient;
PubSubClient mqttClient(wifiClient);

unsigned long lastReadTime = 0;
float currentTemp = 0.0;
bool doorOpen = false;
int batteryPercent = 100;

void setup() {
  Serial.begin(115200);
  delay(1000);
  
  Serial.println("ColdChain ESP32 Firmware Starting...");
  
  pinMode(DOOR_PIN, INPUT_PULLUP);
  pinMode(LED_PIN, OUTPUT);
  digitalWrite(LED_PIN, LOW);
  
  sensors.begin();
  
  connectWiFi();
  mqttClient.setServer(mqtt_server, mqtt_port);
  mqttClient.setCallback(mqttCallback);
  
  Serial.println("Setup complete. Starting loop...");
}

void loop() {
  if (WiFi.status() != WL_CONNECTED) {
    connectWiFi();
  }
  
  if (!mqttClient.connected()) {
    connectMQTT();
  }
  mqttClient.loop();
  
  unsigned long now = millis();
  if (now - lastReadTime >= read_interval) {
    lastReadTime = now;
    readAndPublish();
  }
  
  // Blink LED to show we're alive
  digitalWrite(LED_PIN, (now / 1000) % 2 == 0 ? HIGH : LOW);
}

void readAndPublish() {
  // Read temperature
  sensors.requestTemperatures();
  currentTemp = sensors.getTempCByIndex(0);
  
  // Check if sensor is connected
  if (currentTemp == DEVICE_DISCONNECTED_C || currentTemp < -55.0) {
    Serial.println("ERROR: DS18B20 not connected! Skipping publish.");
    return;  // Don't publish invalid readings
  }
  
  // Read door sensor (inverted because of pull-up)
  doorOpen = (digitalRead(DOOR_PIN) == LOW);
  
  // Simulate battery (in real use, read from ADC)
  batteryPercent = estimateBattery();
  
  // Build JSON payload
  StaticJsonDocument<256> doc;
  doc["sensor_id"] = sensor_id;
  doc["temp"] = round(currentTemp * 100) / 100.0;  // 2 decimal places
  doc["door_open"] = doorOpen;
  doc["battery"] = batteryPercent;
  doc["timestamp"] = getISO8601Time();
  
  char payload[256];
  serializeJson(doc, payload);
  
  // Publish to MQTT
  String topic = "coldchain/sensor/" + String(sensor_id) + "/reading";
  bool published = mqttClient.publish(topic.c_str(), payload);
  
  // Print to Serial for debugging
  Serial.print("Published to ");
  Serial.print(topic);
  Serial.print(": ");
  Serial.println(payload);
  
  if (!published) {
    Serial.println("ERROR: MQTT publish failed!");
  }
  
  // Local alert check
  if (currentTemp > temp_threshold_high) {
    Serial.println("ALERT: Temperature too HIGH!");
    // Could trigger local buzzer here
  } else if (currentTemp < temp_threshold_low && currentTemp != -127.0) {
    Serial.println("ALERT: Temperature too LOW!");
  }
  
  if (doorOpen) {
    Serial.println("ALERT: Door is OPEN!");
  }
}

void connectWiFi() {
  Serial.print("Connecting to WiFi");
  WiFi.begin(ssid, password);
  
  int attempts = 0;
  while (WiFi.status() != WL_CONNECTED && attempts < 30) {
    delay(500);
    Serial.print(".");
    attempts++;
  }
  
  if (WiFi.status() == WL_CONNECTED) {
    Serial.println();
    Serial.print("WiFi connected. IP: ");
    Serial.println(WiFi.localIP());
  } else {
    Serial.println("\nWiFi connection FAILED. Will retry...");
  }
}

void connectMQTT() {
  while (!mqttClient.connected()) {
    Serial.print("Connecting to MQTT...");
    
    String clientId = "coldchain-" + String(sensor_id) + "-" + String(random(0xffff), HEX);
    
    if (mqttClient.connect(clientId.c_str())) {
      Serial.println("connected");
      
      // Subscribe to alert topic
      String alertTopic = "coldchain/sensor/" + String(sensor_id) + "/alert";
      mqttClient.subscribe(alertTopic.c_str());
      Serial.print("Subscribed to: ");
      Serial.println(alertTopic);
    } else {
      Serial.print("failed, rc=");
      Serial.print(mqttClient.state());
      Serial.println(" retrying in 5 seconds...");
      delay(5000);
    }
  }
}

void mqttCallback(char* topic, byte* payload, unsigned int length) {
  Serial.print("Message received [");
  Serial.print(topic);
  Serial.print("]: ");
  
  for (unsigned int i = 0; i < length; i++) {
    Serial.print((char)payload[i]);
  }
  Serial.println();
  
  // Could parse alert and trigger local buzzer/LED here
}

int estimateBattery() {
  // TODO: Read actual voltage from ADC pin
  // For now, simulate slow drain
  static int batt = 100;
  batt -= random(0, 2);
  if (batt < 20) batt = 100;  // Simulate recharge for demo
  return batt;
}

String getISO8601Time() {
  // For demo, just return millis as placeholder
  // In production, use NTP or RTC module
  unsigned long epoch = millis() / 1000;
  char buf[25];
  sprintf(buf, "2026-12-07T%02lu:%02lu:%02luZ", 
          (epoch / 3600) % 24, (epoch / 60) % 60, epoch % 60);
  return String(buf);
}
