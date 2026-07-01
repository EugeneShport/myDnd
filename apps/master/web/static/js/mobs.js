// ========================================
// MASTER MOBS
// ========================================

let allMobs = [];
let filteredMobs = [];

// ============ ЗАГРУЗКА МОБОВ ============
async function loadMobs() {
    try {
        const response = await fetch('/api/mobs');
        if (!response.ok) throw new Error('Ошибка загрузки');
        allMobs = await response.json();
        filteredMobs = allMobs;
        renderMobs(filteredMobs);
    } catch (err) {
        document.getElementById('mobList').innerHTML = `
            <div class="empty-state">❌ Ошибка загрузки</div>
        `;
    }
}

// ============ ОТОБРАЖЕНИЕ МОБОВ ============
function renderMobs(mobs) {
    const list = document.getElementById('mobList');
    const count = document.getElementById('mobCount');
    
    if (mobs.length === 0) {
        list.innerHTML = `<div class="empty-state">📭 Нет мобов. Создайте первого!</div>`;
        count.textContent = '(0)';
        return;
    }

    count.textContent = `(${mobs.length})`;
    
    list.innerHTML = mobs.map(m => `
        <div class="mob-item">
            <div class="mob-info">
                <strong>${m.name}</strong>
                <span style="color:#888; font-size:12px;">[${m.mob_id}]</span>
                <br>
                <small>${m.type || 'Без типа'} • HP: ${m.hp} • AC: ${m.ac} • XP: ${m.xp || 0}</small>
            </div>
            <div class="mob-actions">
                <button class="btn-edit" onclick="editMob('${m.mob_id}')">✏️</button>
                <button class="btn-delete" onclick="deleteMob('${m.mob_id}')">🗑️</button>
            </div>
        </div>
    `).join('');
}

// ============ ПОИСК ============
function filterMobs() {
    const query = document.getElementById('mobSearch').value.toLowerCase().trim();
    
    if (!query) {
        filteredMobs = allMobs;
    } else {
        filteredMobs = allMobs.filter(m => 
            m.name.toLowerCase().includes(query) ||
            m.mob_id.toLowerCase().includes(query) ||
            (m.type && m.type.toLowerCase().includes(query))
        );
    }
    
    renderMobs(filteredMobs);
}

// ============ РЕДАКТИРОВАНИЕ МОБА ============
async function editMob(mobId) {
    try {
        const response = await fetch(`/api/mobs/${mobId}`);
        if (!response.ok) throw new Error('Моб не найден');
        const mob = await response.json();
        
        document.getElementById('editId').value = mob.id;
        document.getElementById('mobId').value = mob.mob_id;
        document.getElementById('name').value = mob.name;
        document.getElementById('type').value = mob.type || '';
        document.getElementById('hp').value = mob.hp || 10;
        document.getElementById('ac').value = mob.ac || 12;
        document.getElementById('strength').value = mob.strength || 10;
        document.getElementById('dexterity').value = mob.dexterity || 10;
        document.getElementById('constitution').value = mob.constitution || 10;
        document.getElementById('intelligence').value = mob.intelligence || 10;
        document.getElementById('wisdom').value = mob.wisdom || 10;
        document.getElementById('charisma').value = mob.charisma || 10;
        document.getElementById('xp').value = mob.xp || 0;
        document.getElementById('abilities').value = mob.abilities || '';
        document.getElementById('description').value = mob.description || '';
        
        document.getElementById('formTitle').textContent = `✏️ Редактировать: ${mob.name}`;
        document.getElementById('saveBtn').textContent = '💾 Обновить';
        document.getElementById('mobId').disabled = true;
        
        window.scrollTo({ top: 0, behavior: 'smooth' });
    } catch (err) {
        alert('Ошибка загрузки моба: ' + err.message);
    }
}

// ============ СОХРАНЕНИЕ МОБА ============
document.getElementById('mobForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const data = {
        mob_id: document.getElementById('mobId').value.trim(),
        name: document.getElementById('name').value.trim(),
        type: document.getElementById('type').value.trim(),
        hp: parseInt(document.getElementById('hp').value) || 0,
        ac: parseInt(document.getElementById('ac').value) || 0,
        strength: parseInt(document.getElementById('strength').value) || 10,
        dexterity: parseInt(document.getElementById('dexterity').value) || 10,
        constitution: parseInt(document.getElementById('constitution').value) || 10,
        intelligence: parseInt(document.getElementById('intelligence').value) || 10,
        wisdom: parseInt(document.getElementById('wisdom').value) || 10,
        charisma: parseInt(document.getElementById('charisma').value) || 10,
        xp: parseInt(document.getElementById('xp').value) || 0,
        abilities: document.getElementById('abilities').value.trim(),
        description: document.getElementById('description').value.trim(),
    };

    if (!data.mob_id) {
        alert('Введите ID моба');
        return;
    }
    if (!data.name) {
        alert('Введите имя моба');
        return;
    }

    try {
        const response = await fetch('/api/save-mob', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(data)
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        alert('✅ Моб сохранён!');
        clearForm();
        loadMobs();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
});

// ============ УДАЛЕНИЕ МОБА ============
async function deleteMob(mobId) {
    if (!confirm(`Удалить моба ${mobId}?`)) return;
    
    try {
        const response = await fetch('/api/delete-mob', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ mob_id: mobId })
        });
        
        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }
        
        alert('✅ Моб удалён');
        loadMobs();
        clearForm();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
}

// ============ ОЧИСТКА ФОРМЫ ============
function clearForm() {
    document.getElementById('mobForm').reset();
    document.getElementById('editId').value = '';
    document.getElementById('mobId').disabled = false;
    document.getElementById('formTitle').textContent = 'Создать моба';
    document.getElementById('saveBtn').textContent = '💾 Сохранить';
    document.getElementById('hp').value = 10;
    document.getElementById('ac').value = 12;
    document.getElementById('strength').value = 10;
    document.getElementById('dexterity').value = 10;
    document.getElementById('constitution').value = 10;
    document.getElementById('intelligence').value = 10;
    document.getElementById('wisdom').value = 10;
    document.getElementById('charisma').value = 10;
    document.getElementById('xp').value = 0;
}

document.getElementById('clearBtn').addEventListener('click', clearForm);

// ============ ЗАГРУЗКА ============
loadMobs();