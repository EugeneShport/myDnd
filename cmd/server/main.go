package main

import (
	"log"
	"net/http"

	"myDnd/internal/auth"
	"myDnd/internal/database"

	masterHandlers "myDnd/apps/master/handlers"
	masterUtils "myDnd/apps/master/utils" // ← ДОБАВЛЕНО

	playersHandlers "myDnd/apps/players/handlers"
)

func main() {
	database.InitDB()
	defer database.CloseDB()

	// Инициализация шаблонов
	masterHandlers.InitTemplates()
	playersHandlers.InitTemplates()

	// ==========================================
	// MASTER — СТРАНИЦЫ
	// ==========================================
	http.HandleFunc("/", auth.AuthMiddleware(masterHandlers.HandleIndex))
	http.HandleFunc("/login", masterHandlers.HandleLoginPage)
	http.HandleFunc("/admin", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleAdminPage)))
	http.HandleFunc("/mobs", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleMobsPage)))
	http.HandleFunc("/encounters", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleEncountersPage)))
	http.HandleFunc("/battle", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleBattlePage)))
	http.HandleFunc("/stories", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleStoriesPage)))
	http.HandleFunc("/story-view", auth.AuthMiddleware(masterHandlers.HandleStoryViewPage))
	http.HandleFunc("/narrative", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleNarrativePage)))
	http.HandleFunc("/logout", masterHandlers.HandleLogout)

	// ==========================================
	// PLAYERS — СТРАНИЦЫ
	// ==========================================
	http.HandleFunc("/players", auth.AuthMiddleware(playersHandlers.HandleIndex))
	http.HandleFunc("/players/story", auth.AuthMiddleware(playersHandlers.HandleStoryViewPage))

	// ==========================================
	// API — АВТОРИЗАЦИЯ
	// ==========================================
	http.HandleFunc("/api/login", masterHandlers.HandleLogin)

	// ==========================================
	// API — ПОЛЬЗОВАТЕЛИ
	// ==========================================
	http.HandleFunc("/api/users", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetUsers)))
	http.HandleFunc("/api/create-user", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleCreateUser)))
	http.HandleFunc("/api/delete-user", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleDeleteUser)))

	// ==========================================
	// API — МОБЫ
	// ==========================================
	http.HandleFunc("/api/mobs", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetMobs)))
	http.HandleFunc("/api/mobs/", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetMob)))
	http.HandleFunc("/api/save-mob", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleSaveMob)))
	http.HandleFunc("/api/delete-mob", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleDeleteMob)))
	http.HandleFunc("/api/mobs-for-encounter", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetMobsForEncounter)))

	// ==========================================
	// API — СЦЕНЫ
	// ==========================================
	http.HandleFunc("/api/encounters", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetEncounters)))
	http.HandleFunc("/api/encounters/", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetEncounter)))
	http.HandleFunc("/api/save-encounter", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleSaveEncounter)))
	http.HandleFunc("/api/delete-encounter", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleDeleteEncounter)))
	http.HandleFunc("/api/add-mob-to-encounter", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleAddMobToEncounter)))
	http.HandleFunc("/api/remove-mob-from-encounter", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleRemoveMobFromEncounter)))

	// ==========================================
	// API — ИСТОРИИ (старые)
	// ==========================================
	http.HandleFunc("/api/stories", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetStories)))
	http.HandleFunc("/api/stories/", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetStory)))
	http.HandleFunc("/api/save-story", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleSaveStory)))
	http.HandleFunc("/api/delete-story", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleDeleteStory)))

	// ==========================================
	// API — НАРАТИВ
	// ==========================================
	// Для всех пользователей (чтение активного)
	http.HandleFunc("/api/narrative/active", masterHandlers.HandleGetActiveNarrative)

	// SSE — реальное время для игроков
	http.HandleFunc("/api/narrative/sse", masterHandlers.HandleNarrativeSSE)

	// Следующая секция (для игроков)
	http.HandleFunc("/api/narrative/next", masterHandlers.HandleNextSection)

	// Только для админа (полный CRUD)
	http.HandleFunc("/api/narratives", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetNarratives)))
	http.HandleFunc("/api/narratives/", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetNarrative)))
	http.HandleFunc("/api/narrative/save", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleSaveNarrative)))
	http.HandleFunc("/api/narrative/delete", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleDeleteNarrative)))
	http.HandleFunc("/api/narrative/upload", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleUploadImage)))
	http.HandleFunc("/api/narrative/delete-image", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleDeleteImage)))
	http.HandleFunc("/api/narrative/images", auth.AuthMiddleware(auth.AdminMiddleware(masterHandlers.HandleGetImages)))

	// ==========================================
	// STATIC FILES
	// ==========================================
	// Общая статика (css + uploads)
	http.Handle("/shared/static/", http.StripPrefix("/shared/static/", http.FileServer(http.Dir("./web/shared/static"))))

	// Статика мастер
	http.Handle("/master/static/", http.StripPrefix("/master/static/", http.FileServer(http.Dir("./apps/master/web/static"))))

	// Статика игроки
	http.Handle("/players/static/", http.StripPrefix("/players/static/", http.FileServer(http.Dir("./apps/players/web/static"))))

	// ==========================================
	// ЗАПУСК
	// ==========================================
	localIP := masterUtils.GetLocalIP() // ← ТЕПЕРЬ РАБОТАЕТ
	log.Println("========================================")
	log.Println("🚀 СЕРВЕР ЗАПУЩЕН")
	log.Println("========================================")
	log.Printf("  🌐 Локально:       http://localhost:8080")
	log.Printf("  📱 С телефона:     http://%s:8080", localIP)
	log.Println("")
	log.Printf("  👑 Мастер:         http://localhost:8080")
	log.Printf("  📝 Наратив:        http://localhost:8080/narrative")
	log.Printf("  🎲 Игроки:         http://localhost:8080/players")
	log.Println("")
	log.Println("  🔑 Код администратора: 00000")
	log.Println("========================================")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
