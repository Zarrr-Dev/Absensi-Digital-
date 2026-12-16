package main

import (
	"crypto/subtle"
	"net/http"
	"os"
)

func requireKey(next http.HandlerFunc) http.HandlerFunc {
	key := os.Getenv("API_KEY")
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-API-Key")
		if key == "" || subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
			writeJSON(w, 401, map[string]string{"error": "tidak diizinkan"})
			return
		}
		next(w, r)
	}
}
