package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
)

// URLMapping represents the JSON structure for URL mappings
type URLMapping struct {
	Paths map[string]string `json:"paths"`
}

func main() {
	// Test with default mapping
	defaultMapping := URLMapping{
		Paths: map[string]string{
			"/go-http":    "https://golang.org/pkg/net/http/",
			"/go-gophers": "https://github.com/shalakhin/gophericons/blob/master/preview.jpg",
		},
	}
	
	fmt.Println("Default mapping:")
	for short, long := range defaultMapping.Paths {
		fmt.Printf("  %s -> %s\n", short, long)
	}
	
	// Test reading from file
	data, err := ioutil.ReadFile("shorten_urls.json")
	if err != nil {
		log.Printf("Error reading file: %v", err)
		return
	}
	
	var fileMapping URLMapping
	err = json.Unmarshal(data, &fileMapping)
	if err != nil {
		log.Printf("Error parsing JSON: %v", err)
		return
	}
	
	fmt.Println("\nFile mapping:")
	for short, long := range fileMapping.Paths {
		fmt.Printf("  %s -> %s\n", short, long)
	}
}