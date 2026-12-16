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

// Project struct for work page with projects with links
type Project struct {
	Title      string
	WebsiteURL string
	SourceURL  string
}

// Resource struct for resources with names and links
type Resource struct {
	Title     string
	SourceURL string
}

// Define the data that will be used
type Data struct {
	Title     string
	Pages     []Page
	Projects  []Project
	Resources []Resource
}

// Define all pages using the Page struct
var pages = []Page{
	{Title: "Home", URL: "/", File: "home.tmpl"},
	{Title: "About", URL: "/about", File: "about.tmpl"},
	{Title: "Work", URL: "/work", File: "work.tmpl"},
	{Title: "Contact", URL: "/contact", File: "contact.tmpl"},
	{Title: "Resources", URL: "/resources", File: "resources.tmpl"},
	{Title: "Opinion AI", URL: "/opinion-ai", File: "opinion-ai.tmpl"},
}

// Define all projects in slice
var projects = []Project{
	{
		Title:      "Chatsy (Marketing page prototype)",
		WebsiteURL: "https://next-js-15-chatsy.vercel.app/",
		SourceURL:  "https://github.com/ijvadeli/NextJS15-Chatsy",
	},
	{
		Title:      "Kivo (Note taking app)",
		WebsiteURL: "https://github.com/ijvadeli/Kivo",
	},
	{
		Title:      "GitHub user activity tool",
		WebsiteURL: "https://github.com/ijvadeli/github-user-activity",
	},
}

// Define all resources in slice
var resources = []Resource{
	{
		Title:     "Linux Dotfiles",
		SourceURL: "https://github.com/ijvadeli/dotfiles-idh",
	},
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

	// Create data from data struct
	data := Data{
		Title:     page.Title,
		Pages:     pages,
		Projects:  projects,
		Resources: resources,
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
