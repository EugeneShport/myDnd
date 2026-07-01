package handlers

import (
	"html/template"
	"net/http"
)

var templates *template.Template

func InitTemplates() {
	var err error
	templates, err = template.ParseFiles(
		"./apps/master/web/templates/index.html",
		"./apps/master/web/templates/login.html",
		"./apps/master/web/templates/admin.html",
		"./apps/master/web/templates/mobs.html",
		"./apps/master/web/templates/encounters.html",
		"./apps/master/web/templates/battle.html",
		"./apps/master/web/templates/stories.html",
		"./apps/master/web/templates/story-view.html",
		"./apps/master/web/templates/narrative.html",
	)
	if err != nil {
		panic(err)
	}
}

func HandleIndex(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("X-Username")
	role := r.Header.Get("X-Role")

	if role != "admin" {
		http.Redirect(w, r, "/players", http.StatusSeeOther)
		return
	}

	data := struct {
		Username string
		IsAdmin  bool
	}{
		Username: username,
		IsAdmin:  true,
	}
	templates.ExecuteTemplate(w, "index.html", data)
}

func HandleLoginPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "login.html", nil)
}

func HandleAdminPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "admin.html", nil)
}

func HandleMobsPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "mobs.html", nil)
}

func HandleEncountersPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "encounters.html", nil)
}

func HandleBattlePage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "battle.html", nil)
}

func HandleStoriesPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "stories.html", nil)
}

func HandleStoryViewPage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "story-view.html", nil)
}

func HandleNarrativePage(w http.ResponseWriter, r *http.Request) {
	templates.ExecuteTemplate(w, "narrative.html", nil)
}
