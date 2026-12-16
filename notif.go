package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

func notifOrtu(nama, kelas, jurusan, noHP, jam, jenis string) {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("OPENWA_URL")), "/")
	session := strings.TrimSpace(os.Getenv("OPENWA_SESSION"))
	apiKey := strings.TrimSpace(os.Getenv("OPENWA_KEY"))
	noHP = strings.TrimSpace(noHP)

	if noHP == "" {
		log.Printf("[NOTIF] %s tidak punya nomor HP wali", nama)
		return
	}
	if baseURL == "" || session == "" {
		log.Printf("[NOTIF] OPENWA_URL/OPENWA_SESSION belum diatur, skip kirim ke %s (%s)", nama, samarkan(noHP))
		return
	}

	var pesan string
	if jenis == "pulang" {
		pesan = fmt.Sprintf("Ananda %s kelas %s %s telah pulang dari sekolah pukul %s WIB.", nama, kelas, jurusan, jam)
	} else {
		pesan = fmt.Sprintf("Ananda %s kelas %s %s telah hadir di sekolah pukul %s WIB.", nama, kelas, jurusan, jam)
	}

	payload, err := json.Marshal(map[string]string{
		"chatId": noHP + "@c.us",
		"text":   pesan,
	})
	if err != nil {
		log.Printf("[NOTIF] gagal encode JSON: %v", err)
		return
	}

	url := fmt.Sprintf("%s/api/sessions/%s/messages/send-text", baseURL, session)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		log.Printf("[NOTIF] gagal buat request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[NOTIF] gagal kirim WA ke %s (%s): %v", nama, samarkan(noHP), err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		log.Printf("[NOTIF] OpenWA balas status %d untuk %s (%s)", resp.StatusCode, nama, samarkan(noHP))
		return
	}
	log.Printf("[NOTIF] terkirim (%s) ke %s (%s)", jenis, nama, samarkan(noHP))
}

func samarkan(s string) string {
if len(s) <= 4 {
return "****"
}
return strings.Repeat("*", len(s)-4) + s[len(s)-4:]
}
