// ========================================
// MASTER AUTH
// ========================================

async function login(event) {
    event.preventDefault();
    
    const code = document.getElementById('code').value;
    const errorDiv = document.getElementById('error');
    errorDiv.style.display = 'none';

    try {
        const response = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ code })
        });

        const data = await response.json();

        if (response.ok) {
            // Перенаправляем на URL, который вернул сервер
            // или используем роль для определения
            if (data.redirect) {
                window.location.href = data.redirect;
            } else if (data.role === 'admin') {
                window.location.href = '/';
            } else {
                window.location.href = '/players';
            }
        } else {
            errorDiv.textContent = data.error || 'Неверный код';
            errorDiv.style.display = 'block';
        }
    } catch (err) {
        errorDiv.textContent = 'Ошибка соединения';
        errorDiv.style.display = 'block';
    }
}

document.addEventListener('DOMContentLoaded', function() {
    const codeInput = document.getElementById('code');
    if (codeInput) {
        codeInput.addEventListener('input', function(e) {
            this.value = this.value.replace(/\D/g, '').slice(0, 5);
        });
    }
});