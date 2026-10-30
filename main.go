package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
)

const serverPort = ":1400"

var homePageHtml = "templates/homePage.html"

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
		fmt.Println("Error parsing template:", err)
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
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte("Page Not Found\n<br><a href='/'><b>Go Home<b/><a/>"))
		fmt.Println("home page, incorrect path:", r.URL.Path)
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
		fmt.Println("Home page internal server error when rendering data:", err)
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
	fmt.Println("...Server running on: http://localhost" + serverPort + "/")
	err := http.ListenAndServe(serverPort, nil)
	if err != nil {
		fmt.Println("Server failed to start:", err)
		os.Exit(2)
	}
}

func main() {
	runServer()
}
