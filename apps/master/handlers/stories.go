package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"myDnd/internal/database"
	"myDnd/internal/models"
)

func HandleGetStories(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, story_id, title, content, created, updated
		FROM stories ORDER BY created DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var stories []models.Story
	for rows.Next() {
		var s models.Story
		err := rows.Scan(&s.ID, &s.StoryID, &s.Title, &s.Content, &s.Created, &s.Updated)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		stories = append(stories, s)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stories)
}

func HandleGetStory(w http.ResponseWriter, r *http.Request) {
	storyID := strings.TrimPrefix(r.URL.Path, "/api/stories/")
	if storyID == "" {
		http.Error(w, "ID не указан", http.StatusBadRequest)
		return
	}

	var s models.Story
	err := database.DB.QueryRow(`
		SELECT id, story_id, title, content, created, updated
		FROM stories WHERE story_id = ?
	`, storyID).Scan(&s.ID, &s.StoryID, &s.Title, &s.Content, &s.Created, &s.Updated)
	if err == sql.ErrNoRows {
		http.Error(w, "История не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(s)
}

func HandleSaveStory(w http.ResponseWriter, r *http.Request) {
	var req models.StoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM stories WHERE story_id = ?", req.StoryID).Scan(&count)

	if count > 0 {
		_, err := database.DB.Exec(`
			UPDATE stories SET 
				title = ?, content = ?, updated = CURRENT_TIMESTAMP
			WHERE story_id = ?
		`, req.Title, req.Content, req.StoryID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		_, err := database.DB.Exec(`
			INSERT INTO stories (story_id, title, content)
			VALUES (?, ?, ?)
		`, req.StoryID, req.Title, req.Content)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"story_id": req.StoryID,
	})
}

func HandleDeleteStory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		StoryID string `json:"story_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec("DELETE FROM stories WHERE story_id = ?", req.StoryID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}
