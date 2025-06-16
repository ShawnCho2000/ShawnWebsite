package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"github.com/shawncho/workspace-hub/internal/hub"
)

func main() {
	// 1. Define Command-Line Flags
	injectMode := flag.Bool("inject", false, "Run in metadata injection mode")
	filePath := flag.String("file", "", "The photo file to update")
	model := flag.String("model", "", "The camera model to set")
	iso := flag.String("iso", "", "The ISO speed to set")
	fstop := flag.String("fstop", "", "The F-Stop (e.g. 6.3)")
	exposure := flag.String("exposure", "", "The Shutter Speed (e.g. 1/320)")

	flag.Parse()

	// 2. Handle Injection Mode (Centralized Registry)
	if *injectMode {
		if *filePath == "" {
			log.Fatal("Usage error: You must provide a file path using --file")
		}

		filename := filepath.Base(*filePath)
		meta := make(map[string]string)
		if *model != "" {
			meta["Model"] = *model
		}
		if *iso != "" {
			meta["ISO"] = *iso
		}
		if *fstop != "" {
			meta["F_Stop"] = *fstop
		}
		if *exposure != "" {
			meta["Exposure"] = *exposure
		}

		log.Printf("ADMIN: Updating centralized registry for %s...", filename)
		err := hub.UpdateRegistry("assets", filename, meta)
		if err != nil {
			log.Fatalf("Registry update failed: %v", err)
		}

		log.Println("SUCCESS: Metadata saved to assets/metadata.json.")
		return
	}

	// 3. Normal Server Mode
	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	assetFs := http.FileServer(http.Dir("assets"))
	mux.Handle("/assets/", http.StripPrefix("/assets/", assetFs))

	storage := hub.NewLocalMediaStorage("assets")

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		items, err := storage.List(r.Context())
		if err != nil {
			log.Printf("Storage error: %v", err)
			http.Error(w, "Failed to scan assets", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles(
			filepath.Join("web", "templates", "base.html"),
			filepath.Join("web", "templates", "dashboard.html"),
		)
		if err != nil {
			log.Printf("Template error: %v", err)
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		data := struct {
			Items []hub.MediaItem
		}{
			Items: items,
		}

		if err := tmpl.ExecuteTemplate(w, "dashboard.html", data); err != nil {
			log.Printf("Execution error: %v", err)
		}
	})

	const port = ":8080"
	log.Printf("Portfolio Hub starting on %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Critical server error: %v", err)
	}
}
