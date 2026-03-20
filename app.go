package main

import (
	"encoding/csv"
	_ "embed"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"studyBuddy/study"
)

type App struct {
	Router chi.Router
	termsMu sync.RWMutex
	terms map[int64]study.Term
	sets map[int64][]int64
}

//go:embed docs/openapi.json
var openAPISpec []byte

// Initialize necessary resources before serving webpage
func (app *App) Initialize() error {
	// maps Terms to a unique id
	app.terms = make(map[int64]study.Term)  // id -> Term
	// maps a slice of term ids to their associated set id
	app.sets = make(map[int64][]int64) // set_id -> []term_id
	// nextID to assign to the next term
	var nextID  int64 = 1

	// open the csv file
	file, err := os.Open("data/Vocabulary.csv")
	CheckError("Error while reading the file", err)

	// Close the file on return
	defer file.Close()

	// read the file
	reader := csv.NewReader(file)
	// entries is a 2D slice where each row is a slice representing a line in the file
	entries, err := reader.ReadAll()
	CheckError("Error reading file", err)

	// Read each line to populate the maps
	for _, line := range entries {
		// add sets to set map
		setID, err := strconv.ParseInt(line[0], 10, 64)
		CheckError("Error converting set number to int: ", err)

		term := study.Term{
            Id: nextID,
            Term: line[1],
            Kana_reading: line[1],
            Kanji_reading: line[2],
            Definition: line[3],
        }

		//lock the map while updating terms and sets
		app.termsMu.Lock()
		// add term to terms map
		app.terms[nextID] = term
		// add term to to its associated set
		app.sets[setID] = append(app.sets[setID], nextID)
		// increment the nextID
		nextID++

		// unlock the map
		app.termsMu.Unlock()
	}
	
	// create a new router and set up the routes
	app.Router = chi.NewRouter()
	//logs when requests made
	app.Router.Use(middleware.Logger)
	app.handleRoutes()
	return nil
}

// Run() starts the server and listens for incoming requests
func (app *App) Run(address string) {
	log.Fatal(http.ListenAndServe(address, app.Router))
}

// handleRoutes sets up the routes for the application
func (app *App) handleRoutes() {
	// App routes
	app.Router.Get("/", app.indexHandler)
	app.Router.Get("/dashboard", app.dashboardHandler)
	app.Router.Get("/practice", app.practiceHandler)
	app.Router.Get("/learn", app.learnHandler)

	app.Router.Get("/learn/{id}", app.learnSetHandler)
	app.Router.Get("/learn/{set_id}/{term_id}", app.studyTermHandler)

	// Swagger UI
	app.Router.Get("/swagger.json", app.swaggerSpecHandler)
	app.Router.Get("/swagger", app.swaggerUIHandler)
	app.Router.Get("/swagger/*", app.swaggerUIHandler)
}
