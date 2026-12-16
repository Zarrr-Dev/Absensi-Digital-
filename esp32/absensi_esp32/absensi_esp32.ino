#include <WiFi.h>
#include <WiFiClientSecure.h>
#include <HTTPClient.h>
#include <SPI.h>
#include <Wire.h>
#include <MFRC522.h>
#include <ArduinoJson.h>
#include <LiquidCrystal.h>
#include <Adafruit_GFX.h>
#include <Adafruit_SSD1306.h>
#include "secrets.h"

// ---- Pin ----
#define SS_PIN  5
#define RST_PIN 4
#define BUZZER  32   // opsional, isi -1 kalau tidak dipasang

MFRC522 rfid(SS_PIN, RST_PIN);
LiquidCrystal lcd(13, 14, 27, 26, 25, 33);          // RS, E, D4, D5, D6, D7
Adafruit_SSD1306 oled(128, 64, &Wire, -1);           // ganti 32 kalau OLED 128x32
bool oledOK = false;

enum Wajah { NETRAL, SENANG, SEDIH, MIKIR };

void gambarWajah(Wajah w) {
  if (!oledOK) return;
  oled.clearDisplay();
  int eh = (w == MIKIR) ? 10 : 28;
  int ey = 14 + (28 - eh) / 2;
  oled.fillRoundRect(26, ey, 26, eh, 6, SSD1306_WHITE);
  oled.fillRoundRect(76, ey, 26, eh, 6, SSD1306_WHITE);
  if (w == SENANG) {
    oled.drawCircleHelper(64, 46, 12, 0x4 | 0x8, SSD1306_WHITE);
    oled.drawCircleHelper(64, 46, 11, 0x4 | 0x8, SSD1306_WHITE);
  } else if (w == SEDIH) {
    oled.drawCircleHelper(64, 60, 12, 0x1 | 0x2, SSD1306_WHITE);
    oled.drawCircleHelper(64, 60, 11, 0x1 | 0x2, SSD1306_WHITE);
  } else {
    oled.drawFastHLine(54, 54, 20, SSD1306_WHITE);
  }
  oled.display();
}

void beep(int n) {
  if (BUZZER < 0) return;
  for (int i = 0; i < n; i++) {
    digitalWrite(BUZZER, HIGH); delay(120);
    digitalWrite(BUZZER, LOW);  delay(120);
  }
}

String ascii(const String &s) {
  String o = "";
  for (unsigned i = 0; i < s.length(); i++) {
    char c = s[i];
    if (c >= 32 && c < 127) o += c;
  }
  return o;
}

void tampil(const String &a, const String &b) {
  lcd.clear();
  lcd.setCursor(0, 0); lcd.print(ascii(a).substring(0, 16));
  lcd.setCursor(0, 1); lcd.print(ascii(b).substring(0, 16));
}

void idle() {
  tampil("Siap, tap kartu", WiFi.status() == WL_CONNECTED ? "WiFi OK" : "WiFi putus");
  gambarWajah(NETRAL);
}

void connectWiFi() {
  if (WiFi.status() == WL_CONNECTED) return;
  WiFi.begin(WIFI_SSID, WIFI_PASS);
  unsigned long t = millis();
  while (WiFi.status() != WL_CONNECTED && millis() - t < 15000) delay(300);
}

void kirimUID(const String &uid) {
  tampil("Memproses...", "");
  gambarWajah(MIKIR);
  connectWiFi();
  if (WiFi.status() != WL_CONNECTED) {
    tampil("Tidak ada WiFi", "Coba lagi");
    gambarWajah(SEDIH); beep(3); delay(2500); idle(); return;
  }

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
  String nama = doc["nama"] | "";

  if (code == 200) {
    String kelas = doc["kelas"] | "";
    String jur = doc["jurusan"] | "";
    String jenis = doc["jenis"] | "datang";
    String waktu = String(doc["waktu"] | "").substring(0, 5);
    jenis.toUpperCase();
    Serial.printf("%s: %s | %s %s | %s\n", jenis.c_str(), nama.c_str(), kelas.c_str(), jur.c_str(), waktu.c_str());
    tampil(nama, jenis + " " + waktu);
    gambarWajah(SENANG); beep(1);
    delay(1800);
    tampil(nama, kelas + " " + jur);
  } else if (code == 429) {
    String sisa = doc["sisa_menit"] | "";
    String baris2 = (sisa != "") ? ("Tunggu " + sisa + " mnt") : "Terlalu cepat";
    Serial.println("Terlalu cepat: " + baris2);
    tampil(nama, baris2);
    gambarWajah(MIKIR); beep(2);
  } else if (code == 409) {
    Serial.println("Sudah datang dan pulang hari ini");
    tampil(nama, "Sudah lengkap");
    gambarWajah(SEDIH); beep(2);
  } else if (code == 404) {
    Serial.println("Kartu tidak terdaftar: " + uid);
    tampil("Kartu tidak", "terdaftar");
    gambarWajah(SEDIH); beep(3);
  } else if (code == 401) {
    Serial.println("API key salah");
    tampil("Kunci API salah", "Cek secrets.h");
    gambarWajah(SEDIH); beep(3);
  } else {
    Serial.printf("Gagal, kode %d: %s\n", code, body.c_str());
    tampil("Server error", "Kode " + String(code));
    gambarWajah(SEDIH); beep(3);
  }
  delay(3000);
  idle();
}

void setup() {
  Serial.begin(115200);
  if (BUZZER >= 0) pinMode(BUZZER, OUTPUT);
  lcd.begin(16, 2);
  Wire.begin(21, 22);
  oledOK = oled.begin(SSD1306_SWITCHCAPVCC, 0x3C);
  if (!oledOK) Serial.println("OLED tidak terdeteksi (cek SDA/SCL dan alamat 0x3C)");
  SPI.begin();
  rfid.PCD_Init();
  tampil("Menyambung WiFi", "");
  gambarWajah(MIKIR);
  connectWiFi();
  idle();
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
  delay(500);
}
