package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"myDnd/internal/database"
	"myDnd/internal/models"
)

// Хранилище для SSE-клиентов
var (
	clients   = make(map[chan models.NarrativeUpdate]bool)
	clientsMu sync.Mutex
)

// ============ SSE — ПОДКЛЮЧЕНИЕ КЛИЕНТА ============
func HandleNarrativeSSE(w http.ResponseWriter, r *http.Request) {
	// Настройка SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Создаём канал для клиента
	messageChan := make(chan models.NarrativeUpdate)

	// Регистрируем клиента
	clientsMu.Lock()
	clients[messageChan] = true
	clientsMu.Unlock()

	// Отправляем текущий активный наратив при подключении
	go func() {
		active, err := getActiveNarrative()
		if err == nil && active.ID > 0 {
			sections, _ := parseSections(active.Content)
			if len(sections) > 0 {
				// Отправляем первую секцию сразу
				messageChan <- models.NarrativeUpdate{
					Action:    "new_section",
					SectionID: sections[0].ID,
					HTML:      renderSection(sections[0]),
					Progress:  0,
				}
			}
		}
	}()

	// Закрываем канал при отключении клиента
	defer func() {
		clientsMu.Lock()
		delete(clients, messageChan)
		clientsMu.Unlock()
		close(messageChan)
	}()

	// Ожидаем сообщения
	for {
		select {
		case msg, ok := <-messageChan:
			if !ok {
				return
			}
			// Отправляем сообщение клиенту
			data, _ := json.Marshal(msg)
			fmt.Fprintf(w, "data: %s\n\n", data)
			w.(http.Flusher).Flush()

		case <-r.Context().Done():
			return
		}
	}
}

// ============ ОТПРАВКА ОБНОВЛЕНИЙ ВСЕМ КЛИЕНТАМ ============
func broadcastUpdate(update models.NarrativeUpdate) {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	for client := range clients {
		select {
		case client <- update:
		default:
			// Если канал заблокирован — пропускаем
		}
	}
}

// ============ ПОЛУЧИТЬ АКТИВНЫЙ НАРАТИВ (ДЛЯ ИГРОКОВ) ============
func HandleGetActiveNarrative(w http.ResponseWriter, r *http.Request) {
	active, err := getActiveNarrative()
	if err == sql.ErrNoRows {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"exists":  false,
			"message": "Нет активного наратива",
		})
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Парсим секции
	sections, _ := parseSections(active.Content)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"exists":    true,
		"narrative": active,
		"sections":  sections,
	})
}

func getActiveNarrative() (models.Narrative, error) {
	var narrative models.Narrative
	err := database.DB.QueryRow(`
		SELECT id, title, content, is_active, notes, created, updated
		FROM narratives WHERE is_active = 1 ORDER BY updated DESC LIMIT 1
	`).Scan(&narrative.ID, &narrative.Title, &narrative.Content, &narrative.IsActive,
		&narrative.Notes, &narrative.Created, &narrative.Updated)
	return narrative, err
}

// ============ ПАРСИНГ СЕКЦИЙ ИЗ JSON ============
func parseSections(content string) ([]models.NarrativeSection, error) {
	if content == "" {
		return []models.NarrativeSection{}, nil
	}

	var data models.NarrativeData
	err := json.Unmarshal([]byte(content), &data)
	if err != nil {
		// Если не JSON — создаём одну секцию с текстом
		return []models.NarrativeSection{
			{ID: 1, Text: content, Image: "", Delay: 0},
		}, nil
	}
	return data.Sections, nil
}

// ============ РЕНДЕР СЕКЦИИ ============
func renderSection(section models.NarrativeSection) string {
	html := ""
	if section.Title != "" {
		html += fmt.Sprintf(`<div class="section-title">%s</div>`, section.Title)
	}
	if section.Text != "" {
		html += fmt.Sprintf(`<div class="section-content">%s</div>`, section.Text)
	}
	if section.Image != "" {
		html += fmt.Sprintf(`<div class="section-content"><img src="%s" alt="Image" loading="lazy"></div>`, section.Image)
	}
	return html
}

// ============ ПОЛУЧИТЬ ВСЕ НАРАТИВЫ ============
func HandleGetNarratives(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, title, content, is_active, notes, created, updated
		FROM narratives ORDER BY updated DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var narratives []models.Narrative
	for rows.Next() {
		var n models.Narrative
		err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.IsActive, &n.Notes, &n.Created, &n.Updated)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		narratives = append(narratives, n)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(narratives)
}

// ============ ПОЛУЧИТЬ ОДИН НАРАТИВ ============
func HandleGetNarrative(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 3 {
		http.Error(w, "ID не указан", http.StatusBadRequest)
		return
	}
	idStr := pathParts[len(pathParts)-1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	var n models.Narrative
	err = database.DB.QueryRow(`
		SELECT id, title, content, is_active, notes, created, updated
		FROM narratives WHERE id = ?
	`, id).Scan(&n.ID, &n.Title, &n.Content, &n.IsActive, &n.Notes, &n.Created, &n.Updated)

	if err == sql.ErrNoRows {
		http.Error(w, "Наратив не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(n)
}

// ============ СОХРАНИТЬ НАРАТИВ ============
func HandleSaveNarrative(w http.ResponseWriter, r *http.Request) {
	var req models.NarrativeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "Введите заголовок", http.StatusBadRequest)
		return
	}

	// Проверяем валидность JSON
	var testData models.NarrativeData
	if err := json.Unmarshal([]byte(req.Content), &testData); err != nil {
		http.Error(w, "Неверный формат секций: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Если делаем активным — деактивируем все остальные
	if req.IsActive {
		database.DB.Exec("UPDATE narratives SET is_active = 0")
	}

	var err error
	if req.ID > 0 {
		_, err = database.DB.Exec(`
			UPDATE narratives SET 
				title = ?, content = ?, is_active = ?, updated = CURRENT_TIMESTAMP
			WHERE id = ?
		`, req.Title, req.Content, req.IsActive, req.ID)
	} else {
		_, err = database.DB.Exec(`
			INSERT INTO narratives (title, content, is_active)
			VALUES (?, ?, ?)
		`, req.Title, req.Content, req.IsActive)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Если наратив активен — отправляем обновление всем клиентам
	if req.IsActive {
		active, _ := getActiveNarrative()
		sections, _ := parseSections(active.Content)
		if len(sections) > 0 {
			broadcastUpdate(models.NarrativeUpdate{
				Action:    "full_update",
				SectionID: sections[0].ID,
				HTML:      renderSection(sections[0]),
				Progress:  0,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

// ============ УДАЛИТЬ НАРАТИВ ============
func HandleDeleteNarrative(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	if req.ID == 0 {
		http.Error(w, "ID не указан", http.StatusBadRequest)
		return
	}

	var isActive bool
	database.DB.QueryRow("SELECT is_active FROM narratives WHERE id = ?", req.ID).Scan(&isActive)

	_, err := database.DB.Exec("DELETE FROM narratives WHERE id = ?", req.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if isActive {
		var newID int
		err = database.DB.QueryRow(`
			SELECT id FROM narratives ORDER BY updated DESC LIMIT 1
		`).Scan(&newID)
		if err == nil {
			database.DB.Exec("UPDATE narratives SET is_active = 1 WHERE id = ?", newID)
			active, _ := getActiveNarrative()
			sections, _ := parseSections(active.Content)
			if len(sections) > 0 {
				broadcastUpdate(models.NarrativeUpdate{
					Action:    "full_update",
					SectionID: sections[0].ID,
					HTML:      renderSection(sections[0]),
					Progress:  0,
				})
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}

// ============ ОТПРАВИТЬ СЛЕДУЮЩУЮ СЕКЦИЮ (ДЛЯ МАСТЕРА) ============
func HandleNextSection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SectionID int `json:"section_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	active, err := getActiveNarrative()
	if err != nil {
		http.Error(w, "Нет активного наратива", http.StatusNotFound)
		return
	}

	sections, _ := parseSections(active.Content)

	// Ищем секцию по ID или следующую по порядку
	var nextSection models.NarrativeSection
	var nextID int
	found := false

	if req.SectionID > 0 {
		// Ищем конкретную секцию
		for _, s := range sections {
			if s.ID == req.SectionID {
				nextSection = s
				nextID = s.ID
				found = true
				break
			}
		}
	} else {
		// Находим первую ещё не показанную секцию
		// Для этого нужно отслеживать состояние на клиенте, но упростим:
		// Показываем первую секцию, если она ещё не показана
		if len(sections) > 0 {
			nextSection = sections[0]
			nextID = sections[0].ID
			found = true
		}
	}

	if !found {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":  false,
			"message":  "Секция не найдена",
			"finished": true,
		})
		return
	}

	// Вычисляем прогресс
	total := len(sections)
	progress := 0
	if total > 0 {
		// Находим индекс секции
		for i, s := range sections {
			if s.ID == nextID {
				progress = int(float64(i+1) / float64(total) * 100)
				break
			}
		}
	}

	// Отправляем всем клиентам
	broadcastUpdate(models.NarrativeUpdate{
		Action:    "new_section",
		SectionID: nextID,
		HTML:      renderSection(nextSection),
		Progress:  progress,
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":    true,
		"section_id": nextID,
		"progress":   progress,
	})
}

// ============ ЗАГРУЗКА КАРТИНКИ ============
func HandleUploadImage(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Файл слишком большой", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Ошибка получения файла", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(handler.Filename))
	allowedExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	}
	if !allowedExts[ext] {
		http.Error(w, "Неподдерживаемый формат", http.StatusBadRequest)
		return
	}

	timestamp := time.Now().UnixNano()
	filename := fmt.Sprintf("%d_%s", timestamp, handler.Filename)
	savePath := filepath.Join("./web/shared/static/uploads", filename)

	os.MkdirAll("./web/shared/static/uploads", 0755)

	out, err := os.Create(savePath)
	if err != nil {
		http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
		return
	}
	defer out.Close()

	_, err = io.Copy(out, file)
	if err != nil {
		http.Error(w, "Ошибка записи", http.StatusInternalServerError)
		return
	}

	imageURL := "/shared/static/uploads/" + filename
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"url":      imageURL,
		"filename": filename,
	})
}

// ============ ПОЛУЧИТЬ СПИСОК КАРТИНОК ============
func HandleGetImages(w http.ResponseWriter, r *http.Request) {
	uploadDir := "./web/shared/static/uploads"
	files, err := os.ReadDir(uploadDir)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"images": []string{},
		})
		return
	}

	allowedExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true,
	}

	var images []map[string]string
	for _, file := range files {
		if !file.IsDir() {
			ext := strings.ToLower(filepath.Ext(file.Name()))
			if allowedExts[ext] {
				images = append(images, map[string]string{
					"url":      "/shared/static/uploads/" + file.Name(),
					"filename": file.Name(),
				})
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"images": images,
	})
}

// ============ УДАЛИТЬ КАРТИНКУ ============
func HandleDeleteImage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный запрос", http.StatusBadRequest)
		return
	}

	filename := filepath.Base(req.URL)
	if filename == "" || filename == "." || filename == "/" {
		http.Error(w, "Неверное имя файла", http.StatusBadRequest)
		return
	}

	filePath := filepath.Join("./web/shared/static/uploads", filename)
	err := os.Remove(filePath)
	if err != nil && !os.IsNotExist(err) {
		http.Error(w, "Ошибка удаления", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
	})
}
