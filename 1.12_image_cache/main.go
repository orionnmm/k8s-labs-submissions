package main

import (
	"image_serving/handlers"
	"image_serving/services"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "6969"
	}

	imageCache := services.NewImgCacheSvc("/app/data")
	imageHandler := handlers.NewImageHandler(imageCache)

	mux := http.NewServeMux()

	mux.Handle("/image", imageHandler)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Request: Host=%s Method=%s Path=%s",
			r.Host, r.Method, r.URL.Path)

		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		handlers.PageHander(w, r)
	})

	log.Printf("Server is running on :%s", port)

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
