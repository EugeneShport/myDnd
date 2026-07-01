package database

import "log"

func RunMigrations() {
	// ============ ТАБЛИЦА ПОЛЬЗОВАТЕЛЕЙ ============
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL,
			code TEXT UNIQUE NOT NULL,
			role TEXT DEFAULT 'user',
			avatar TEXT DEFAULT '',
			last_login DATETIME,
			created DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	DB.Exec("CREATE INDEX IF NOT EXISTS idx_users_code ON users(code)")
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)")

	// ============ ТАБЛИЦА МОБОВ ============
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS mobs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			mob_id TEXT UNIQUE NOT NULL,
			name TEXT NOT NULL,
			type TEXT DEFAULT '',
			hp INTEGER DEFAULT 0,
			ac INTEGER DEFAULT 0,
			strength INTEGER DEFAULT 0,
			dexterity INTEGER DEFAULT 0,
			constitution INTEGER DEFAULT 0,
			intelligence INTEGER DEFAULT 0,
			wisdom INTEGER DEFAULT 0,
			charisma INTEGER DEFAULT 0,
			xp INTEGER DEFAULT 0,
			abilities TEXT DEFAULT '',
			description TEXT DEFAULT '',
			created DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	DB.Exec("CREATE INDEX IF NOT EXISTS idx_mobs_mob_id ON mobs(mob_id)")

	var hasXP bool
	DB.QueryRow("SELECT COUNT(*) FROM pragma_table_info('mobs') WHERE name='xp'").Scan(&hasXP)
	if !hasXP {
		DB.Exec("ALTER TABLE mobs ADD COLUMN xp INTEGER DEFAULT 0")
	}

	// ============ ТАБЛИЦА СЦЕН ============
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS encounters (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			encounter_id TEXT UNIQUE NOT NULL,
			title TEXT NOT NULL,
			description TEXT DEFAULT '',
			location TEXT DEFAULT '',
			loot TEXT DEFAULT '',
			total_xp INTEGER DEFAULT 0,
			difficulty TEXT DEFAULT 'normal',
			created DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	DB.Exec("CREATE INDEX IF NOT EXISTS idx_encounters_encounter_id ON encounters(encounter_id)")

	// ============ ТАБЛИЦА СВЯЗИ ============
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS encounter_mobs (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			encounter_id TEXT NOT NULL,
			mob_id TEXT NOT NULL,
			quantity INTEGER DEFAULT 1,
			FOREIGN KEY (encounter_id) REFERENCES encounters(encounter_id) ON DELETE CASCADE,
			FOREIGN KEY (mob_id) REFERENCES mobs(mob_id) ON DELETE CASCADE,
			UNIQUE(encounter_id, mob_id)
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	DB.Exec("CREATE INDEX IF NOT EXISTS idx_encounter_mobs_encounter ON encounter_mobs(encounter_id)")
	DB.Exec("CREATE INDEX IF NOT EXISTS idx_encounter_mobs_mob ON encounter_mobs(mob_id)")

	// ============ ТАБЛИЦА ИСТОРИЙ ============
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS stories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			story_id TEXT UNIQUE NOT NULL,
			title TEXT NOT NULL,
			content TEXT DEFAULT '',
			notes TEXT DEFAULT '',
			created DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	DB.Exec("CREATE INDEX IF NOT EXISTS idx_stories_story_id ON stories(story_id)")
// ============ ТАБЛИЦА НАРАТИВ ============
	_, err = DB.Exec(`
		CREATE TABLE IF NOT EXISTS narratives (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			content TEXT DEFAULT '',
			is_active INTEGER DEFAULT 0,
			notes TEXT DEFAULT '',
			created DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Добавляем тестовый наратив, если нет ни одного
	var narrativeCount int
	DB.QueryRow("SELECT COUNT(*) FROM narratives").Scan(&narrativeCount)
	if narrativeCount == 0 {
		_, err = DB.Exec(`
			INSERT INTO narratives (title, content, is_active) 
			VALUES (?, ?, ?)
		`, "Первая встреча", `
	<h2>Встреча у таверны</h2>
	<p>Вы видите как он слезает с повозки, показывая себя во всей красе.</p>
	<p>Его плащ развевается на ветру, а на поясе висит старый, но хорошо ухоженный меч.</p>
	<p><em>— Я ищу отряд смельчаков. Говорят, вы те, кто нужны.</em></p>
	`, 1)
		if err != nil {
			log.Printf("⚠️ Не удалось создать тестовый наратив: %v", err)
		} else {
			log.Println("✅ Тестовый наратив создан")
		}
	}

	// ============ СОЗДАЁМ АДМИНА ============
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM users WHERE role='admin'").Scan(&count)
	if count == 0 {
		_, err = DB.Exec("INSERT INTO users (username, code, role) VALUES (?, ?, ?)",
			"Администратор", "00000", "admin")
		if err != nil {
			log.Printf("⚠️ Не удалось создать админа: %v", err)
		} else {
			log.Println("✅ Администратор создан с кодом: 00000")
		}
	}
}