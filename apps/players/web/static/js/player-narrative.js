// ========================================
// ИГРОКИ — НАРАТИВ (SSE + отображение)
// ========================================

let currentSections = [];
let shownSections = [];
let totalSections = 0;
let isFinished = false;
let eventSource = null;
let narrativeTitle = '';

// ============================================
// SSE — ПОДКЛЮЧЕНИЕ К СЕРВЕРУ
// ============================================

function connectSSE() {
    if (eventSource) {
        eventSource.close();
    }

    eventSource = new EventSource('/api/narrative/sse');

    eventSource.onopen = function() {
        const status = document.getElementById('connectionStatus');
        if (status) status.textContent = '🟢 Подключено';
        const indicator = document.getElementById('statusIndicator');
        if (indicator) indicator.className = 'status-indicator online';
    };

    eventSource.onmessage = function(event) {
        try {
            const data = JSON.parse(event.data);
            console.log('SSE update:', data);
            handleUpdate(data);
        } catch (err) {
            console.error('Ошибка парсинга SSE:', err);
        }
    };

    eventSource.onerror = function() {
        const status = document.getElementById('connectionStatus');
        if (status) status.textContent = '🔴 Переподключение...';
        const indicator = document.getElementById('statusIndicator');
        if (indicator) indicator.className = 'status-indicator';
        setTimeout(connectSSE, 3000);
    };
}

// ============================================
// ОБРАБОТКА ОБНОВЛЕНИЙ ОТ СЕРВЕРА
// ============================================

function handleUpdate(data) {
    if (data.action === 'full_update') {
        // Полная перезагрузка — получаем всё заново
        loadNarrative();
        return;
    }

    if (data.action === 'new_section') {
        // Добавляем новую секцию (Мастер нажал "Показать")
        const container = document.getElementById('narrativeContainer');

        let card = container.querySelector('.narrative-card');
        if (!card) {
            card = document.createElement('div');
            card.className = 'narrative-card';
            card.innerHTML = `
                <div class="title">📖 Загрузка...</div>
                <div id="sectionsContainer"></div>
            `;
            container.innerHTML = '';
            container.appendChild(card);
        }

        const titleEl = card.querySelector('.title');
        if (titleEl && narrativeTitle) {
            titleEl.textContent = `📖 ${narrativeTitle}`;
        }

        const sectionsContainer = card.querySelector('#sectionsContainer') || card;
        const sectionDiv = document.createElement('div');
        sectionDiv.className = 'section-container';
        sectionDiv.innerHTML = data.html;

        // Проверяем, не добавлена ли уже такая секция
        const existing = sectionsContainer.querySelectorAll('.section-container');
        if (existing.length > 0) {
            const lastId = existing[existing.length - 1].dataset.sectionId;
            if (lastId == data.section_id) {
                return; // Уже есть — не добавляем
            }
        }

        sectionDiv.dataset.sectionId = data.section_id;
        sectionsContainer.appendChild(sectionDiv);

        // Обновляем прогресс
        const progress = data.progress || 0;
        updateProgress(progress);

        // Если достигнут конец
        if (data.progress >= 100) {
            isFinished = true;
        }

        // Прокручиваем к новой секции
        sectionDiv.scrollIntoView({ behavior: 'smooth', block: 'center' });

        // Обрабатываем ссылки
        bindLinks(sectionDiv);
    }
}

// ============================================
// ОБНОВЛЕНИЕ ПРОГРЕССА
// ============================================

function updateProgress(percent) {
    let bar = document.querySelector('.progress-bar');
    let label = document.querySelector('.progress-label');

    if (!bar) {
        const container = document.getElementById('narrativeContainer');
        const card = container?.querySelector('.narrative-card');
        if (card) {
            const progressContainer = document.createElement('div');
            progressContainer.innerHTML = `
                <div class="progress-bar-container">
                    <div class="progress-bar" style="width: 0%;"></div>
                </div>
                <div class="progress-label">0%</div>
            `;
            card.appendChild(progressContainer.firstElementChild);
            const labelEl = document.createElement('div');
            labelEl.className = 'progress-label';
            labelEl.textContent = '0%';
            card.appendChild(labelEl);

            bar = card.querySelector('.progress-bar');
            label = card.querySelector('.progress-label');
        }
    }

    if (bar) {
        bar.style.width = Math.min(percent, 100) + '%';
    }
    if (label) {
        label.textContent = Math.min(percent, 100) + '%';
    }
}

// ============================================
// ПРИВЯЗКА ССЫЛОК В КОНТЕНТЕ
// ============================================

function bindLinks(container) {
    container.querySelectorAll('.story-link').forEach(el => {
        if (el.dataset.bound) return;
        el.dataset.bound = 'true';
        // Обработчик уже есть в onclick
    });
}

// ============================================
// ЗАГРУЗКА НАРАТИВА (ПЕРВИЧНАЯ)
// ============================================

async function loadNarrative() {
    const container = document.getElementById('narrativeContainer');

    try {
        const response = await fetch('/api/narrative/active');
        if (!response.ok) throw new Error('Ошибка загрузки');

        const data = await response.json();

        if (!data.exists) {
            container.innerHTML = `
                <div class="empty-state">
                    <span class="icon">📭</span>
                    <h3>Нет активной истории</h3>
                    <p>Мастер ещё не опубликовал ни одной истории</p>
                </div>
            `;
            return;
        }

        narrativeTitle = data.narrative.title;
        const sections = data.sections || [];

        currentSections = sections;
        shownSections = [];
        totalSections = sections.length;
        isFinished = false;

        // Показываем ВСЕ секции, которые уже были показаны (по данным с сервера)
        // Но показываем только первую, остальные будут через SSE
        let cardHTML = `
            <div class="narrative-card">
                <div class="title">📖 ${narrativeTitle}</div>
                <div id="sectionsContainer"></div>
            </div>
        `;

        container.innerHTML = cardHTML;

        // Показываем только первую секцию
        if (sections.length > 0) {
            showSection(0);
        }

        // Обновляем прогресс
        updateProgress(Math.min((1 / totalSections) * 100, 100));

        // Запускаем SSE
        connectSSE();

    } catch (err) {
        container.innerHTML = `
            <div class="empty-state">
                <span class="icon">❌</span>
                <h3>Ошибка загрузки</h3>
                <p>${err.message}</p>
            </div>
        `;
    }
}

// ============================================
// ПОКАЗАТЬ СЕКЦИЮ
// ============================================

function showSection(index) {
    if (index >= currentSections.length) {
        updateProgress(100);
        return;
    }

    const section = currentSections[index];
    if (!section) return;

    // Проверяем, не показана ли уже
    if (shownSections.includes(index)) {
        return;
    }

    const container = document.getElementById('sectionsContainer');
    if (!container) return;

    const sectionDiv = document.createElement('div');
    sectionDiv.className = 'section-container';
    sectionDiv.dataset.sectionId = section.id || index;

    let html = '';
    if (section.title) {
        html += `<div class="section-title">${section.title}</div>`;
    }
    if (section.text) {
        html += `<div class="section-content">${section.text}</div>`;
    }
    if (section.image) {
        html += `<div class="section-content"><img src="${section.image}" alt="Image" loading="lazy"></div>`;
    }

    sectionDiv.innerHTML = html;

    // Добавляем разделитель, если это не первая секция
    if (shownSections.length > 0) {
        const divider = document.createElement('hr');
        divider.className = 'section-divider';
        container.appendChild(divider);
    }

    container.appendChild(sectionDiv);
    shownSections.push(index);

    // Обновляем прогресс
    const progress = Math.min(((shownSections.length) / totalSections) * 100, 100);
    updateProgress(progress);

    // Прокручиваем
    sectionDiv.scrollIntoView({ behavior: 'smooth', block: 'center' });

    // Привязываем ссылки
    bindLinks(sectionDiv);
}

// ============================================
// МОДАЛЬНОЕ ОКНО ДЛЯ КАРТОЧЕК
// ============================================

async function openCard(type, id) {
    const modal = document.getElementById('modalOverlay');
    const body = document.getElementById('modalBody');

    modal.classList.add('active');
    body.innerHTML = '<div style="text-align:center; color:#888; padding:20px;">Загрузка...</div>';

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
            <div style="text-align:center; color:#e74c3c; padding:20px;">
                ❌ Ошибка: ${err.message}
            </div>
        `;
    }
}

function renderMobCard(mob) {
    return `
        <button class="close-btn" onclick="closeModal()">✕</button>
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

function renderEncounterCard(data) {
    const e = data.encounter || data;
    const mobs = data.mobs || [];

    let mobsHtml = mobs.length > 0 ? `
        <div style="margin-top:12px;">
            <div style="color:#888; font-size:14px; margin-bottom:6px;">Мобы в сцене:</div>
            <div style="display:flex; flex-wrap:wrap; gap:6px;">
                ${mobs.map(m => `<span style="display:inline-block; background:#0a0a0f; padding:4px 12px; border-radius:20px; font-size:13px; border:1px solid #1a1a2e;">${m.name} ×${m.quantity || 1}</span>`).join('')}
            </div>
        </div>
    ` : '<div style="margin-top:10px; color:#666;">Нет мобов в этой сцене</div>';

    return `
        <button class="close-btn" onclick="closeModal()">✕</button>
        <h3 class="modal-title">⚔️ ${e.title}</h3>
        <div class="stat-row"><span class="label">Место</span><span class="value">${e.location || '—'}</span></div>
        <div class="stat-row"><span class="label">Сложность</span><span class="value">${e.difficulty || 'normal'}</span></div>
        <div class="stat-row"><span class="label">Всего XP</span><span class="value">${e.total_xp || 0}</span></div>
        ${e.description ? `<div class="stat-row" style="flex-direction:column; align-items:flex-start;"><span class="label">Описание</span><span class="value" style="margin-top:4px;">${e.description}</span></div>` : ''}
        ${e.loot ? `<div class="stat-row" style="flex-direction:column; align-items:flex-start;"><span class="label">Лут</span><span class="value" style="margin-top:4px;">${e.loot}</span></div>` : ''}
        ${mobsHtml}
    `;
}

function closeModal() {
    document.getElementById('modalOverlay').classList.remove('active');
}

// ============================================
// ЗАПУСК
// ============================================

document.addEventListener('DOMContentLoaded', function() {
    loadNarrative();
});