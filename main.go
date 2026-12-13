package main

import (
	"html/template"
	"log"
	"net/http"
)

// Define a struct with the page contents
type Page struct {
	Title string
	URL   string
	File  string
}

// Define the data that will be used
type Data struct {
	Title string
	Pages []Page
}

// Define all pages using the Page struct
var pages = []Page{
	{Title: "Home", URL: "/", File: "home.tmpl"},
	{Title: "Contact", URL: "/contact", File: "contact.tmpl"},
	{Title: "Opinion AI", URL: "/opinion-ai", File: "opinion-ai.tmpl"},
}

// Function to render pages using the Page struct
func renderPage(w http.ResponseWriter, page Page) {
	// Parse needed files that will be used on the site
	tmpl, err := template.ParseFiles(
		"templates/layout.tmpl",
		"templates/pages/"+page.File,
	)

	// Give error when page doesn't exist
	if err != nil {
		http.Error(w, "Template error", 500)
		log.Println(err)
		return
	}

	// Parse all component templates
	tmpl, err = tmpl.ParseGlob("templates/components/*.tmpl")

	if err != nil {
		http.Error(w, "Component template error", 500)
		log.Println(err)
		return
	}

	// Create data from data struct that uses the page struct
	data := Data{
		Title: page.Title,
		Pages: pages,
	}

	// Error handling
	err = tmpl.ExecuteTemplate(w, "layout", data)

	if err != nil {
		log.Println(err)
	}
}

func main() {
	// Loop that goes through all pages in the pages slice
	for _, page := range pages {
		p := page

		// HandleFunc for each page
		http.HandleFunc(p.URL, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != p.URL {
				http.NotFound(w, r)
				return
			}

			renderPage(w, p)
		})
	}

	// Handle the content from static directory
	http.Handle("/static/", http.StripPrefix(
		"/static", http.FileServer(http.Dir("static")),
	))

	// Where server is running
	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
