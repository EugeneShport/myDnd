package models

type Mob struct {
	ID           int    `json:"id"`
	MobID        string `json:"mob_id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	HP           int    `json:"hp"`
	AC           int    `json:"ac"`
	Strength     int    `json:"strength"`
	Dexterity    int    `json:"dexterity"`
	Constitution int    `json:"constitution"`
	Intelligence int    `json:"intelligence"`
	Wisdom       int    `json:"wisdom"`
	Charisma     int    `json:"charisma"`
	XP           int    `json:"xp"`
	Abilities    string `json:"abilities"`
	Description  string `json:"description"`
	Created      string `json:"created"`
	Updated      string `json:"updated"`
}

type MobRequest struct {
	MobID        string `json:"mob_id"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	HP           int    `json:"hp"`
	AC           int    `json:"ac"`
	Strength     int    `json:"strength"`
	Dexterity    int    `json:"dexterity"`
	Constitution int    `json:"constitution"`
	Intelligence int    `json:"intelligence"`
	Wisdom       int    `json:"wisdom"`
	Charisma     int    `json:"charisma"`
	XP           int    `json:"xp"`
	Abilities    string `json:"abilities"`
	Description  string `json:"description"`
}
