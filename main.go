package main

import (
	"ascii_art_web/backend"
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
)

var Port = ":8080"

//go:embed templates
var templatesFs embed.FS

//go:embed frontend
var frontendFs embed.FS

func main() {
	// creating a multiplexer
	mux := http.NewServeMux()

	// static file server
	subFs, err := fs.Sub(frontendFs, "frontend")
	// checking for error while serving
	if err != nil {
		fmt.Println("sub file Err: ", err.Error())
	}

	fsHandler := http.FileServer(http.FS(subFs))
	mux.Handle("/frontend/", http.StripPrefix("/frontend/", fsHandler))

	//handling routes
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("POST /ascii-art", handleForm)
	mux.HandleFunc("POST /download", handleFileDownload)

	// serving
	fmt.Println("Serving on port 8080")

	// running server
	http.ListenAndServe(Port, mux)

}

// handling root route func
func handleRoot(w http.ResponseWriter, r *http.Request) {

	// handling Not found
	if r.URL.Path != "/" {
		serveNotFound(w)
		return
	}

	temp, err := template.ParseFS(templatesFs, "templates/index.html")

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// rendering the template
	temp.Execute(w, nil)
}

// handling form route func
func handleForm(w http.ResponseWriter, r *http.Request) {
	err := r.ParseForm()

	// error check
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// checking header signature
	// validating signature
	if r.Header.Get("Hx-Request") != "true" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	text := r.PostFormValue("text")
	banner := r.PostFormValue("banner")

	if text == "" || banner == "" {
		http.Error(w, "banner or text missing", http.StatusBadRequest)
		return
	}

	// handling ascii art
	var buf bytes.Buffer
	err = backend.InitAscii(text, banner, &buf) // calling the func

	// checking for error and ending the program
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "Something went wrong!", http.StatusInternalServerError)
		return
	}

	err = saveASCIIToFile(buf.String())

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// building the template
	htmlTemp := fmt.Sprintf(`<div class='term-disp'><pre data-text="%s" data-banner="%s">{{.}}</pre><i class='fa fa-clone'></i><i class='fa fa-trash'></i><i class='fa fa-download'></i></div>`, text, banner)
	templ, err := template.New("res").Parse(htmlTemp) // parsing the template

	// checking for error anf returning
	if err != nil {
		http.Error(w, "something went wrong!", http.StatusInternalServerError)
	}

	// rendering the template
	templ.Execute(w, buf.String())
}

// handling not found
func serveNotFound(w http.ResponseWriter) {
	data, err := templatesFs.ReadFile("templates/notfound.html")
	if err != nil {
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNotFound)
	w.Write(data)
}

func handleFileDownload(w http.ResponseWriter, r *http.Request) {

	text, banner := r.PostFormValue("text"), r.PostFormValue("banner")

	if text == "" || banner == "" {
		http.Error(w, "Couldn't find ascii text", http.StatusBadRequest)
		return
	}

	var ASCIIRes bytes.Buffer
	err := backend.InitAscii(text, banner, &ASCIIRes)

	if err != nil {
		fmt.Println("Error: ", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	fileName := func(text string) string {
		if len(text) > 10 {
			return text[:10]
		}
		return text
	}(text)

	attachStr := fmt.Sprintf("attachment; filename=\"%s.txt\"", fileName)
	w.Header().Set("Content-Disposition", attachStr)
	w.Header().Set(" Content-Type", "text/plain")

	w.Write(ASCIIRes.Bytes())
}

// handling saving file
func saveASCIIToFile(str string) error {
	// creating or overwriting if existing
	file, err := os.Create("result.txt")

	// error check for file creation
	if err != nil {
		return err
	}

	// deferring file close
	defer file.Close()

	// saving to file
	_, err = file.WriteString(str)

	// error check for file writing/saving
	if err != nil {
		return err
	}

	return nil
}
