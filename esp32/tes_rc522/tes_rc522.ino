#include <SPI.h>
#include <MFRC522.h>

#define SS_PIN  5
#define RST_PIN 4

MFRC522 rfid(SS_PIN, RST_PIN);
String lastUID = "";

void setup() {
  Serial.begin(115200);
  delay(500);
  SPI.begin();
  rfid.PCD_Init();
  byte v = rfid.PCD_ReadRegister(rfid.VersionReg);
  Serial.print("Versi firmware RC522: 0x");
  Serial.println(v, HEX);
  if (v == 0x00 || v == 0xFF) {
    Serial.println("PERINGATAN: cek kabel SPI / 3.3V!");
  }
  Serial.println("Tap kartu / gantungan / e-KTP...");
}

void loop() {
  if (!rfid.PICC_IsNewCardPresent() || !rfid.PICC_ReadCardSerial()) return;

  String uid = "";
  for (byte i = 0; i < rfid.uid.size; i++) {
    if (rfid.uid.uidByte[i] < 0x10) uid += "0";
    uid += String(rfid.uid.uidByte[i], HEX);
  }
  uid.toUpperCase();

  Serial.printf("UID (%d byte): %s | %s",
    rfid.uid.size,
    uid.c_str(),
    (uid == lastUID) ? "SAMA dari tap sebelumnya" : "BEDA dari tap sebelumnya");

  if (rfid.uid.size == 4 && uid.startsWith("08")) {
    Serial.print(" [UID ACAK - tidak bisa dipakai absen]");
  }
  Serial.println();

  lastUID = uid;
  rfid.PICC_HaltA();
  rfid.PCD_StopCrypto1();
  delay(400);
}
