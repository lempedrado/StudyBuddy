package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
)

// parse all templates in tmpl folder into a single *Template
var templates = template.Must(template.ParseGlob("tmpl/*.html"))

// renders templates of name [tmpl].html
func renderTemplate(w http.ResponseWriter, tmpl string, data any) {
	err := templates.ExecuteTemplate(w, tmpl+".html", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Sends a JSON encoding of payload to the server
func sendResponse(w http.ResponseWriter, statusCode int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(response)
}

// Sends an error Response to the server
func sendError(w http.ResponseWriter, statusCode int, err string) {
	error_message := map[string]string{"error": err}
	sendResponse(w, statusCode, error_message)
}

// Helper function for checking if a function returns an error
func CheckError(msg string, err error) {
	if err == nil {
		return
	}

	// if no error messege is passed, use default "Error: "
	if msg == "" {
		log.Panicf("Error: %v", err)
	}
	log.Panicf("%s: %v", msg, err)
}

func main() {
	app := App{}
	if err := app.Initialize(); err != nil {
		log.Fatal(err)
	}
	// start the server and listen for requests
	app.Run(":8080")
}
