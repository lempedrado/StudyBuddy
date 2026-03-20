package main

import (
	"net/http"

	//"github.com/go-chi/chi/v5"

	"studyBuddy/study"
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
	sets := app.sets

	renderTemplate(w, "practice", &sets)
}

// Handler for /learn
// Renders a list of all study sets that have not been started yet
func (app *App) learnHandler(w http.ResponseWriter, r *http.Request) {
	sets := app.sets

	renderTemplate(w, "learn", &sets)
}

// Handler for /learn/{id}
// Renders the template to learn a Study Set associated with the passed id
func (app *App) learnSetHandler(w http.ResponseWriter, r *http.Request) {
	// pass the data of the specified Study Set
	renderTemplate(w, "learnSet", nil)
}

// Handler for /learn/{set_id}/study
// Renders an item to begin studying a set
func (app *App) studyTermHandler(w http.ResponseWriter, r *http.Request) {

	var term study.Term

	renderTemplate(w, "learnTerm", &term)
}

// handler for /swagger.json
func (app *App) swaggerSpecHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(openAPISpec)
}

// handler for /swagger
func (app *App) swaggerUIHandler(w http.ResponseWriter, r *http.Request) {
	
	swaggerHTML := `<!DOCTYPE html>
<html>
<head>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({
      url: "/swagger.json",
      dom_id: '#swagger-ui'
    });
  </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(swaggerHTML))
}