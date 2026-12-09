package handlers

import (
	"html/template"
	"image_serving/services"
	"log"
	"net/http"
)

type PageData struct {
	Title string
}

type ImageHandler struct {
	CacheSvc *services.ImageCacheSvc
}

func NewImageHandler(cache *services.ImageCacheSvc) *ImageHandler {
	return &ImageHandler{
		CacheSvc: cache,
	}
}

func PageHander(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmpl, err := template.ParseFiles("templates/landing_page.html")
	if err != nil {
		http.Error(w, "Could not load template", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Title: "Image Cache Exercie",
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Err render template: %v\n", err)
	}
}

func (h *ImageHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	image, err := h.CacheSvc.GetImg()
	if err != nil {
		http.Error(w, "Unable to load image", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(image)
}
