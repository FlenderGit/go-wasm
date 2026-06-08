package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const port = 8080

var allowedFiles = map[string]bool{
	"main.wasm":    true,
	"wasm_exec.js": true,
	"index.html":   true,
}

func isPathSafe(path string) bool {
	cleanPath := filepath.Clean(path)

	if allowedFiles[cleanPath] {
		return true
	}

	if strings.HasPrefix(cleanPath, "res/") || strings.HasPrefix(cleanPath, "res\\") {
		return true
	}

	return false
}

func safeFileServer(w http.ResponseWriter, r *http.Request) {
	requestPath := strings.TrimPrefix(r.URL.Path, "/")

	if requestPath == "" {
		requestPath = "index.html"
	}

	if !isPathSafe(requestPath) {
		http.Error(w, "403 Forbidden", http.StatusForbidden)
		log.Printf("Blocked access to: %s", requestPath)
		return
	}

	if _, err := os.Stat(requestPath); os.IsNotExist(err) {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		log.Printf("File not found: %s", requestPath)
		return
	}

	if strings.HasSuffix(requestPath, ".wasm") {
		w.Header().Set("Content-Type", "application/wasm")
	}

	log.Printf("Serving: %s", requestPath)
	http.ServeFile(w, r, requestPath)
}

func main() {
	http.HandleFunc("/", safeFileServer)

	addr := fmt.Sprintf(":%d", port)
	log.Printf("Server starting on http://localhost%s", addr)
	log.Printf("Allowed files: main.wasm, wasm_exec.js, index.html")
	log.Printf("Allowed folder: res/")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
