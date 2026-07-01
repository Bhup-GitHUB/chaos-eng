package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	host, err := os.Hostname()
	if err != nil {
		host = "unknown"
	}

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello from %s\n", host)
	})

	addr := ":8080"
	log.Printf("webapp up on %s (pod %s)", addr, host)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
