package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

var httpClient = &http.Client{Timeout: 10 * time.Second}

func kirimPesan(noHP, teks string) error {
	base := os.Getenv("OPENWA_URL")
	if base == "" {
		log.Printf("[NOTIF] ke %s: %s", noHP, teks)
		return nil
	}
	body, _ := json.Marshal(map[string]any{
		"args": map[string]string{"to": noHP + "@c.us", "content": teks},
	})
	req, err := http.NewRequest("POST", base+"/sendText", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if k := os.Getenv("OPENWA_KEY"); k != "" {
		req.Header.Set("api_key", k)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("openwa balas status %d", resp.StatusCode)
	}
	return nil
}

func notifOrtu(nama, kelas, jurusan, noHP, jam string) {
	if noHP == "" {
		return
	}
	teks := fmt.Sprintf("Ananda %s kelas %s %s telah hadir pukul %s WIB.", nama, kelas, jurusan, jam)
	if err := kirimPesan(noHP, teks); err != nil {
		log.Printf("notif gagal: %v", err)
	}
}
