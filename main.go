package main

import (
	"crypto/tls"
	"log"
	"net/http"
)

func main() {
	server := &http.Server{
		Addr: ":8443",
		TLSConfig: &tls.Config{
			CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256},
		},
	}
	log.Fatal(server.ListenAndServeTLS("cert.pem", "key.pem"))
}
