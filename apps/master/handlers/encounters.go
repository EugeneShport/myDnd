package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"myDnd/internal/database"
	"myDnd/internal/models"
)

func HandleGetEncounters(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, encounter_id, title, description, location, loot, total_xp, difficulty, created, updated
		FROM encounters ORDER BY created DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var encounters []models.Encounter
	for rows.Next() {
		var e models.Encounter
		err := rows.Scan(&e.ID, &e.EncounterID, &e.Title, &e.Description, &e.Location, &e.Loot,
			&e.TotalXP, &e.Difficulty, &e.Created, &e.Updated)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		encounters = append(encounters, e)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(encounters)
}

func HandleGetEncounter(w http.ResponseWriter, r *http.Request) {
	encounterID := strings.TrimPrefix(r.URL.Path, "/api/encounters/")
	if encounterID == "" {
		http.Error(w, "ID не указан", http.StatusBadRequest)
		return
	}

	var e models.Encounter
	err := database.DB.QueryRow(`
		SELECT id, encounter_id, title, description, location, loot, total_xp, difficulty, created, updated
		FROM encounters WHERE encounter_id = ?`, encounterID).
		Scan(&e.ID, &e.EncounterID, &e.Title, &e.Description, &e.Location, &e.Loot,
			&e.TotalXP, &e.Difficulty, &e.Created, &e.Updated)
	if err == sql.ErrNoRows {
		http.Error(w, "Сцена не найдена", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, err := database.DB.Query(`
		SELECT em.mob_id, em.quantity, m.name, m.xp
		FROM encounter_mobs em
		JOIN mobs m ON em.mob_id = m.mob_id
		WHERE em.encounter_id = ?
	`, encounterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type MobWithQuantity struct {
		MobID    string `json:"mob_id"`
		Name     string `json:"name"`
		XP       int    `json:"xp"`
		Quantity int    `json:"quantity"`
	}

	var mobs []MobWithQuantity
	totalXPDisplay := 0
	for rows.Next() {
		var m MobWithQuantity
		err := rows.Scan(&m.MobID, &m.Quantity, &m.Name, &m.XP)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		totalXPDisplay += m.XP * m.Quantity
		mobs = append(mobs, m)
	}

	response := struct {
		Encounter      models.Encounter  `json:"encounter"`
		Mobs           []MobWithQuantity `json:"mobs"`
		TotalXPDisplay int               `json:"total_xp_display"`
	}{
		Encounter:      e,
		Mobs:           mobs,
		TotalXPDisplay: totalXPDisplay,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func HandleSaveEncounter(w http.ResponseWriter, r *http.Request) {
	var req models.EncounterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM encounters WHERE encounter_id = ?", req.EncounterID).Scan(&count)

	if count > 0 {
		_, err := database.DB.Exec(`
			UPDATE encounters SET 
				title = ?, description = ?, location = ?, loot = ?, 
				total_xp = ?, difficulty = ?, updated = CURRENT_TIMESTAMP
			WHERE encounter_id = ?
		`, req.Title, req.Description, req.Location, req.Loot,
			req.TotalXP, req.Difficulty, req.EncounterID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		_, err := database.DB.Exec(`
			INSERT INTO encounters (encounter_id, title, description, location, loot, total_xp, difficulty)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, req.EncounterID, req.Title, req.Description, req.Location, req.Loot,
			req.TotalXP, req.Difficulty)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":      true,
		"encounter_id": req.EncounterID,
	})
}

func HandleAddMobToEncounter(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EncounterID string `json:"encounter_id"`
		MobID       string `json:"mob_id"`
		Quantity    int    `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	if req.Quantity < 1 {
		req.Quantity = 1
	}

	_, err := database.DB.Exec(`
		INSERT INTO encounter_mobs (encounter_id, mob_id, quantity)
		VALUES (?, ?, ?)
		ON CONFLICT(encounter_id, mob_id) DO UPDATE SET quantity = ?
	`, req.EncounterID, req.MobID, req.Quantity, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func HandleRemoveMobFromEncounter(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EncounterID string `json:"encounter_id"`
		MobID       string `json:"mob_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		DELETE FROM encounter_mobs WHERE encounter_id = ? AND mob_id = ?
	`, req.EncounterID, req.MobID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func HandleDeleteEncounter(w http.ResponseWriter, r *http.Request) {
	var req struct {
		EncounterID string `json:"encounter_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec("DELETE FROM encounters WHERE encounter_id = ?", req.EncounterID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}
