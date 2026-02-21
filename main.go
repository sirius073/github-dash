package main

import (
	"fmt"
	"github-dash/github"
	"html/template"
	"log"
	"net/http"
	"sort"
)

type PageData struct {
	User      *github.User
	Repos     []github.Repo
	Languages []string
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		client := github.NewClient()

		username := r.URL.Query().Get("user")
		if username == "" {
			username = "torvalds"
		}

		user, err := client.GetUser(username)
		if err != nil {
			fmt.Println("Error fetching user:", err)
			tmpl, _ := template.ParseFiles("templates/error.html")
			tmpl.Execute(w, struct{ Username string }{Username: username})
			return
		}

		repos, err := client.GetRepos(username)
		if err != nil {
			fmt.Println("Error fetching repos:", err)
			return
		}

		fmt.Println("User fetched successfully:", user.Login, "Repos:", len(repos))

		langs := make(map[string]int)

		for _, r := range repos {
			if r.Language != "" {
				langs[r.Language]++
			}
		}

		keys := make([]string, 0, len(langs))

		for lang := range langs {
			keys = append(keys, lang)
		}

		sort.Strings(keys)

		data := PageData{
			User:      user,
			Repos:     repos,
			Languages: keys,
		}

		tmpl, err := template.ParseFiles("templates/profile.html")

		if err != nil {
			fmt.Fprintln(w, "Template error:", err)
			return
		}
		tmpl.Execute(w, data)
	})
	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
