package main

import (
	"encoding/json"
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

	// 2. Handle Injection Mode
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

	// Home Route
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		items, _ := storage.List(r.Context())
		tagsMap := storage.GetTags(r.Context())
		
		importJson := true // To ensure encoding/json is imported at top
		_ = importJson
		
		tagsBytes, _ := json.Marshal(tagsMap)

		tmpl, err := template.ParseFiles(
			filepath.Join("web", "templates", "base.html"),
			filepath.Join("web", "templates", "dashboard.html"),
			filepath.Join("web", "templates", "partials", "grid.html"),
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			Items    []hub.MediaItem
			TagsJSON template.JS
		}{
			Items:    items,
			TagsJSON: template.JS(tagsBytes),
		}

		tmpl.ExecuteTemplate(w, "dashboard.html", data)
	})

	// Search Route (HTMX-aware)
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		items, _ := storage.Search(r.Context(), query)

		// We parse the partial grid template
		tmpl, err := template.ParseFiles(
			filepath.Join("web", "templates", "partials", "grid.html"),
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		data := struct {
			Items []hub.MediaItem
		}{
			Items: items,
		}

		// Important: We only execute the partial template, not the whole base.html
		tmpl.ExecuteTemplate(w, "grid.html", data)
	})

	const port = ":8080"
	log.Printf("Portfolio Hub starting on %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Critical server error: %v", err)
	}
}
