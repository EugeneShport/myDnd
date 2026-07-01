package models

type Encounter struct {
	ID          int    `json:"id"`
	EncounterID string `json:"encounter_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Loot        string `json:"loot"`
	TotalXP     int    `json:"total_xp"`
	Difficulty  string `json:"difficulty"`
	Created     string `json:"created"`
	Updated     string `json:"updated"`
}

type EncounterRequest struct {
	EncounterID string `json:"encounter_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Loot        string `json:"loot"`
	TotalXP     int    `json:"total_xp"`
	Difficulty  string `json:"difficulty"`
}

type EncounterMob struct {
	EncounterID string `json:"encounter_id"`
	MobID       string `json:"mob_id"`
	Quantity    int    `json:"quantity"`
}

type EncounterWithMobs struct {
	Encounter
	Mobs []struct {
		MobID    string `json:"mob_id"`
		Name     string `json:"name"`
		XP       int    `json:"xp"`
		Quantity int    `json:"quantity"`
	} `json:"mobs"`
	TotalXPDisplay int `json:"total_xp_display"` // Сумма XP всех мобов
}
