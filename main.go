package main
import (
	"fmt"
	"net/http"
	"html/template"
)

 type Person struct{
	Name string
	Job  string
}

func handler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Error loading page", http.StatusInternalServerError)
		return
	}
	
	if r.Method == "POST" {
		name := r.FormValue("myname")
		job := r.FormValue("myjob")

		data := Person{
			Name: name,
			Job:  job,
		}

		tmpl.Execute(w, data)
	} else {
		tmpl.Execute(w, nil)
	}
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Starting server on :8080")
	http.ListenAndServe(":8080", nil)

}