// ========================================
// PLAYERS STORY
// ========================================

let allStories = [];

// ============ ЗАГРУЗКА СПИСКА ИСТОРИЙ ============
async function loadStories() {
    const container = document.getElementById('storyContainer');
    
    try {
        const response = await fetch('/api/stories');
        if (!response.ok) throw new Error('Ошибка загрузки историй');
        allStories = await response.json();
        
        if (allStories.length === 0) {
            container.innerHTML = `
                <div class="empty-state">
                    <h2>📭 Нет историй</h2>
                    <p style="margin-top:10px;">Мастер ещё не создал ни одной истории</p>
                </div>
            `;
            return;
        }
        
        renderStories(allStories);
    } catch (err) {
        container.innerHTML = `
            <div class="empty-state">
                <h2>❌ Ошибка загрузки</h2>
                <p style="margin-top:10px;">${err.message}</p>
            </div>
        `;
    }
}

// ============ ОТОБРАЖЕНИЕ СПИСКА ИСТОРИЙ ============
function renderStories(stories) {
    const container = document.getElementById('storyContainer');
    
    container.innerHTML = `
        <div class="story-header">
            <div class="title">📖 Доступные истории</div>
            <div class="meta">${stories.length} историй доступно для чтения</div>
        </div>
        <div class="story-list">
            ${stories.map(s => `
                <div class="story-item" onclick="openStory('${s.story_id}')">
                    <div class="story-info">
                        <strong>${s.title}</strong>
                        <span style="color:#888; font-size:11px;">[${s.story_id}]</span>
                        <div class="preview">${s.content ? s.content.substring(0, 120) + '...' : 'Нет содержимого'}</div>
                        <small style="color:#666;">📅 ${s.updated || s.created}</small>
                    </div>
                    <span style="color:#2ecc71; font-size:20px;">→</span>
                </div>
            `).join('')}
        </div>
    `;
}

// ============ ОТКРЫТЬ ИСТОРИЮ ============
function openStory(storyId) {
    window.location.href = `/players/story?story=${storyId}`;
}

// ============ ЗАГРУЗКА ИСТОРИИ ДЛЯ ПРОСМОТРА ============
async function loadStory() {
    const params = new URLSearchParams(window.location.search);
    const storyId = params.get('story');
    const container = document.getElementById('storyContainer');

    if (!storyId) {
        // Если нет ID — показываем список
        loadStories();
        return;
    }

    try {
        const response = await fetch('/api/stories/' + storyId);
        if (!response.ok) throw new Error('История не найдена');
        const story = await response.json();
        container.innerHTML = renderStoryContent(story.title, story.content, story.story_id);
        document.title = `📖 ${story.title}`;
    } catch (err) {
        container.innerHTML = `
            <div class="empty-state">
                <h2>❌ История не найдена</h2>
                <p style="margin-top:10px;">${err.message}</p>
                <p style="margin-top:10px;"><a href="/players" style="color:#667eea;">Вернуться к списку</a></p>
            </div>
        `;
    }
}

// ============ РЕНДЕР СОДЕРЖИМОГО ИСТОРИИ ============
function renderStoryContent(title, content, storyId) {
    const parsedContent = parseStoryContent(content);

    return `
        <div class="story-header">
            <div class="title">📖 ${title}</div>
            <div class="meta">ID: ${storyId}</div>
        </div>
        <div class="story-content">
            ${parsedContent}
        </div>
        <div style="margin-top: 30px; text-align: center;">
            <a href="/players" class="btn-secondary" style="text-decoration: none; padding: 10px 30px; border-radius: 8px;">← К списку историй</a>
        </div>
    `;
}

// ============ ПАРСИНГ ССЫЛОК ============
function parseStoryContent(content) {
    if (!content) return '<p><em>Нет содержимого</em></p>';

    let html = content.replace(/\n\n/g, '</p><p>');
    html = '<p>' + html + '</p>';
    html = html.replace(/\n/g, '<br>');

    const linkRegex = /\[([^\]]+)\]\((mob|encounter):([^)]+)\)/g;
    
    html = html.replace(linkRegex, (match, text, type, id) => {
        const typeMap = {
            'mob': { class: 'mob', label: '🐉 Моб', action: `openCard('mob', '${id}')` },
            'encounter': { class: 'encounter', label: '⚔️ Сцена', action: `openCard('encounter', '${id}')` }
        };
        
        const info = typeMap[type] || typeMap['mob'];
        
        return `<button class="story-link ${info.class}" onclick="${info.action}">
                    ${text}
                    <span class="badge">${info.label}</span>
                </button>`;
    });

    return html;
}

// ============ ОТКРЫТИЕ КАРТОЧКИ ============
async function openCard(type, id) {
    const modal = document.getElementById('modalOverlay');
    const body = document.getElementById('modalBody');
    
    modal.classList.add('active');
    body.innerHTML = '<div style="text-align:center; color:#888;">Загрузка...</div>';

    try {
        const endpoint = type === 'mob' ? '/api/mobs/' : '/api/encounters/';
        const response = await fetch(endpoint + id);
        if (!response.ok) throw new Error('Не найдено');
        const data = await response.json();

        if (type === 'mob') {
            body.innerHTML = renderMobCard(data);
        } else {
            body.innerHTML = renderEncounterCard(data);
        }
    } catch (err) {
        body.innerHTML = `
            <div style="text-align:center; color:#e74c3c;">
                ❌ Ошибка: ${err.message}
            </div>
        `;
    }
}

// ============ КАРТОЧКА МОБА ============
function renderMobCard(mob) {
    return `
        <h3 class="modal-title">🐉 ${mob.name}</h3>
        <div class="stat-row"><span class="label">Тип</span><span class="value">${mob.type || '—'}</span></div>
        <div class="stat-row"><span class="label">HP</span><span class="value">${mob.hp}</span></div>
        <div class="stat-row"><span class="label">AC</span><span class="value">${mob.ac}</span></div>
        <div class="stat-row"><span class="label">Сила (STR)</span><span class="value">${mob.strength}</span></div>
        <div class="stat-row"><span class="label">Ловкость (DEX)</span><span class="value">${mob.dexterity}</span></div>
        <div class="stat-row"><span class="label">Телосложение (CON)</span><span class="value">${mob.constitution}</span></div>
        <div class="stat-row"><span class="label">Интеллект (INT)</span><span class="value">${mob.intelligence}</span></div>
        <div class="stat-row"><span class="label">Мудрость (WIS)</span><span class="value">${mob.wisdom}</span></div>
        <div class="stat-row"><span class="label">Харизма (CHA)</span><span class="value">${mob.charisma}</span></div>
        ${mob.abilities ? `<div class="stat-row"><span class="label">Способности</span><span class="value">${mob.abilities}</span></div>` : ''}
        ${mob.description ? `<div class="stat-row" style="flex-direction:column; align-items:flex-start;"><span class="label">Описание</span><span class="value" style="margin-top:4px;">${mob.description}</span></div>` : ''}
    `;
}

// ============ КАРТОЧКА СЦЕНЫ ============
function renderEncounterCard(data) {
    const e = data.encounter || data;
    const mobs = data.mobs || [];

    let mobsHtml = mobs.length > 0 ? `
        <div style="margin-top:10px;">
            <span class="label">Мобы в сцене:</span>
            <div style="margin-top:5px;">
                ${mobs.map(m => `<span style="display:inline-block; background:#0a0a0f; padding:2px 10px; border-radius:4px; margin:2px; font-size:13px;">${m.name} ×${m.quantity || 1}</span>`).join('')}
            </div>
        </div>
    ` : '<div style="margin-top:10px; color:#666;">Нет мобов в этой сцене</div>';

    return `
        <h3 class="modal-title">⚔️ ${e.title}</h3>
        <div class="stat-row"><span class="label">Место</span><span class="value">${e.location || '—'}</span></div>
        <div class="stat-row"><span class="label">Сложность</span><span class="value">${e.difficulty || 'normal'}</span></div>
        ${e.description ? `<div class="stat-row" style="flex-direction:column; align-items:flex-start;"><span class="label">Описание</span><span class="value" style="margin-top:4px;">${e.description}</span></div>` : ''}
        ${e.loot ? `<div class="stat-row" style="flex-direction:column; align-items:flex-start;"><span class="label">Лут</span><span class="value" style="margin-top:4px;">${e.loot}</span></div>` : ''}
        ${mobsHtml}
    `;
}

// ============ ЗАКРЫТЬ МОДАЛЬНОЕ ОКНО ============
function closeModal() {
    document.getElementById('modalOverlay').classList.remove('active');
}

// ============ ОПРЕДЕЛЯЕМ, ЧТО ЗАГРУЖАТЬ ============
// Если на странице есть параметр ?story= — загружаем историю
// Если нет — показываем список
if (window.location.search.includes('story=')) {
    loadStory();
} else {
    loadStories();
}