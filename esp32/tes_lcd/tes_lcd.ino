#include <LiquidCrystal.h>

LiquidCrystal lcd(13, 14, 27, 26, 25, 33); // RS, E, D4, D5, D6, D7

void setup() {
  lcd.begin(16, 2);
  lcd.setCursor(0, 0);
  lcd.print("Halo NAVA");
  lcd.setCursor(0, 1);
  lcd.print("LCD 16x2 OK");
}

void loop() {}
