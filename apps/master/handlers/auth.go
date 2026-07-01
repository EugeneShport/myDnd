package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"myDnd/internal/auth"
	"myDnd/internal/database"
	"myDnd/internal/models"
)

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	var user models.User
	err := database.DB.QueryRow("SELECT id, username, code, role FROM users WHERE code = ?", req.Code).
		Scan(&user.ID, &user.Username, &user.Code, &user.Role)
	if err == sql.ErrNoRows {
		http.Error(w, "Неверный код", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	token, err := auth.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   token,
		Expires: time.Now().Add(24 * time.Hour),
		Path:    "/",
	})

	// Определяем, куда перенаправить пользователя в зависимости от роли
	var redirectURL string
	if user.Role == "admin" {
		redirectURL = "/"
	} else {
		redirectURL = "/players"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"user":     user,
		"role":     user.Role,
		"redirect": redirectURL,
	})
}

func HandleLogout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   "",
		Expires: time.Now().Add(-1 * time.Hour),
		Path:    "/",
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
