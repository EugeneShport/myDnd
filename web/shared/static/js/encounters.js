// ========================================
// MASTER ENCOUNTERS
// ========================================

let currentEncounterMobs = [];
let allMobs = [];
let allEncounters = [];
let filteredEncounters = [];

// ============ ЗАГРУЗКА МОБОВ ДЛЯ ВЫБОРА ============
async function loadMobsForSelect() {
    try {
        const response = await fetch('/api/mobs-for-encounter');
        if (!response.ok) throw new Error('Ошибка загрузки мобов');
        allMobs = await response.json();
        
        const select = document.getElementById('mobSelect');
        select.innerHTML = '<option value="">-- Выберите моба --</option>';
        allMobs.forEach(m => {
            select.innerHTML += `<option value="${m.mob_id}">${m.name} (XP: ${m.xp})</option>`;
        });
    } catch (err) {
        console.error('Ошибка загрузки мобов:', err);
    }
}

// ============ ЗАГРУЗКА СПИСКА СЦЕН ============
async function loadEncounters() {
    try {
        const response = await fetch('/api/encounters');
        if (!response.ok) throw new Error('Ошибка загрузки');
        allEncounters = await response.json();
        filteredEncounters = allEncounters;
        renderEncounters(filteredEncounters);
    } catch (err) {
        document.getElementById('encounterList').innerHTML = `
            <div class="empty-state">❌ Ошибка загрузки</div>
        `;
    }
}

function renderEncounters(encounters) {
    const list = document.getElementById('encounterList');
    const count = document.getElementById('encounterCount');
    
    if (encounters.length === 0) {
        list.innerHTML = `<div class="empty-state">📭 Нет сцен. Создайте первую!</div>`;
        count.textContent = '(0)';
        return;
    }

    count.textContent = `(${encounters.length})`;
    
    list.innerHTML = encounters.map(e => `
        <div class="encounter-item">
            <div class="encounter-info">
                <strong>${e.title}</strong>
                <span style="color:#888; font-size:12px;">[${e.encounter_id}]</span>
                <br>
                <small>
                    ${e.location || 'Без места'} • 
                    ${e.difficulty === 'easy' ? '🟢 Лёгкая' : 
                      e.difficulty === 'normal' ? '🟡 Обычная' :
                      e.difficulty === 'hard' ? '🟠 Сложная' : '🔴 Смертельная'}
                    • XP: ${e.total_xp}
                </small>
            </div>
            <div class="encounter-actions">
                <button class="btn-edit" onclick="editEncounter('${e.encounter_id}')">✏️</button>
                <button class="btn-delete" onclick="deleteEncounter('${e.encounter_id}')">🗑️</button>
            </div>
        </div>
    `).join('');
}

// ============ ПОИСК ============
function filterEncounters() {
    const query = document.getElementById('encounterSearch').value.toLowerCase().trim();
    
    if (!query) {
        filteredEncounters = allEncounters;
    } else {
        filteredEncounters = allEncounters.filter(e => 
            e.title.toLowerCase().includes(query) ||
            e.encounter_id.toLowerCase().includes(query) ||
            (e.location && e.location.toLowerCase().includes(query))
        );
    }
    
    renderEncounters(filteredEncounters);
}

// ============ ЗАГРУЗКА СЦЕНЫ ДЛЯ РЕДАКТИРОВАНИЯ ============
async function editEncounter(encounterId) {
    try {
        const response = await fetch(`/api/encounters/${encounterId}`);
        if (!response.ok) throw new Error('Сцена не найдена');
        const data = await response.json();
        const e = data.encounter;
        
        document.getElementById('editId').value = e.id;
        document.getElementById('encounterId').value = e.encounter_id;
        document.getElementById('title').value = e.title;
        document.getElementById('location').value = e.location || '';
        document.getElementById('description').value = e.description || '';
        document.getElementById('loot').value = e.loot || '';
        document.getElementById('difficulty').value = e.difficulty || 'normal';
        document.getElementById('totalXp').value = e.total_xp || 0;
        
        currentEncounterMobs = data.mobs || [];
        renderEncounterMobs();
        updateXpSum();
        
        document.getElementById('formTitle').textContent = `✏️ Редактировать: ${e.title}`;
        document.getElementById('saveBtn').textContent = '💾 Обновить сцену';
        document.getElementById('encounterId').disabled = true;
        
        window.scrollTo({ top: 0, behavior: 'smooth' });
    } catch (err) {
        alert('Ошибка загрузки сцены: ' + err.message);
    }
}

// ============ ОТОБРАЖЕНИЕ МОБОВ В СЦЕНЕ ============
function renderEncounterMobs() {
    const list = document.getElementById('encounterMobsList');
    
    if (currentEncounterMobs.length === 0) {
        list.innerHTML = `<div class="empty-state">Нет мобов в этой сцене</div>`;
        return;
    }
    
    list.innerHTML = currentEncounterMobs.map(m => `
        <div class="mob-item">
            <div>
                <span class="mob-name">${m.name}</span>
                <span style="color:#666; font-size:12px;">×${m.quantity || 1}</span>
                <span class="mob-xp">(XP: ${m.xp} × ${m.quantity || 1} = ${m.xp * (m.quantity || 1)})</span>
            </div>
            <button class="remove-btn" onclick="removeMobFromEncounter('${m.mob_id}')">✕</button>
        </div>
    `).join('');
}

function updateXpSum() {
    const sum = currentEncounterMobs.reduce((total, m) => {
        return total + (m.xp || 0) * (m.quantity || 1);
    }, 0);
    document.getElementById('mobsXpSum').textContent = sum;
}

// ============ ДОБАВЛЕНИЕ МОБА В СЦЕНУ ============
async function addMobToEncounter() {
    const mobId = document.getElementById('mobSelect').value;
    const quantity = parseInt(document.getElementById('mobQuantity').value) || 1;
    
    if (!mobId) {
        alert('Выберите моба');
        return;
    }
    
    if (currentEncounterMobs.some(m => m.mob_id === mobId)) {
        alert('Этот моб уже добавлен в сцену');
        return;
    }
    
    const mob = allMobs.find(m => m.mob_id === mobId);
    if (!mob) {
        alert('Моб не найден');
        return;
    }
    
    currentEncounterMobs.push({
        mob_id: mob.mob_id,
        name: mob.name,
        xp: mob.xp,
        quantity: quantity
    });
    
    renderEncounterMobs();
    updateXpSum();
    
    document.getElementById('mobSelect').value = '';
    document.getElementById('mobQuantity').value = 1;
}

// ============ УДАЛЕНИЕ МОБА ИЗ СЦЕНЫ ============
function removeMobFromEncounter(mobId) {
    if (!confirm('Удалить моба из этой сцены?')) return;
    currentEncounterMobs = currentEncounterMobs.filter(m => m.mob_id !== mobId);
    renderEncounterMobs();
    updateXpSum();
}

// ============ СОХРАНЕНИЕ СЦЕНЫ ============
document.getElementById('encounterForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const encounterId = document.getElementById('encounterId').value.trim();
    if (!encounterId) {
        alert('Введите ID сцены');
        return;
    }
    
    const data = {
        encounter_id: encounterId,
        title: document.getElementById('title').value.trim(),
        location: document.getElementById('location').value.trim(),
        description: document.getElementById('description').value.trim(),
        loot: document.getElementById('loot').value.trim(),
        difficulty: document.getElementById('difficulty').value,
        total_xp: parseInt(document.getElementById('totalXp').value) || 0
    };
    
    if (!data.title) {
        alert('Введите название сцены');
        return;
    }
    
    try {
        const response = await fetch('/api/save-encounter', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        for (const mob of currentEncounterMobs) {
            await fetch('/api/add-mob-to-encounter', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    encounter_id: encounterId,
                    mob_id: mob.mob_id,
                    quantity: mob.quantity || 1
                })
            });
        }
        
        alert('✅ Сцена сохранена!');
        clearForm();
        loadEncounters();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
});

// ============ УДАЛЕНИЕ СЦЕНЫ ============
async function deleteEncounter(encounterId) {
    if (!confirm(`Удалить сцену ${encounterId}?`)) return;
    
    try {
        const response = await fetch('/api/delete-encounter', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ encounter_id: encounterId })
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        alert('✅ Сцена удалена');
        clearForm();
        loadEncounters();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
}

// ============ ОЧИСТКА ФОРМЫ ============
function clearForm() {
    document.getElementById('encounterForm').reset();
    document.getElementById('editId').value = '';
    document.getElementById('encounterId').disabled = false;
    document.getElementById('formTitle').textContent = 'Создать сцену';
    document.getElementById('saveBtn').textContent = '💾 Сохранить сцену';
    document.getElementById('totalXp').value = 0;
    currentEncounterMobs = [];
    renderEncounterMobs();
    updateXpSum();
}

document.getElementById('clearBtn').addEventListener('click', clearForm);

// ============ ИНИЦИАЛИЗАЦИЯ ============
loadMobsForSelect();
loadEncounters();