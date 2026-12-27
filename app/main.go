package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

//go:embed static
var staticFiles embed.FS

var requests, errorsTotal atomic.Int64

func main() {
	static, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/", http.FileServer(http.FS(static)))

	// cek app masih hidup
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	// sengaja bikin error
	http.HandleFunc("/error", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		errorsTotal.Add(1)
		log.Println("ERROR: simulasi gagal konek database")
		http.Error(w, "rusak", http.StatusInternalServerError)
	})
	// sengaja bikin lemot
	http.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		time.Sleep(3 * time.Second)
		log.Println("WARN: request lambat 3s")
		fmt.Fprintln(w, "selesai, tapi lemot")
	})
	// dibaca Prometheus
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "# TYPE app_requests_total counter\napp_requests_total %d\n", requests.Load())
		fmt.Fprintf(w, "# TYPE app_errors_total counter\napp_errors_total %d\n", errorsTotal.Load())
	})

	log.Println("jalan di :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}