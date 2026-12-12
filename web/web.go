// Package web provides HTTP handles, routing, and template rendering
// for the Art Decoder browser interface
package web

import (
	"html/template"
	"net/http"

	"interface/internals"
)

// PageData holds the input, mode options, decoded/encoded output, and error
// state passed into the HTML template when rendering the interface.
type PageData struct {
	Input     string
	Result    template.HTML
	Error     string
	Mode      string
	Recursive bool
}

// SetupRoutes attaches the "/" and "/decoder" handlers to the default HTTP mux.
func SetupRoutes(mux *http.ServeMux) {
	// Strip the /styling/ prefix so requests map directly to files under web/styling
	fs := http.FileServer(http.Dir("web/styling"))
	mux.Handle("/styling/", http.StripPrefix("/styling/", fs))

	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/decoder", handleDecoder)
}

// handleIndex serves the main web interface on GET / with status 200 OK
func handleIndex(w http.ResponseWriter, r *http.Request) {
	// ServeMux matches subtrees for "/", so reject non-root paths explicitly.
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tmpl, err := template.ParseFiles("web/template/index.html")
	if err != nil {
		http.Error(w, "Internal server Error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, PageData{Mode: "decode"})
}

// handleDecoder processes for submissions on POST /decoder, returning status
// 202 Accepted for valid operations or 400 Bad Requestt on malformed input.
func handleDecoder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	input := r.FormValue("encoded_text")
	mode := r.FormValue("mode")

	recursive := r.FormValue("recursive") == "true"

	var output string
	var err error

	if mode == "encode" {
		if recursive {
			output, err = internals.RecursiveEncode(input)
		} else {
			output, err = internals.Encode(input)
		}
	} else {
		if recursive {
			output, err = internals.RecursiveDecode(input)
		} else {
			output, err = internals.Decode(input)
		}
	}

	tmpl, errParse := template.ParseFiles("web/template/index.html")
	if errParse != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Input:     input,
		Mode:      mode,
		Recursive: recursive,
	}

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		data.Error = err.Error()
		_ = tmpl.Execute(w, data)
		return
	}

	// Return 202 accepted to match the endpoint specification for valid requests.
	w.WriteHeader(http.StatusAccepted)
	data.Result = template.HTML(output)
	_ = tmpl.Execute(w, data)
}
