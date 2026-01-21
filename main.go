package main

import (
	"log"
	"net/http"

	"remoteEndPoint/internal/system"
)

func main() {
	http.HandleFunc("/shutdown", handler)

	log.Println("Server running on :4080")
	log.Fatal(http.ListenAndServe(":4080", nil))
}

func handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method no allowed", http.StatusMethodNotAllowed)
		return
	}

	err := system.Shutdown()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("PC akan dimatikan"))
}
