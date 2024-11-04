package main

import (
	"html/template"
	"log"
	"net/http"
)

//parse all templates into a single *Template
var templates = template.Must(template.ParseFiles("tmpl/index.html"))

type Page struct {
	Title string
	Body  []byte
}

//renders templates of name [tmpl].html
func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
    err := templates.ExecuteTemplate(w, tmpl + ".html", p)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

//Render the template for the index Page
func indexHandler(w http.ResponseWriter, r *http.Request) {
    renderTemplate(w, "index", &Page{Title: "index"})
}

func main() {
    //handle a visit to the landing page
	http.HandleFunc("/index", indexHandler)
    /* TODO
    //login page
    http.HandleFunc("/login", TODO)
    //main dashboard page
    http.HandleFunc("/dashboard", TODO)
    //profile page
    http.HandleFunc("/profile", TODO)
    //learning sets
    http.HandleFunc("/sets", TODO)
    //lesson page, filled with lessons from Vocabulary.csv
    http.HandleFunc("/lessons", TODO) */
	log.Fatal(http.ListenAndServe(":8080", nil))
}