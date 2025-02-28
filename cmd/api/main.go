package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

// parse all templates in tmpl folder into a single *Template
var templates = template.Must(template.ParseGlob("tmpl/*.html"))

var db *sql.DB

type Page struct {
	Title string
	Body  []byte
}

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
	// get all lessons and their id to create redirects
	rows := Query("SELECT id, title FROM sets WHERE created_by IS NULL;", "Error retrieving sets from database: ")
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

func learnHandler(w http.ResponseWriter, r *http.Request) {
	// get all lessons and their id to create redirects
	rows := Query("SELECT id, title FROM sets WHERE created_by IS NULL;", "Error retrieving sets from database: ")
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

// Renders the template to learn a Study Set associated with the passed id
func learnSetHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)

	// get all terms that are associated to the specified set_id passed and create a set
	rows := Query("SELECT t.*, st.set_id, s.title FROM terms t JOIN set_terms st ON t.id = st.term_id JOIN sets s ON st.set_id = s.id WHERE st.set_id = ?;", "Error retrieving terms from database: ", vars["id"])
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
		http.NotFound(w, r)
		return
	}

	set.Terms = terms

	// pass the data of the specified Study Set
	renderTemplate(w, "learnSet", &set)
}

func learnTermHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	set_id := vars["set_id"]
	term_id := vars["term_id"]

	rows := Query("SELECT id, term, definition, kana_reading, kanji_reading, created_by FROM terms t JOIN set_terms st ON t.id = st.term_id WHERE st.set_id = ? AND st.term_id = ?;", "Error retrieving term from database: ", set_id, term_id)
	var term Term
	for rows.Next() {
		// scan the results into the Term struct
		err := rows.Scan(&term.Id, &term.Term, &term.Definition, &term.Kana_reading, &term.Kanji_reading, &term.Created_by)
		CheckError("Error scanning row: ", err)
	}
	// query returned no results
	if term.Id == 0 {
		http.NotFound(w, r)
		return
	}

	renderTemplate(w, "learnTerm", &term)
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

// Wrapper function for executing a query to the database that returns rows
func Query(query string, errorMsg string, args ...any) *sql.Rows {
	rows, err := db.Query(query, args...)

	if errorMsg == "" {
		CheckError("Error executing query: ", err)
	} else {
		CheckError(errorMsg, err)
	}

	return rows
}

func main() {
	// initialize database
	initialize()
	// close connection to the database when main returns
	defer db.Close()
	router := mux.NewRouter().StrictSlash(true)
	fs := http.FileServer(http.Dir("/Users/lemp/CodingPrograms/Go/StudyBuddy/styles"))

	router.Handle("/mymodule/styles/", http.StripPrefix("/mymodule/styles", fs))
	router.HandleFunc("/", indexHandler)
	router.HandleFunc("/dashboard", dashboardHandler)
	router.HandleFunc("/practice", practiceHandler)
	router.HandleFunc("/learn", learnHandler)
	router.HandleFunc("/learn/{id}", learnSetHandler)
	router.HandleFunc("/learn/{set_id}/{term_id}", learnTermHandler)
	log.Fatal(http.ListenAndServe(":8080", router))
}

// helper method to initialize necessary resources before serving webpage
func initialize() {
	// establish connection to the database
	connectionStr := fmt.Sprintf("%v:%v@tcp(127.0.0.1:3306)/%v", DBUser, DBPassword, DBName)
	conn, err := sql.Open("mysql", connectionStr)
	CheckError("Error connecting to the database: ", err)
	db = conn

	// ensure basic tables exist
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users ( 
		id BIGINT PRIMARY KEY AUTO_INCREMENT,
    	username VARCHAR(50) NOT NULL UNIQUE,
    	email VARCHAR(100) NOT NULL UNIQUE,
	    password_hash TEXT NOT NULL,
    	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`)
	CheckError("Error creating table 'users': ", err)

	// auto increment = 100 to reserve the first 100 entries for any current/future premade sets
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS sets (
		id BIGINT PRIMARY KEY AUTO_INCREMENT,
		title VARCHAR(100) NOT NULL,
		description TEXT,
		created_by BIGINT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    	FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
	) AUTO_INCREMENT = 100;`)
	CheckError("Error creating table 'sets': ", err)

	// auto increment = 5000 to reserve the first 5000 entries for any current/future premade terms
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS terms (
		id BIGINT PRIMARY KEY AUTO_INCREMENT,
		term VARCHAR(100) NOT NULL,
		definition TEXT NOT NULL,
		kana_reading VARCHAR(100) NOT NULL,
		kanji_reading VARCHAR(100),
		created_by BIGINT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
	) AUTO_INCREMENT = 5000;`)
	CheckError("Error creating table 'terms': ", err)

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS set_terms (
		set_id BIGINT NOT NULL,
		term_id BIGINT NOT NULL,
		PRIMARY KEY (set_id, term_id),
		FOREIGN KEY (set_id) REFERENCES sets(id) ON DELETE CASCADE,
		FOREIGN KEY (term_id) REFERENCES terms(id) ON DELETE CASCADE
	);`)
	CheckError("", err)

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

	var id = 1
	// Read each line to populate the database
	// INSERT IGNORE to avoid error if data already exists
	for _, line := range entries {
		// add sets to table
		set, err := strconv.Atoi(line[0])
		CheckError("Error converting set number to int: ", err)
		_, err = db.Exec("INSERT IGNORE INTO sets (id, title) VALUES (?, ?);", set, fmt.Sprintf("Lesson %s", line[0]))
		CheckError("Error inserting set into table: ", err)

		// add terms to table
		_, err = db.Exec("INSERT IGNORE INTO terms (id, term, definition, kana_reading, kanji_reading) VALUES (?, ?, ?, ?, ?);", id, line[1], line[3], line[1], line[2])
		CheckError("Error inserting term into table: ", err)

		// connect terms to their set
		_, err = db.Exec("INSERT IGNORE INTO set_terms VALUES (?, ?);", set, id)
		CheckError("Error inserting set_terms into table: ", err)
		id++
	}
}
