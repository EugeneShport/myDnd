package handlers

import (
	"html/template"
	"net/http"
)

var templates *template.Template

func InitTemplates() {
	var err error
	templates, err = template.ParseFiles(
		"./apps/players/web/templates/index.html",
		"./apps/players/web/templates/story-view.html",
	)
	if err != nil {
		panic(err)
	}
}

func HandleIndex(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("X-Username")
	role := r.Header.Get("X-Role")

	// Если пользователь не залогинен — редирект на логин
	if username == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Если пользователь админ — перенаправляем на страницу мастера
	if role == "admin" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	data := struct {
		Username string
	}{
		Username: username,
	}

	templates.ExecuteTemplate(w, "index.html", data)
}

func HandleStoryViewPage(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("X-Username")
	role := r.Header.Get("X-Role")

	if username == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Админов пускаем на страницу историй (но через мастер-версию)
	// Для игроков — своя версия
	if role == "admin" {
		// Админы используют мастер-версию с заметками
		http.Redirect(w, r, "/story-view"+r.URL.RawQuery, http.StatusSeeOther)
		return
	}

	templates.ExecuteTemplate(w, "story-view.html", nil)
}
