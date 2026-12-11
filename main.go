package main

import (
	"log"
	"net/http"
)

func main() {
	db, err := openDB("absensi.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var n int
	db.QueryRow(`SELECT COUNT(*) FROM siswa`).Scan(&n)
	if n == 0 {
		_, err = db.Exec(`INSERT INTO siswa (uid, nama, kelas, jurusan, no_hp) VALUES
			('TEST0001', 'Nazzar Ramadhan', 'XII', 'TKJ', '62851XXXXXXXX'),
			('TEST0002', 'Ahlun Najarudin', 'XII', 'TKJ', NULL),
			('TEST0003', 'Aditya Harun',    'XII', 'TKJ', NULL)`)
		if err != nil {
			log.Fatal(err)
		}
	}

		http.HandleFunc("/api/absen", requireKey(absenHandler(db)))
	log.Println("server jalan di :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}