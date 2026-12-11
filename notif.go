package main

import (
	"fmt"
	"log"
)

// kirimPesan: sementara cuma log. Nanti diganti panggilan HTTP ke OpenWA.
func kirimPesan(noHP, teks string) error {
	log.Printf("[NOTIF] ke %s: %s", noHP, teks)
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