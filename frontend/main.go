package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	// Get the current working directory
	currentDir, err := os.Getwd()
	if err != nil {
		log.Fatal("Error getting current directory:", err)
	}

	// Create a file server for the frontend directory
	fs := http.FileServer(http.Dir(currentDir))

	// Log the directory being served
	log.Println("Serving files from directory:", currentDir)

	// Handle all routes by serving the static files
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Request for:", r.URL.Path)
		
		// If the path is just "/", serve the main screen
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			log.Println("Serving pantalla_principal.html")
			http.ServeFile(w, r, filepath.Join(currentDir, "screens", "pantalla_principal.html"))
			return
		}

		// Resolve the requested path to prevent directory traversal
		var path string
		if r.URL.Path[0] == '/' {
			path = filepath.Join(currentDir, r.URL.Path[1:]) // Remove leading slash
		} else {
			path = filepath.Join(currentDir, r.URL.Path)
		}
		log.Println("Looking for file:", path)

		// Check if the requested file exists
		if _, err := os.Stat(path); os.IsNotExist(err) {
			// Check if it's in the screens subdirectory
			screenPath := filepath.Join(currentDir, "screens", r.URL.Path)
			if _, err := os.Stat(screenPath); !os.IsNotExist(err) {
				// File exists in screens directory
				log.Println("Serving file from screens directory:", screenPath)
				http.ServeFile(w, r, screenPath)
			} else {
				// If the file doesn't exist anywhere, serve pantalla_principal.html as fallback
				log.Println("File does not exist, serving pantalla_principal.html as fallback")
				http.ServeFile(w, r, filepath.Join(currentDir, "screens", "pantalla_principal.html"))
			}
		} else {
			// Otherwise, serve the requested file
			log.Println("Serving file:", path)
			fs.ServeHTTP(w, r)
		}
	})

	log.Println("Servidor frontend escuchando en http://localhost:8030")
	log.Fatal(http.ListenAndServe(":8030", nil))
}