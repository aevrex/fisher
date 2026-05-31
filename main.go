package main

import (
	"html/template"
	"net/http"
)

var templates = template.Must(
	template.ParseGlob("templates/*.html"),
)

func init() {
	template.Must(
		templates.ParseGlob("templates/partials/*.html"),
	)
}

func home(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "layout.html", nil)
}

func hello(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
			"Message": "Hello from Go + HTMX",
			"Message 2": "This is a second message",
		}
	
	templates.ExecuteTemplate(w, "hello.html", data)
}

func weather(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "weather.html", nil)
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/hello", hello)
	http.HandleFunc("/weather", weather)

	http.ListenAndServe(":8080", nil)
}