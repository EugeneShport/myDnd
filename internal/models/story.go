package models

type Story struct {
	ID      int    `json:"id"`
	StoryID string `json:"story_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Notes   string `json:"notes"` // Добавьте это поле
	Created string `json:"created"`
	Updated string `json:"updated"`
}

type StoryRequest struct {
	StoryID string `json:"story_id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Notes   string `json:"notes"` // Добавьте это поле
}
