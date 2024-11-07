package main

import (
	"html/template"
	"log"
	"net/http"
)

// parse all templates in tmpl folder into a single *Template
var templates = template.Must(template.ParseGlob("tmpl/*.html"))

type Page struct {
	Title string
	Body  []byte
}

// renders templates of name [tmpl].html
func renderTemplate(w http.ResponseWriter, tmpl string, p *Page) {
	err := templates.ExecuteTemplate(w, tmpl+".html", p)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Render the template for the index Page
func indexHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "index", &Page{Title: "index"})
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "dashboard", &Page{Title: "dashboard"})
}

func practiceHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "practice", &Page{Title: "practice"})
}

func learnHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "learn", &Page{Title: "learn"})
}

func main() {
	http.Handle("../../styles", http.StripPrefix("/styles/", http.FileServer(http.Dir("styles"))))
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/dashboard", dashboardHandler)
	http.HandleFunc("/practice", practiceHandler)
	http.HandleFunc("/learn", learnHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
