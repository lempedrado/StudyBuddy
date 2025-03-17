package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

type App struct {
	Router *mux.Router
	DB     *sql.DB
}

// Initialize necessary resources before serving webpage
func (app *App) Initialize() error {
	connectionString := fmt.Sprintf("%v:%v@tcp(127.0.0.1:3306)/%v", DBUser, DBPassword, DBName)
	var err error
	app.DB, err = sql.Open("mysql", connectionString)
	CheckError("Error connecting to the database: ", err)

	// ensure basic tables exist
	_, err = app.DB.Exec(`CREATE TABLE IF NOT EXISTS users ( 
		id BIGINT PRIMARY KEY AUTO_INCREMENT,
    	username VARCHAR(50) NOT NULL UNIQUE,
    	email VARCHAR(100) NOT NULL UNIQUE,
	    password_hash TEXT NOT NULL,
    	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`)
	CheckError("Error creating table 'users': ", err)

	// auto increment = 100 to reserve the first 100 entries for any current/future premade sets
	_, err = app.DB.Exec(`CREATE TABLE IF NOT EXISTS sets (
		id BIGINT PRIMARY KEY AUTO_INCREMENT,
		title VARCHAR(100) NOT NULL,
		description TEXT,
		created_by BIGINT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    	FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
	) AUTO_INCREMENT = 100;`)
	CheckError("Error creating table 'sets': ", err)

	// auto increment = 5000 to reserve the first 5000 entries for any current/future premade terms
	_, err = app.DB.Exec(`CREATE TABLE IF NOT EXISTS terms (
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

	_, err = app.DB.Exec(`CREATE TABLE IF NOT EXISTS set_terms (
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
		_, err = app.DB.Exec("INSERT IGNORE INTO sets (id, title) VALUES (?, ?);", set, fmt.Sprintf("Lesson %s", line[0]))
		CheckError("Error inserting set into table: ", err)

		// add terms to table
		_, err = app.DB.Exec("INSERT IGNORE INTO terms (id, term, definition, kana_reading, kanji_reading) VALUES (?, ?, ?, ?, ?);", id, line[1], line[3], line[1], line[2])
		CheckError("Error inserting term into table: ", err)

		// connect terms to their set
		_, err = app.DB.Exec("INSERT IGNORE INTO set_terms VALUES (?, ?);", set, id)
		CheckError("Error inserting set_terms into table: ", err)
		id++
	}

	app.Router = mux.NewRouter().StrictSlash(true)
	app.handleRoutes()
	return nil
}

func (app *App) Run(address string) {
	defer app.DB.Close()
	log.Fatal(http.ListenAndServe(address, app.Router))
}

// Wrapper function for executing a query to the database that returns rows
func (app *App) Query(query string, errorMsg string, args ...any) *sql.Rows {
	rows, err := app.DB.Query(query, args...)

	if errorMsg == "" {
		CheckError("Error executing query: ", err)
	} else {
		CheckError(errorMsg, err)
	}

	return rows
}

func (app *App) handleRoutes() {
	app.Router.HandleFunc("/", app.indexHandler)
	app.Router.HandleFunc("/dashboard", app.dashboardHandler)
	app.Router.HandleFunc("/practice", app.practiceHandler)
	app.Router.HandleFunc("/learn", app.learnHandler)
	app.Router.HandleFunc("/learn/{id}", app.learnSetHandler)
	app.Router.HandleFunc("/learn/{set_id}/{term_id}", app.studyTermHandler)
}
