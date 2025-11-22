package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
)

// URLMapping represents the JSON structure for URL mappings
type URLMapping struct {
	Paths map[string]string `json:"paths"`
}

var (
	filePath = flag.String("f", "", "Path to JSON file with URL mappings")
)

func main() {
	flag.Parse()

	// Default URL mapping
	urlMapping := URLMapping{
		Paths: map[string]string{
			"/go-http":    "https://golang.org/pkg/net/http/",
			"/go-gophers": "https://github.com/shalakhin/gophericons/blob/master/preview.jpg",
		},
	}

	// If file path is provided, read from file
	if *filePath != "" {
		data, err := ioutil.ReadFile(*filePath)
		if err != nil {
			log.Printf("Error reading file: %v, using default mappings", err)
		} else {
			err = json.Unmarshal(data, &urlMapping)
			if err != nil {
				log.Printf("Error parsing JSON: %v, using default mappings", err)
			} else {
				log.Println("Successfully loaded URL mappings from file")
			}
		}
	}

	// Set up HTTP handlers for each path
	for shortURL, longURL := range urlMapping.Paths {
		// Capture values for closure
		short := shortURL
		long := longURL
		http.HandleFunc(short, func(w http.ResponseWriter, r *http.Request) {
			log.Printf("Redirecting %s to %s", short, long)
			http.Redirect(w, r, long, http.StatusFound)
		})
	}

	// Fallback handler for undefined paths
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check if the requested path exists in our mappings
		if longURL, exists := urlMapping.Paths[r.URL.Path]; exists {
			log.Printf("Redirecting %s to %s", r.URL.Path, longURL)
			http.Redirect(w, r, longURL, http.StatusFound)
			return
		}
		
		// Default fallback response
		w.WriteHeader(http.StatusNotFound)
		log.Printf("Short URL not found: %s", r.URL.Path)
		fmt.Fprintf(w, "Short URL not found: %s\n\nAvailable URLs:\n", r.URL.Path)
		
		// List available URLs
		for shortURL := range urlMapping.Paths {
			fmt.Fprintf(w, "  http://localhost:8080%s\n", shortURL)
		}
	})

	fmt.Println("URL Resolver Server starting on :8080")
	fmt.Println("Available short URLs:")
	for shortURL := range urlMapping.Paths {
		fmt.Printf("  http://localhost:8080%s\n", shortURL)
	}
	fmt.Println("\nTo use with a custom file:")
	fmt.Println("  urlresolver -f path/to/your/file.json")
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}