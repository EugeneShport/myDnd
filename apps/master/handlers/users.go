package handlers

import (
	"encoding/json"
	"net/http"

	"myDnd/apps/master/utils"
	"myDnd/internal/database"
	"myDnd/internal/models"
)

func HandleGetUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT id, username, code, role FROM users ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.Username, &u.Code, &u.Role)
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	code := utils.GenerateCode()
	_, err := database.DB.Exec("INSERT INTO users (username, code) VALUES (?, ?)", req.Username, code)
	if err != nil {
		http.Error(w, "Ошибка создания", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"code":    code,
	})
}

func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	var req models.DeleteUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	var role string
	database.DB.QueryRow("SELECT role FROM users WHERE id = ?", req.ID).Scan(&role)
	if role == "admin" {
		http.Error(w, "Нельзя удалить администратора", http.StatusForbidden)
		return
	}

	_, err := database.DB.Exec("DELETE FROM users WHERE id = ?", req.ID)
	if err != nil {
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}
