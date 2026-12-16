#include <Wire.h>
#include <Adafruit_GFX.h>
#include <Adafruit_SSD1306.h>

Adafruit_SSD1306 oled(128, 64, &Wire, -1); // ganti 32 jika OLED 128x32

void setup() {
  Serial.begin(115200);
  Wire.begin(21, 22); // SDA=21, SCL=22
  if (!oled.begin(SSD1306_SWITCHCAPVCC, 0x3C)) {
    Serial.println("OLED tidak ditemukan di 0x3C (coba 0x3D atau cek SDA/SCL)");
    while (true) delay(1000);
  }
  Serial.println("OLED OK di 0x3C");
  oled.clearDisplay();
  oled.fillRoundRect(26, 14, 26, 28, 6, SSD1306_WHITE);
  oled.fillRoundRect(76, 14, 26, 28, 6, SSD1306_WHITE);
  oled.drawCircleHelper(64, 46, 12, 0x4 | 0x8, SSD1306_WHITE);
  oled.drawCircleHelper(64, 46, 11, 0x4 | 0x8, SSD1306_WHITE);
  oled.display();
}

void loop() {}
