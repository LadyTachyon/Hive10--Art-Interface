package web

import (
	"html/template"
	"net/http"

	"interface/internals"
)

type PageData struct {
	Input		string
	Result		template.HTML
	Error		string
	Mode		string
	Recursive	bool
}

func SetupRoutes(mux *http.ServeMux) {
	fs := http.FileServer(http.Dir("web/styling"))
	mux.Handle("/styling/", http.StripPrefix("/styling/", fs))

	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/decoder", handleDecoder)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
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
		Input:		input,
		Mode:		mode,
		Recursive:	recursive,
	}

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		data.Error = err.Error()
		_ = tmpl.Execute(w, data)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	data.Result = template.HTML(output)
	_ = tmpl.Execute(w, data)
}