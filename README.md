# Absensi Digital RFID

Sistem absensi siswa pakai kartu RFID. Siswa tap kartu ke alat, server mencatat nama, kelas, jurusan, dan waktu absen, lalu (opsional) mengirim pesan WhatsApp otomatis ke nomor orang tua/wali.

Dibuat sebagai proyek belajar: backend Go + SQLite, alat berbasis ESP32 + RC522, di-deploy ke Hack Club Nest.

## Cara kerja

1. Siswa menempelkan kartu ke modul RC522.
2. ESP32 membaca UID kartu dan mengirimnya ke server lewat HTTPS (`POST /api/absen`).
3. Server mencari UID di tabel `siswa`, mengecek apakah siswa itu sudah absen hari ini, lalu menyimpan waktu absen.
4. Server membalas nama, kelas, jurusan, dan jam ke ESP32 (bunyi buzzer 1x sukses, 2x sudah absen, 3x gagal).
5. Di belakang layar, server mengirim notifikasi ke nomor orang tua lewat OpenWA (kalau diaktifkan).

Waktu dibuat di server (zona WIB), jadi ESP32 tidak butuh modul RTC. Absen disimpan dulu, notifikasi dikirim belakangan secara asinkron, jadi absen tetap tercatat walaupun layanan notifikasi mati.

## Komponen

**Hardware**
- ESP32
- Modul RFID RC522 (13.56 MHz, SPI) + kartu Mifare 1K
- Buzzer aktif (opsional)
- Kabel jumper, breadboard (opsional)

**Software**
- Go (backend), SQLite lewat `modernc.org/sqlite` (pure Go, tidak butuh CGO)
- Arduino IDE + library `MFRC522` dan `ArduinoJson`
- OpenWA (opsional, untuk notifikasi WhatsApp)

## Struktur repo

```
.
├── main.go          # entry point, seed data, subcommand set-uid, routing
├── handler.go       # endpoint POST /api/absen
├── rekap.go         # endpoint GET /api/rekap
├── auth.go          # middleware API key
├── db.go            # skema dan koneksi SQLite
├── notif.go         # pengiriman notifikasi ke OpenWA
├── run.sh           # jalankan server dengan variabel dari .env
├── absensi.service  # template unit systemd
├── .env.example     # contoh konfigurasi
└── esp32/absensi_esp32/
    ├── absensi_esp32.ino
    └── secrets.h.example
```

## Database

Dua tabel:

- `siswa`: `id`, `uid` (unik, boleh kosong sebelum kartu didaftarkan), `nama`, `kelas`, `jurusan`, `no_hp`
- `absensi`: `id`, `siswa_id`, `waktu` (format RFC3339, WIB)

Saat tabel `siswa` masih kosong, server mengisi 3 data dummy (`TEST0001` sampai `TEST0003`) untuk keperluan tes. Hapus data ini sebelum dipakai sungguhan.

## API

Semua endpoint butuh header `X-API-Key` yang sama dengan `API_KEY` di server. Tanpa itu, server membalas `401`.

### `POST /api/absen`

Body:

```json
{"uid": "A34F9C12"}
```

Respons:

| Kode | Arti | Isi |
|------|------|-----|
| 200 | Absen tercatat | `{"nama","kelas","jurusan","waktu":"HH:MM:SS"}` |
| 409 | Sudah absen hari ini | `{"error":"sudah absen hari ini","nama":"..."}` |
| 404 | UID tidak terdaftar | `{"error":"kartu tidak terdaftar"}` |
| 400 | UID kosong atau body salah | `{"error":"uid kosong"}` |
| 401 | API key salah atau tidak ada | `{"error":"tidak diizinkan"}` |
| 405 | Method bukan POST | `{"error":"method tidak diizinkan"}` |

Satu siswa hanya bisa tercatat satu kali per hari (dihitung berdasarkan tanggal WIB).

### `GET /api/rekap`

Daftar absen pada satu hari. Tanpa parameter, yang dipakai adalah hari ini (WIB).

```
GET /api/rekap?tanggal=2026-12-12
```

Respons:

```json
{"tanggal":"2026-12-12","jumlah":1,"absen":[{"nama":"...","kelas":"...","jurusan":"...","waktu":"07:05:12"}]}
```

## Konfigurasi

Salin `.env.example` jadi `.env` lalu isi:

| Variabel | Fungsi | Default |
|----------|--------|---------|
| `API_KEY` | Kunci akses endpoint. Jika kosong, semua request ditolak | (wajib) |
| `PORT` | Port server | `8080` |
| `DB_PATH` | Lokasi file SQLite | `absensi.db` |
| `OPENWA_URL` | Alamat OpenWA. Jika kosong, pesan hanya ditulis ke log | kosong |
| `OPENWA_KEY` | API key OpenWA | kosong |

Buat kunci acak:

```bash
head -c 24 /dev/urandom | base64 | tr -d '/+='
```

File `.env`, `*.db`, dan `secrets.h` sudah ada di `.gitignore`. Jangan pernah di-commit.

## Menjalankan di lokal

```bash
go mod tidy
API_KEY=abc123 go run .
```

Tes dari terminal lain, tanpa alat RFID:

```bash
curl -X POST localhost:8080/api/absen -H "X-API-Key: abc123" -d '{"uid":"TEST0001"}'
curl -H "X-API-Key: abc123" localhost:8080/api/rekap
```

## Mendaftarkan kartu

Kartu RFID hanya menyimpan UID. Nama, kelas, dan jurusan disimpan di database, dipasangkan lewat UID.

1. Upload sketch pembaca UID (atau sketch utama, UID tampil di Serial Monitor 115200) ke ESP32.
2. Tap kartu, catat UID yang muncul. Tap beberapa kali untuk memastikan UID-nya stabil (beberapa kartu, termasuk e-KTP, bisa memberi UID acak).
3. Pasangkan UID ke siswa:

```bash
./run.sh set-uid "Nama Siswa" A34F9C12
```

Nama harus persis sama dengan di database (huruf besar-kecil berpengaruh). Perintah menampilkan `baris diubah: 1` jika berhasil. UID boleh 4 atau 7 byte, ditulis hex huruf besar tanpa spasi.

## Alat (ESP32 + RC522)

Wiring:

| RC522 | ESP32 |
|-------|-------|
| SDA | GPIO 5 |
| SCK | GPIO 18 |
| MOSI | GPIO 23 |
| MISO | GPIO 19 |
| RST | GPIO 22 |
| 3.3V | 3.3V (jangan ke 5V) |
| GND | GND |

Buzzer ke GPIO 4 dan GND.

Langkah:

1. Install library `MFRC522` dan `ArduinoJson` di Arduino IDE.
2. Di folder `esp32/absensi_esp32/`, salin `secrets.h.example` jadi `secrets.h`, isi WiFi, `SERVER_URL`, dan `API_KEY`.
3. Buka `absensi_esp32.ino`, pilih board ESP32, upload.

Catatan:
- Kode memakai `JsonDocument` (ArduinoJson v7). Untuk v6, ganti dengan `StaticJsonDocument<256>`.
- `client.setInsecure()` melewati verifikasi sertifikat dan hanya cocok untuk prototipe. Untuk pemakaian serius, pasang sertifikat root server.

## Deploy ke server (systemd)

```bash
git clone <url-repo> absensi && cd absensi
CGO_ENABLED=0 go build -o absensi-server .
cp .env.example .env        # isi API_KEY, PORT, dst
cp absensi.service /etc/systemd/system/   # ganti /home/USER/absensi sesuai lokasi
systemctl daemon-reload
systemctl enable --now absensi
```

Cek status dan log:

```bash
systemctl status absensi
journalctl -u absensi -n 20 --no-pager
```

Update setelah ada perubahan kode:

```bash
git pull
CGO_ENABLED=0 go build -o absensi-server .
systemctl restart absensi
```

### Domain di Hack Club Nest

Di dashboard Nest, menu Domains, tambahkan domain/subdomain dengan target port sesuai `PORT` di `.env`. HTTPS ditangani oleh proxy Nest. Pastikan port tidak bentrok dengan layanan lain di server yang sama.

## Notifikasi WhatsApp (opsional)

Server dapat mengirim pesan ke nomor orang tua lewat [OpenWA](https://github.com/open-wa/wa-automate-nodejs) yang berjalan sebagai REST API. Nomor disimpan di kolom `no_hp` (format `62...`, tanpa `0` dan tanpa `+`).

Status: kode pengirim ada di `notif.go`, tetapi path API (`/sendText`) dan nama header (`api_key`) masih perlu dicocokkan dengan dokumentasi OpenWA yang dipakai. Jika `OPENWA_URL` kosong, pesan hanya ditulis ke log.

Catatan penting:
- OpenWA bukan layanan resmi WhatsApp. Gunakan nomor khusus bot, bukan nomor pribadi, karena ada risiko nomor diblokir.
- OpenWA membutuhkan Node.js dan Chromium, sehingga memakan RAM cukup besar.
- Jangan buka port OpenWA ke publik. Cukup listen di localhost.

## Keamanan dan privasi

- Semua endpoint dilindungi API key (dibandingkan dengan constant-time compare).
- Jangan commit `.env`, `secrets.h`, atau file database.
- Nama, kelas, dan nomor HP orang tua adalah data pribadi. Gunakan data asli hanya setelah ada izin yang jelas dari pihak sekolah dan orang tua.
- Ganti API key jika pernah tertempel di chat, log, atau tempat umum.

## Status

Sudah jalan:
- [x] Endpoint absen + cek duplikat per hari
- [x] API key, rekap harian
- [x] Deploy ke Nest (systemd + domain HTTPS)
- [x] Sketch ESP32

Belum:
- [ ] Tes dengan RC522 dan kartu asli
- [ ] Notifikasi WhatsApp (OpenWA) terpasang dan teruji
- [ ] Perintah/endpoint untuk menambah dan mengedit data siswa (saat ini lewat database)
- [ ] Verifikasi sertifikat HTTPS di ESP32
