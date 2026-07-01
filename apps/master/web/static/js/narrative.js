// ========================================
// НАРАТИВ — РЕДАКТОР
// ========================================

let uploadedImages = [];
let currentNarrativeId = 0;
let narratives = [];
let sections = [];
let sectionIdCounter = 1;
let lastShownSectionId = 0;

// ============ РАБОТА С СЕКЦИЯМИ ============

function addSection(title = '', text = '', image = '') {
    const id = sectionIdCounter++;
    sections.push({ id, title, text, image });
    renderSections();
    updatePreview();
    updateNextButton();
}

function removeSection(id) {
    if (sections.length <= 1) {
        alert('Должна быть хотя бы одна секция');
        return;
    }
    if (!confirm('Удалить эту секцию?')) return;
    sections = sections.filter(s => s.id !== id);
    renderSections();
    updatePreview();
    updateNextButton();
}

function updateSection(id, field, value) {
    const section = sections.find(s => s.id === id);
    if (section) {
        section[field] = value;
        if (field === 'text' || field === 'image' || field === 'title') {
            updateSectionPreview(id);
            updatePreview();
        }
    }
}

function updateSectionPreview(id) {
    const section = sections.find(s => s.id === id);
    if (!section) return;
    const preview = document.getElementById(`preview_${id}`);
    if (preview) {
        let html = '';
        if (section.title) html += `<strong>${section.title}</strong><br>`;
        if (section.text) html += section.text.substring(0, 100) + (section.text.length > 100 ? '...' : '');
        if (section.image) html += `<br><img src="${section.image}" style="max-height:40px;">`;
        preview.innerHTML = html || '<span style="color:#444;">Пусто</span>';
    }
}

function renderSections() {
    const container = document.getElementById('sectionsContainer');
    if (!container) return;

    if (sections.length === 0) {
        container.innerHTML = `<div class="text-muted" style="text-align:center; padding:20px;">Нет секций. Добавьте первую!</div>`;
        return;
    }

    container.innerHTML = sections.map((s, index) => `
        <div class="section-editor">
            <div class="section-header">
                <span class="section-number">📖 Секция ${index + 1}</span>
                <button class="remove-section" onclick="removeSection(${s.id})">✕</button>
            </div>

            <div class="form-group" style="margin-bottom:8px;">
                <label style="font-size:12px; color:#666;">Заголовок (опционально)</label>
                <input type="text" value="${escapeHtml(s.title || '')}" 
                       onchange="updateSection(${s.id}, 'title', this.value)"
                       placeholder="Заголовок секции" style="padding:6px 10px; font-size:13px;">
            </div>

            <div class="form-group" style="margin-bottom:8px;">
                <label style="font-size:12px; color:#666;">Текст (HTML)</label>
                <textarea onchange="updateSection(${s.id}, 'text', this.value)" 
                          placeholder="Введите текст секции...">${escapeHtml(s.text || '')}</textarea>
            </div>

            <div class="section-image">
                <input type="text" value="${escapeHtml(s.image || '')}" 
                       onchange="updateSection(${s.id}, 'image', this.value)"
                       placeholder="URL картинки (или вставьте из списка ниже)">
                ${s.image ? `<div class="image-preview"><img src="${s.image}" alt="preview" onerror="this.style.display='none'"></div>` : ''}
                <button class="btn-upload" style="padding:4px 12px; font-size:12px;" 
                        onclick="insertImageToSection(${s.id})">🖼️ Выбрать</button>
            </div>

            <div class="section-preview-container">
                <div style="font-size:12px; color:#666; margin-bottom:4px;">Превью:</div>
                <div id="preview_${s.id}" class="section-preview"></div>
            </div>
        </div>
    `).join('');

    sections.forEach(s => updateSectionPreview(s.id));
}

function escapeHtml(text) {
    if (!text) return '';
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function insertImageToSection(sectionId) {
    if (uploadedImages.length === 0) {
        alert('Сначала загрузите картинки через зону перетаскивания');
        return;
    }

    const imageUrls = uploadedImages.map(img => img.url);
    const choices = imageUrls.map((url, i) => `${i+1}. ${url}`).join('\n');
    const choice = prompt(`Выберите картинку (введите номер):\n${choices}`);
    if (choice) {
        const index = parseInt(choice) - 1;
        if (index >= 0 && index < imageUrls.length) {
            updateSection(sectionId, 'image', imageUrls[index]);
            renderSections();
            updatePreview();
        } else {
            alert('Неверный номер');
        }
    }
}

// ============ ЗАГРУЗКА КАРТИНОК ============

async function loadImages() {
    try {
        const response = await fetch('/api/narrative/images');
        if (!response.ok) throw new Error('Ошибка загрузки');
        const data = await response.json();
        uploadedImages = data.images || [];
        renderImages();
    } catch (err) {
        console.error('Ошибка загрузки картинок:', err);
        const list = document.getElementById('imageList');
        if (list) list.innerHTML = `<span class="text-muted">❌ Ошибка загрузки</span>`;
    }
}

function renderImages() {
    const list = document.getElementById('imageList');
    if (!list) return;

    if (uploadedImages.length === 0) {
        list.innerHTML = '<span class="text-muted">Нет загруженных картинок</span>';
        return;
    }

    list.innerHTML = uploadedImages.map(img => `
        <div class="image-item" onclick="insertImageToEditor('${img.url}')" title="Нажмите для вставки в текущую секцию">
            <img src="${img.url}" alt="${img.filename}">
            <button class="remove-img" onclick="event.stopPropagation(); deleteImage('${img.url}')">✕</button>
        </div>
    `).join('');
}

function insertImageToEditor(url) {
    if (sections.length === 0) {
        addSection('', '', url);
        return;
    }
    const lastSection = sections[sections.length - 1];
    const imgHtml = `<img src="${url}" alt="Image" style="max-width:100%; border-radius:8px; margin:10px 0;">`;
    const currentText = lastSection.text || '';
    updateSection(lastSection.id, 'text', currentText + '\n' + imgHtml);
    renderSections();
    updatePreview();
}

// ============ ЗАГРУЗКА ФАЙЛА ============

document.addEventListener('DOMContentLoaded', function() {
    const fileInput = document.getElementById('fileInput');
    if (fileInput) {
        fileInput.addEventListener('change', async function(e) {
            const files = this.files;
            for (const file of files) {
                await uploadFile(file);
            }
            this.value = '';
        });
    }

    const dropZone = document.getElementById('dropZone');
    if (dropZone) {
        dropZone.addEventListener('dragover', function(e) {
            e.preventDefault();
            this.classList.add('dragover');
        });
        dropZone.addEventListener('dragleave', function(e) {
            e.preventDefault();
            this.classList.remove('dragover');
        });
        dropZone.addEventListener('drop', function(e) {
            e.preventDefault();
            this.classList.remove('dragover');
            const files = e.dataTransfer.files;
            for (const file of files) {
                if (file.type.startsWith('image/')) {
                    uploadFile(file);
                }
            }
        });
        dropZone.addEventListener('click', function() {
            const input = document.getElementById('fileInput');
            if (input) input.click();
        });
    }

    // Добавляем первую секцию по умолчанию
    addSection('', '<p>Введите текст первой секции...</p>', '');
    loadNarratives();
    loadImages();
    updateStatus(false);
    updateNextButton();
});

function updateNextButton() {
    const btn = document.querySelector('.btn-success');
    if (!btn) return;
    
    const total = sections.length;
    if (total === 0) {
        btn.textContent = '📢 Нет секций';
        btn.disabled = true;
        return;
    }
    
    // Находим следующую непоказанную секцию
    let shownCount = 0;
    for (const s of sections) {
        if (s.id <= lastShownSectionId) {
            shownCount++;
        }
    }
    
    if (shownCount >= total) {
        btn.textContent = '✅ Все секции показаны';
        btn.disabled = true;
        btn.style.opacity = '0.5';
    } else {
        btn.textContent = `📢 Показать следующую секцию (${shownCount + 1}/${total})`;
        btn.disabled = false;
        btn.style.opacity = '1';
    }
}

async function uploadFile(file) {
    const formData = new FormData();
    formData.append('image', file);

    try {
        const response = await fetch('/api/narrative/upload', {
            method: 'POST',
            body: formData
        });

        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }

        const data = await response.json();
        uploadedImages.push({ url: data.url, filename: data.filename });
        renderImages();
        insertImageToEditor(data.url);
    } catch (err) {
        alert('Ошибка загрузки: ' + err.message);
    }
}

// ============ УДАЛЕНИЕ КАРТИНКИ ============

async function deleteImage(url) {
    if (!confirm('Удалить картинку?')) return;

    try {
        const response = await fetch('/api/narrative/delete-image', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ url })
        });

        if (!response.ok) throw new Error('Ошибка удаления');

        uploadedImages = uploadedImages.filter(img => img.url !== url);
        renderImages();
    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
}

// ============ ОБНОВЛЕНИЕ ПРЕДПРОСМОТРА ============

function updatePreview() {
    const preview = document.getElementById('previewContent');
    if (!preview) return;

    if (sections.length === 0) {
        preview.innerHTML = `
            <p style="color: #666; text-align: center; padding: 40px 0;">
                Добавьте секции в редакторе<br>
                <span style="font-size: 13px;">Предпросмотр появится здесь</span>
            </p>
        `;
        return;
    }

    let html = '';
    sections.forEach((s, index) => {
        html += `<div style="border-bottom: 1px solid #1a1a2e; padding-bottom: 15px; margin-bottom: 15px;">`;
        if (s.title) html += `<h3>${s.title}</h3>`;
        if (s.text) html += s.text;
        if (s.image) html += `<img src="${s.image}" alt="Image" style="max-width:100%; border-radius:8px; margin:10px 0;">`;
        html += `<div style="color:#444; font-size:12px; margin-top:6px;">📖 Секция ${index + 1}</div>`;
        html += `</div>`;
    });

    preview.innerHTML = html;
}

// ============ ПОЛУЧИТЬ JSON ДЛЯ СОХРАНЕНИЯ ============

function getSectionsJSON() {
    const data = {
        sections: sections.map(s => ({
            id: s.id,
            title: s.title || '',
            text: s.text || '',
            image: s.image || '',
            delay: 0
        }))
    };
    return JSON.stringify(data);
}

// ============ СОХРАНЕНИЕ ============

async function saveNarrative() {
    const titleInput = document.getElementById('narrativeTitle');
    const isActiveCheckbox = document.getElementById('isActive');

    if (!titleInput) {
        alert('Ошибка: не найден элемент narrativeTitle');
        return;
    }

    const title = titleInput.value.trim();
    const isActive = isActiveCheckbox ? isActiveCheckbox.checked : false;

    if (!title) {
        alert('Введите заголовок');
        return;
    }

    if (sections.length === 0) {
        alert('Добавьте хотя бы одну секцию');
        return;
    }

    const content = getSectionsJSON();

    try {
        const response = await fetch('/api/narrative/save', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                id: currentNarrativeId,
                title: title,
                content: content,
                is_active: isActive
            })
        });

        if (!response.ok) {
            const err = await response.text();
            alert('❌ Ошибка сервера: ' + err);
            return;
        }

        const result = await response.json();
        console.log('Server response:', result);

        alert('✅ Наратив сохранён!');
        loadNarratives();
        updateStatus(isActive);

        if (currentNarrativeId === 0) {
            sections = [];
            sectionIdCounter = 1;
            lastShownSectionId = 0;
            renderSections();
            updatePreview();
            updateNextButton();
        }
    } catch (err) {
        console.error('Fetch error:', err);
        alert('❌ Ошибка соединения: ' + err.message);
    }
}

async function saveNarrativeAsNew() {
    const titleInput = document.getElementById('narrativeTitle');
    if (!titleInput) {
        alert('Ошибка: не найден элемент narrativeTitle');
        return;
    }

    const title = titleInput.value.trim();

    if (!title) {
        alert('Введите заголовок');
        return;
    }

    if (sections.length === 0) {
        alert('Добавьте хотя бы одну секцию');
        return;
    }

    const content = getSectionsJSON();

    try {
        const response = await fetch('/api/narrative/save', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                id: 0,
                title: title + ' (копия)',
                content: content,
                is_active: false
            })
        });

        if (!response.ok) {
            const err = await response.text();
            throw new Error(err);
        }

        alert('✅ Создана копия наратива!');
        loadNarratives();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
}

// ============ ЗАГРУЗКА НАРАТИВА ============

async function loadNarrative(id) {
    try {
        const response = await fetch(`/api/narratives/${id}`);
        if (!response.ok) throw new Error('Ошибка загрузки');
        const n = await response.json();

        currentNarrativeId = n.id;
        document.getElementById('narrativeTitle').value = n.title;
        document.getElementById('isActive').checked = n.is_active;
        document.getElementById('editId').textContent = `(ID: ${n.id})`;
        document.getElementById('editId').style.display = 'inline';
        document.getElementById('deleteBtn').style.display = 'inline-block';

        try {
            const data = JSON.parse(n.content);
            sections = data.sections || [];
            if (sections.length === 0) {
                sections = [{ id: sectionIdCounter++, title: '', text: n.content || '', image: '' }];
            }
            const maxId = sections.reduce((max, s) => Math.max(max, s.id), 0);
            sectionIdCounter = maxId + 1;
        } catch (e) {
            sections = [{ id: sectionIdCounter++, title: '', text: n.content || '', image: '' }];
        }

        lastShownSectionId = 0;
        renderSections();
        updatePreview();
        updateStatus(n.is_active);
        renderNarratives(narratives);
        updateNextButton();
        window.scrollTo({ top: 0, behavior: 'smooth' });
    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
}

// ============ ЗАГРУЗКА СПИСКА ============

async function loadNarratives() {
    try {
        const response = await fetch('/api/narratives');
        if (!response.ok) throw new Error('Ошибка загрузки');
        narratives = await response.json();
        renderNarratives(narratives);
        const count = document.getElementById('narrativeCount');
        if (count) count.textContent = `(${narratives.length})`;
    } catch (err) {
        const list = document.getElementById('narrativeList');
        if (list) {
            list.innerHTML = `<div class="empty-state">❌ Ошибка загрузки</div>`;
        }
    }
}

function renderNarratives(narratives) {
    const list = document.getElementById('narrativeList');
    if (!list) return;

    if (narratives.length === 0) {
        list.innerHTML = `<div class="empty-state">📭 Нет наративов. Создайте первый!</div>`;
        return;
    }

    list.innerHTML = narratives.map(n => `
        <div class="narrative-item ${n.id === currentNarrativeId ? 'active-item' : ''}" 
             onclick="loadNarrative(${n.id})">
            <div class="info">
                <strong>${escapeHtml(n.title)}</strong>
                <span class="status-badge ${n.is_active ? 'active' : 'inactive'}">
                    ${n.is_active ? '✅ Активен' : '⏸️ Неактивен'}
                </span>
                <br>
                <small>${n.updated || n.created}</small>
            </div>
            <div class="actions">
                ${!n.is_active ? `
                    <button class="btn-activate" onclick="event.stopPropagation(); activateNarrative(${n.id})">✅ Активировать</button>
                ` : `
                    <button class="btn-deactivate" onclick="event.stopPropagation(); deactivateNarrative(${n.id})">⏸️ Деактивировать</button>
                `}
                <button class="btn-edit" onclick="event.stopPropagation(); loadNarrative(${n.id})">✏️</button>
                <button class="btn-delete" onclick="event.stopPropagation(); deleteNarrativeById(${n.id})">🗑️</button>
            </div>
        </div>
    `).join('');
}

// ============ АКТИВИРОВАТЬ / ДЕАКТИВИРОВАТЬ ============

async function activateNarrative(id) {
    const n = narratives.find(x => x.id === id);
    if (!n) return;

    try {
        const response = await fetch('/api/narrative/save', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                id: id,
                title: n.title,
                content: n.content,
                is_active: true
            })
        });

        if (!response.ok) throw new Error('Ошибка');

        loadNarratives();
        if (currentNarrativeId === id) {
            document.getElementById('isActive').checked = true;
            updateStatus(true);
        }
    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
}

async function deactivateNarrative(id) {
    const n = narratives.find(x => x.id === id);
    if (!n) return;

    try {
        const response = await fetch('/api/narrative/save', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                id: id,
                title: n.title,
                content: n.content,
                is_active: false
            })
        });

        if (!response.ok) throw new Error('Ошибка');

        loadNarratives();
        if (currentNarrativeId === id) {
            document.getElementById('isActive').checked = false;
            updateStatus(false);
        }
    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
}

// ============ УДАЛЕНИЕ ============

async function deleteNarrative() {
    if (!currentNarrativeId) return;
    if (!confirm('Удалить этот наратив?')) return;

    try {
        const response = await fetch('/api/narrative/delete', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ id: currentNarrativeId })
        });

        if (!response.ok) throw new Error('Ошибка удаления');

        alert('✅ Наратив удалён');
        sections = [];
        sectionIdCounter = 1;
        lastShownSectionId = 0;
        renderSections();
        updatePreview();
        loadNarratives();
        document.getElementById('editId').style.display = 'none';
        document.getElementById('deleteBtn').style.display = 'none';
        currentNarrativeId = 0;
        updateNextButton();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
}

async function deleteNarrativeById(id) {
    if (!confirm('Удалить этот наратив?')) return;

    try {
        const response = await fetch('/api/narrative/delete', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ id: id })
        });

        if (!response.ok) throw new Error('Ошибка удаления');

        if (currentNarrativeId === id) {
            sections = [];
            sectionIdCounter = 1;
            lastShownSectionId = 0;
            renderSections();
            updatePreview();
            currentNarrativeId = 0;
            document.getElementById('editId').style.display = 'none';
            document.getElementById('deleteBtn').style.display = 'none';
            updateNextButton();
        }
        loadNarratives();
    } catch (err) {
        alert('❌ Ошибка: ' + err.message);
    }
}

// ============ ОБНОВЛЕНИЕ СТАТУСА ============

function updateStatus(isActive) {
    const status = document.getElementById('activeStatus');
    if (!status) return;

    if (isActive) {
        status.innerHTML = '<span class="status-badge active">✅ Активен</span>';
    } else {
        status.innerHTML = '<span class="status-badge inactive">⏸️ Неактивен</span>';
    }
}

// ============ ПОКАЗАТЬ СЛЕДУЮЩУЮ СЕКЦИЮ ИГРОКАМ ============

async function showSectionToPlayers() {
    // Находим следующую секцию для показа
    let nextSection = null;
    
    if (lastShownSectionId === 0) {
        if (sections.length === 0) {
            alert('Нет секций для показа');
            return;
        }
        nextSection = sections[0];
    } else {
        let found = false;
        for (const s of sections) {
            if (found) {
                nextSection = s;
                break;
            }
            if (s.id === lastShownSectionId) {
                found = true;
            }
        }
        if (!nextSection) {
            alert('✅ Все секции уже показаны игрокам!');
            return;
        }
    }

    if (!nextSection) {
        alert('Нет секций для показа');
        return;
    }

    try {
        const response = await fetch('/api/narrative/next', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ section_id: nextSection.id })
        });

        const data = await response.json();

        if (!data.success) {
            if (data.finished) {
                alert('✅ Все секции уже показаны игрокам!');
            } else {
                alert(data.message || 'Ошибка');
            }
            return;
        }

        lastShownSectionId = nextSection.id;

        const preview = document.getElementById('previewContent');
        const sectionHtml = renderSectionHtml(nextSection);
        const container = document.createElement('div');
        container.className = 'section-container';
        container.innerHTML = sectionHtml;
        preview.appendChild(container);

        updateNextButton();

        const total = sections.length;
        const shownCount = sections.filter(s => s.id <= lastShownSectionId).length;
        const progress = Math.round((shownCount / total) * 100);

        alert(`✅ Секция "${nextSection.title || 'Секция ' + nextSection.id}" показана игрокам! (${progress}%)`);
        loadNarratives();

    } catch (err) {
        alert('Ошибка: ' + err.message);
    }
}

function renderSectionHtml(section) {
    let html = '';
    if (section.title) {
        html += `<h3>${section.title}</h3>`;
    }
    if (section.text) {
        html += section.text;
    }
    if (section.image) {
        html += `<img src="${section.image}" alt="Image" style="max-width:100%; border-radius:8px; margin:10px 0;">`;
    }
    html += `<div style="color:#2ecc71; font-size:11px; margin-top:4px;">✅ Показана игрокам (секция ${section.id})</div>`;
    return html;
}