package main

import (
	"fmt"
	"net/http"
	"time"
)

// conntest.nintendowifi.net is the Switch's "am I online?" probe (plain HTTP, port 80).
// The emulator redirects it here along with every other Nintendo host, so answer it the
// way Nintendo does: HTTP 200 with the X-Organization: Nintendo header.
func startConnTest(port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		logf("HTTP", "Prueba de conexión: %s %s%s", r.Method, r.Host, r.URL.Path)
		w.Header().Set("X-Organization", "Nintendo")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<html><head><title>HTML Page</title></head><body bgcolor=\"#FFFFFF\">This is test.html page</body></html>")
	})
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			logf("AVISO", "No se pudo abrir el puerto %d para la prueba de conexión (%v). Normalmente no importa.", port, err)
		}
	}()
	logf("INFO", "Prueba de conexión HTTP en el puerto %d", port)
}
