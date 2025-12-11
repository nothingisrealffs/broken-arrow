package main

import (
	"flag"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
)

var addr = flag.String("addr", ":8085", "listen address")
var root = flag.String("root", "/app", "root directory to serve")

func main() {
	flag.Parse()
	fi, err := os.Stat(*root)
	if err != nil || !fi.IsDir() {
		log.Fatalf("root %s not found or not a directory: %v", *root, err)
	}

	fs := http.FileServer(http.Dir(*root))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Build absolute path for the requested resource
		p := filepath.Join(*root, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			// If it's a file, force download and set a reasonable content-type
			if ctype := mime.TypeByExtension(filepath.Ext(p)); ctype != "" {
				w.Header().Set("Content-Type", ctype)
			} else {
				w.Header().Set("Content-Type", "application/octet-stream")
			}
			w.Header().Set("Content-Disposition", "attachment; filename=\""+filepath.Base(p)+"\"")
		}
		fs.ServeHTTP(w, r)
	})

	log.Printf("Serving %s on %s", *root, *addr)
	if err := http.ListenAndServe(*addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
