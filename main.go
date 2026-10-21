package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type pageData struct {
	AsciiResult string
	InputedText string
	ActiveStyle string
}

var homePageTemplate = "templates/index.html"

func runServer() {
	tmpl, err := template.ParseFiles(homePageTemplate)
	if err != nil {
		fmt.Println("failed to load teplate at startup: ", err)
		return
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl, _ = template.ParseFiles(homePageTemplate)
		data := pageData{
			AsciiResult: "",
			InputedText: "",
			ActiveStyle: "standard",
		}
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodPost {
			text := r.FormValue("textInput")
			style := r.FormValue("bannerStyle")
			data.AsciiResult = AsciiArtWeb(text, style)
			data.InputedText = text
			data.ActiveStyle = style
		}
		err = tmpl.Execute(w, data)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Println("Internal server error while redering data: ", err)
			return
		}
	})
	fmt.Println("... server running on http://localhost:1400")
	ListenAndServeErr := http.ListenAndServe(":1400", nil)
	if ListenAndServeErr != nil {
		fmt.Println("error: ", ListenAndServeErr)
		return
	}
}
func main() {
	runServer()
}
