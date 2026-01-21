package main

import (
	"files-cemetery/internal/config"
	httpapi "files-cemetery/internal/http"
	"files-cemetery/internal/http/handlers"
	"log"
	"net/http"
)

func main() {
	conf := config.Load()

	h := handlers.Handlers{
		StorageDir:    conf.StorageDir,
		MaxUploadSize: conf.MaxUploadSize,
	}

	handler := httpapi.NewRouter(h)

	log.Printf("Listening on %s", conf.Address)
	if err := http.ListenAndServe(conf.Address, handler); err != nil {
		log.Fatal(err)
	}
}
