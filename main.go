package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
)

var homePageHtml = "templates/index.html"

var tmplHomePage *template.Template

type stHomePageData struct {
	InputedText string
	ActiveStyle string
	AsciiResult string
}

// check a page template if parsed without error
func loadTemplate(path string) *template.Template {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		fmt.Println("Error parsing template: ", err)
		return nil
	}
	return tmpl
}

func handleHomePage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodGet {
		http.Error(w, "Methode not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		fmt.Println("home page, incorrect path: " + r.URL.Path)
		return
	}
	data := stHomePageData{
		InputedText: "",
		ActiveStyle: "standard",
		AsciiResult: "",
	}
	if r.Method == http.MethodPost {
		text := r.FormValue("textInput")
		style := r.FormValue("bannerStyle")
		data.InputedText = text
		data.ActiveStyle = style
		data.AsciiResult = AsciiArtWeb(text, style)
	}
	err := tmplHomePage.Execute(w, data)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Println("Home page internal server error when rendering data: ", err)
		return
	}
}

func runServer() {
	tmplHomePage = loadTemplate(homePageHtml)
	if tmplHomePage == nil {
		fmt.Println("Failed to run server, home page could not be loaded")
		os.Exit(1)
	}
	http.HandleFunc("/", handleHomePage)
	fmt.Println("...Server running on: http://localhost:1400/")
	err := http.ListenAndServe(":1400", nil)
	if err != nil {
		fmt.Println("Server failed to start: ", err)
	}
}

func main() {
	runServer()
}
