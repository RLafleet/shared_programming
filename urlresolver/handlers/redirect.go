package handlers

import (
	"fmt"
	"net/http"
	"urlresolver/config"
)

func RedirectHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	
	fmt.Printf("Request: %s\n", path)

	targetURL, exists := config.Config.Paths[path]

	if exists {
		http.Redirect(w, r, targetURL, http.StatusMovedPermanently)
		fmt.Printf("Redirect: %s -> %s\n", path, targetURL)
	} else {
		http.Redirect(w, r, config.Fallback, http.StatusTemporaryRedirect)
		fmt.Printf("Fallback: %s -> %s\n", path, config.Fallback)
	}
}