package main

import (
	"encoding/csv"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
)

// parse all templates in tmpl folder into a single *Template
var templates = template.Must(template.ParseGlob("tmpl/*.html"))

type Page struct {
	Title string
	Body  []byte
}

// create built-in sets of terms from Vocabulary.csv
var StudySets = []Set{}

// renders templates of name [tmpl].html
func renderTemplate(w http.ResponseWriter, tmpl string, data any) {
	err := templates.ExecuteTemplate(w, tmpl+".html", data)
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
	renderTemplate(w, "practice", &StudySets)
}

func learnHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "learn", &Page{Title: "learn"})
}

// helper function to create base study sets
func createSets(s *[]Set) {
	// open the csv file
	file, err := os.Open("data/Vocabulary.csv")

	// Checks for the error
	if err != nil {
		log.Fatal("Error while reading the file: ", err)
	}

	// Close the file on return
	defer file.Close()

	reader := csv.NewReader(file)
	entries, err := reader.ReadAll()

	// Checks for the error
	if err != nil {
		log.Fatal("Error reading file: ", err)
	}

	var currentLesson = 1
	var terms = []Term{}
	// Loop to iterate through the file
	for _, entry := range entries {
		//convert the entry's lesson to an integer
		lesson, err := strconv.Atoi(entry[0])
		//fmt.Println(entry)
		if err != nil {
			log.Fatal("Error converting lesson number: ", err)
		}

		// when starting a new lesson
		if lesson != currentLesson {
			//create a Set with the current slice of Terms
			*s = append(*s, Set{Name: fmt.Sprintf("Lesson %d", currentLesson), Terms: terms})

			//reset terms for the next lesson
			terms = nil

			//update the current lesson
			currentLesson = lesson
		}
		terms = append(terms, Term{Item: entry[1], Kanji: entry[2], Definition: entry[3]})
	}
}

func main() {
	createSets(&StudySets)

	http.Handle("../../styles", http.StripPrefix("/styles/", http.FileServer(http.Dir("styles"))))
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/dashboard", dashboardHandler)
	http.HandleFunc("/practice", practiceHandler)
	http.HandleFunc("/learn", learnHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
