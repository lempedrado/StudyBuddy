package main

import (
	"encoding/csv"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

// parse all templates in tmpl folder into a single *Template
var templates = template.Must(template.ParseGlob("tmpl/*.html"))

// WaitGroup to manage goroutines
var wg sync.WaitGroup

type Page struct {
	Title string
	Body  []byte
}

// create built-in sets of terms from Vocabulary.csv
var StudySets = map[string]Set{}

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

// TODO
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "dashboard", &Page{Title: "dashboard"})
}

// Renders the template for the user to select which Study Set to practice
func practiceHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "practice", &StudySets)
}

// TODO
func learnHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "learn", &Page{Title: "learn"})
}

// Renders the template to learn a Study Set associated with the passed id
func learnSetHandler(w http.ResponseWriter, r *http.Request) {
	//get the id of the study set trying to be accessed
	vars := mux.Vars(r)
	id := vars["id"]

	//pass the data of the specified Study Set
	renderTemplate(w, "learnSet", StudySets[id])
}

// Helper function for checking if a function returns an error
func checkError(msg string, err error) {
	if err == nil {
		return
	}

	//if no error messege is passed, use default "Error: "
	if msg == "" {
		log.Fatalf("Error: %v", err)
	}
	log.Fatalf("%s: %v", msg, err)
}

// Helper function to create base study sets
func createSets() {
	// open the csv file
	file, err := os.Open("data/Vocabulary.csv")
	checkError("Error while reading the file", err)

	// Close the file on return
	defer file.Close()

	// read the file
	reader := csv.NewReader(file)
	// entries is a 2D slice where each row is a slice representing a line in the file
	entries, err := reader.ReadAll()
	checkError("Error reading file", err)

	var currentLesson = 1
	var terms []Term
	// Loop to iterate through the file
	for _, line := range entries {
		// convert the line's lesson value to an integer
		lesson, err := strconv.Atoi(line[0])
		checkError("Error converting lesson number", err)

		// when starting a new lesson
		if lesson != currentLesson {
			// create a Set with the current slice of Terms
			StudySets[strconv.Itoa(currentLesson)] = Set{Name: fmt.Sprintf("Lesson %d", currentLesson), ID: currentLesson, Terms: terms}

			// reset terms for the next lesson
			terms = nil

			// update the current lesson
			currentLesson = lesson
		}
		// append the current Term to the list of terms for this lesson
		terms = append(terms, Term{Item: line[1], Kanji: line[2], Definition: line[3]})
	}
	// release the wait group
	wg.Done()
}

func main() {
	wg.Add(1)
	go createSets()
	// Wait for study sets to be made before serving webpage
	wg.Wait()

	router := mux.NewRouter().StrictSlash(true)

	router.Handle("../../styles", http.StripPrefix("mymodule/styles/", http.FileServer(http.Dir("styles"))))
	router.HandleFunc("/", indexHandler)
	router.HandleFunc("/dashboard", dashboardHandler)
	router.HandleFunc("/practice", practiceHandler)
	router.HandleFunc("/learn", learnHandler)
	router.HandleFunc("/learn/{id}", learnSetHandler)
	log.Fatal(http.ListenAndServe(":8080", router))
}
