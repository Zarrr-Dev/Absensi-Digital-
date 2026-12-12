#include <WiFi.h>
#include <WiFiClientSecure.h>
#include <HTTPClient.h>
#include <SPI.h>
#include <MFRC522.h>
#include <ArduinoJson.h>
#include "secrets.h"

#define SS_PIN 5
#define RST_PIN 22
#define BUZZER 4
MFRC522 rfid(SS_PIN, RST_PIN);

void beep(int n) {
  for (int i = 0; i < n; i++) {
    digitalWrite(BUZZER, HIGH); delay(120);
    digitalWrite(BUZZER, LOW);  delay(120);
  }
}

void connectWiFi() {
  if (WiFi.status() == WL_CONNECTED) return;
  WiFi.begin(WIFI_SSID, WIFI_PASS);
  unsigned long t = millis();
  while (WiFi.status() != WL_CONNECTED && millis() - t < 15000) delay(300);
}

void kirimUID(const String &uid) {
  connectWiFi();
  if (WiFi.status() != WL_CONNECTED) { beep(3); return; }

  WiFiClientSecure client;
  client.setInsecure();  // prototype; nanti pasang sertifikat root
  HTTPClient http;
  http.setTimeout(8000);
  http.begin(client, SERVER_URL);
  http.addHeader("Content-Type", "application/json");
  http.addHeader("X-API-Key", API_KEY);

  int code = http.POST("{\"uid\":\"" + uid + "\"}");
  String body = http.getString();
  http.end();

  JsonDocument doc;
  deserializeJson(doc, body);
  if (code == 200) {
    Serial.printf("HADIR: %s | %s %s | %s\n",
      doc["nama"].as<const char*>(), doc["kelas"].as<const char*>(),
      doc["jurusan"].as<const char*>(), doc["waktu"].as<const char*>());
    beep(1);
  } else if (code == 409) {
    Serial.println("Sudah absen hari ini");
    beep(2);
  } else {
    Serial.printf("Gagal, kode %d: %s\n", code, body.c_str());
    beep(3);
  }
}

void setup() {
  Serial.begin(115200);
  pinMode(BUZZER, OUTPUT);
  SPI.begin();
  rfid.PCD_Init();
  connectWiFi();
  Serial.println("Siap, tap kartu...");
}

void loop() {
  if (!rfid.PICC_IsNewCardPresent() || !rfid.PICC_ReadCardSerial()) return;
  String uid = "";
  for (byte i = 0; i < rfid.uid.size; i++) {
    if (rfid.uid.uidByte[i] < 0x10) uid += "0";
    uid += String(rfid.uid.uidByte[i], HEX);
  }
  uid.toUpperCase();
  Serial.println("UID: " + uid);
  kirimUID(uid);
  rfid.PICC_HaltA();
  rfid.PCD_StopCrypto1();
  delay(1500);
}
