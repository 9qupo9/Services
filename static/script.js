function toggleNav() {
    const dropdown = document.getElementById('navDropdown');
    dropdown.classList.toggle('open');
}

document.addEventListener('click', function(event) {
    const dropdown = document.getElementById('navDropdown');
    if (!dropdown.contains(event.target)) {
        dropdown.classList.remove('open');
    }
});

function copyText(text) {
    navigator.clipboard.writeText(text).then(function() {
        showNotification();
    }).catch(function(err) {
        console.error('Ошибка копирования: ', err);
        fallbackCopy(text);
    });
}

function fallbackCopy(text) {
    const textArea = document.createElement('textarea');
    textArea.value = text;
    document.body.appendChild(textArea);
    textArea.select();
    try {
        document.execCommand('copy');
        showNotification();
    } catch (err) {
        console.error('Fallback копирование не удалось: ', err);
    }
    document.body.removeChild(textArea);
}

function showNotification() {
    const notification = document.getElementById('notification');
    notification.style.display = 'block';
    setTimeout(function() {
        notification.style.display = 'none';
    }, 2000);
}