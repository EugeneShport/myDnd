package models

// Narrative — основная модель наратива
type Narrative struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"` // JSON с секциями
	IsActive bool   `json:"is_active"`
	Notes    string `json:"notes"` // Заметки мастера (опционально)
	Created  string `json:"created"`
	Updated  string `json:"updated"`
}

// NarrativeRequest — запрос на сохранение наратива
type NarrativeRequest struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Content  string `json:"content"` // JSON с секциями
	IsActive bool   `json:"is_active"`
	Notes    string `json:"notes"` // Опционально
}

// NarrativeSection — одна секция (глава) наратива
type NarrativeSection struct {
	ID    int    `json:"id"`
	Title string `json:"title"` // Заголовок секции (опционально)
	Text  string `json:"text"`  // HTML текст секции
	Image string `json:"image"` // URL картинки (опционально)
	Delay int    `json:"delay"` // Задержка в секундах (0 = по кнопке)
}

// NarrativeData — структура для хранения всех секций в JSON
type NarrativeData struct {
	Sections []NarrativeSection `json:"sections"`
}

// NarrativeUpdate — сообщение для SSE (Server-Sent Events)
type NarrativeUpdate struct {
	Action    string `json:"action"` // "new_section", "full_update"
	SectionID int    `json:"section_id"`
	HTML      string `json:"html"`     // HTML содержимое секции
	Progress  int    `json:"progress"` // 0-100
}

// NarrativeResponse — ответ API
type NarrativeResponse struct {
	Success   bool               `json:"success"`
	Message   string             `json:"message,omitempty"`
	Narrative Narrative          `json:"narrative,omitempty"`
	Sections  []NarrativeSection `json:"sections,omitempty"`
	Exists    bool               `json:"exists"`
}
