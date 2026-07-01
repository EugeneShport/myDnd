package handlers

import (
	"net/http"
)

// Этот обработчик нужен только если игроки будут получать истории через API
// Они используют те же API эндпоинты, что и мастер (/api/stories)
// Поэтому здесь только заглушка, чтобы показать, что игроки используют общее API

func HandleGetStoriesForPlayers(w http.ResponseWriter, r *http.Request) {
	// Игроки используют те же API, что и мастер
	// Этот файл оставлен для будущих расширений
	http.Error(w, "Use /api/stories endpoint", http.StatusNotFound)
}
