package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"myDnd/internal/database"
	"myDnd/internal/models"
)

func HandleGetMobs(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, mob_id, name, type, hp, ac, 
			strength, dexterity, constitution, intelligence, wisdom, charisma,
			xp, abilities, description, created, updated 
		FROM mobs ORDER BY name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var mobs []models.Mob
	for rows.Next() {
		var m models.Mob
		err := rows.Scan(&m.ID, &m.MobID, &m.Name, &m.Type, &m.HP, &m.AC,
			&m.Strength, &m.Dexterity, &m.Constitution, &m.Intelligence,
			&m.Wisdom, &m.Charisma, &m.XP, &m.Abilities, &m.Description,
			&m.Created, &m.Updated)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mobs = append(mobs, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mobs)
}

func HandleGetMob(w http.ResponseWriter, r *http.Request) {
	mobID := strings.TrimPrefix(r.URL.Path, "/api/mobs/")
	if mobID == "" {
		http.Error(w, "ID не указан", http.StatusBadRequest)
		return
	}

	var m models.Mob
	err := database.DB.QueryRow(`
		SELECT id, mob_id, name, type, hp, ac,
			strength, dexterity, constitution, intelligence, wisdom, charisma,
			xp, abilities, description, created, updated 
		FROM mobs WHERE mob_id = ?`, mobID).
		Scan(&m.ID, &m.MobID, &m.Name, &m.Type, &m.HP, &m.AC,
			&m.Strength, &m.Dexterity, &m.Constitution, &m.Intelligence,
			&m.Wisdom, &m.Charisma, &m.XP, &m.Abilities, &m.Description,
			&m.Created, &m.Updated)
	if err == sql.ErrNoRows {
		http.Error(w, "Моб не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func HandleSaveMob(w http.ResponseWriter, r *http.Request) {
	var req models.MobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	var count int
	database.DB.QueryRow("SELECT COUNT(*) FROM mobs WHERE mob_id = ?", req.MobID).Scan(&count)

	if count > 0 {
		_, err := database.DB.Exec(`
			UPDATE mobs SET 
				name = ?, type = ?, hp = ?, ac = ?,
				strength = ?, dexterity = ?, constitution = ?, 
				intelligence = ?, wisdom = ?, charisma = ?,
				xp = ?, abilities = ?, description = ?,
				updated = CURRENT_TIMESTAMP
			WHERE mob_id = ?
		`, req.Name, req.Type, req.HP, req.AC,
			req.Strength, req.Dexterity, req.Constitution,
			req.Intelligence, req.Wisdom, req.Charisma,
			req.XP, req.Abilities, req.Description,
			req.MobID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		_, err := database.DB.Exec(`
			INSERT INTO mobs (mob_id, name, type, hp, ac,
				strength, dexterity, constitution, intelligence, wisdom, charisma,
				xp, abilities, description)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, req.MobID, req.Name, req.Type, req.HP, req.AC,
			req.Strength, req.Dexterity, req.Constitution,
			req.Intelligence, req.Wisdom, req.Charisma,
			req.XP, req.Abilities, req.Description)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"mob_id":  req.MobID,
	})
}

func HandleDeleteMob(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MobID string `json:"mob_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec("DELETE FROM mobs WHERE mob_id = ?", req.MobID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

func HandleGetMobsForEncounter(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT mob_id, name, xp FROM mobs ORDER BY name
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type MobSimple struct {
		MobID string `json:"mob_id"`
		Name  string `json:"name"`
		XP    int    `json:"xp"`
	}

	var mobs []MobSimple
	for rows.Next() {
		var m MobSimple
		err := rows.Scan(&m.MobID, &m.Name, &m.XP)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		mobs = append(mobs, m)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(mobs)
}
