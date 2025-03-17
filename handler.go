package main

import (
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

// Handler for /index
// Renders the login landing page
func (app *App) indexHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "index", nil)
}

// TODO
// Handler for /dashboard
// Renders the user dashboard after login
func (app *App) dashboardHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "dashboard", nil)
}

// Handler for /practice
// Renders a list of all study sets that have been started
func (app *App) practiceHandler(w http.ResponseWriter, r *http.Request) {
	// get all lessons and their id to create redirects
	rows := app.Query("SELECT id, title FROM sets WHERE created_by IS NULL;", "Error retrieving sets from database: ")
	// make a struct with just id and title
	type data struct {
		Id    int64
		Title string
	}
	var sets []data
	for rows.Next() {
		var d data
		// scan the results into the data struct
		err := rows.Scan(&d.Id, &d.Title)
		CheckError("Error scanning row: ", err)
		sets = append(sets, d)
	}
	renderTemplate(w, "practice", &sets)
}

// Handler for /learn
// Renders a list of all study sets that have not been started yet
func (app *App) learnHandler(w http.ResponseWriter, r *http.Request) {
	// get all lessons and their id to create redirects
	rows := app.Query("SELECT id, title FROM sets WHERE created_by IS NULL;", "Error retrieving sets from database: ")
	// make a struct with just id and title
	type data struct {
		Id    int64
		Title string
	}
	var sets []data
	for rows.Next() {
		var d data
		// scan the results into the data struct
		err := rows.Scan(&d.Id, &d.Title)
		CheckError("Error scanning row: ", err)
		sets = append(sets, d)
	}
	renderTemplate(w, "learn", &sets)
}

// Handler for /learn/{id}
// Renders the template to learn a Study Set associated with the passed id
func (app *App) learnSetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	// get all terms that are associated to the specified set_id passed and create a set
	rows := app.Query("SELECT t.*, st.set_id, s.title FROM terms t JOIN set_terms st ON t.id = st.term_id JOIN sets s ON st.set_id = s.id WHERE st.set_id = ?;", "Error retrieving terms from database: ", vars["id"])
	var term Term
	var terms []Term
	var set Set
	for rows.Next() {
		var rawTime string
		// scan the results into the Term struct
		err := rows.Scan(&term.Id, &term.Term, &term.Definition, &term.Kana_reading, &term.Kanji_reading, &term.Created_by, &rawTime, &set.Id, &set.Name)
		CheckError("Error scanning row: ", err)
		// parse the time
		term.Created_at, err = time.Parse(time.DateTime, rawTime)
		CheckError("Error parsing time created_at: ", err)

		terms = append(terms, term)
	}
	// query returned no results
	if term.Id == 0 {
		sendError(w, http.StatusNotFound, "Study Set Not Found")
		return
	}

	set.Terms = terms

	// pass the data of the specified Study Set
	renderTemplate(w, "learnSet", &set)
}

// Handler for /learn/{set_id}/study
// Renders an item to begin studying a set
func (app *App) studyTermHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	set_id := vars["set_id"]
	term_id := vars["term_id"]

	rows := app.Query("SELECT id, term, definition, kana_reading, kanji_reading, created_by FROM terms t JOIN set_terms st ON t.id = st.term_id WHERE st.set_id = ? AND st.term_id = ?;", "Error retrieving term from database: ", set_id, term_id)
	var term Term
	for rows.Next() {
		// scan the results into the Term struct
		err := rows.Scan(&term.Id, &term.Term, &term.Definition, &term.Kana_reading, &term.Kanji_reading, &term.Created_by)
		CheckError("Error scanning row: ", err)
	}
	// query returned no results
	if term.Id == 0 {
		sendError(w, http.StatusNotFound, "Study Term Not Found")
		return
	}

	renderTemplate(w, "learnTerm", &term)
}
