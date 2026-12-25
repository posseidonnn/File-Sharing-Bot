package main

import (
	"log"
	"net/http"
	"os"
)

// init starts a health endpoint when the platform sets PORT.
func init() {
	port := os.Getenv("PORT")
	if port == "" {
		return
	}
	go func() {
		ok := func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("OK")) }
		log.Println(http.ListenAndServe(":"+port, http.HandlerFunc(ok)))
	}()
}
