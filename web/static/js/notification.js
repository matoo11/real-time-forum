let notificationTimeout;

export function showNotification(username, message, category, avatarText = "av") {
    const popup = document.getElementById('notificationPopup');
    const avatar = document.getElementById('notificationAvatar');
    const user = document.getElementById('notificationUser');
    const time = document.getElementById('notificationTime');
    const msg = document.getElementById('notificationMessage');
    

    // Set content
    avatar.textContent = avatarText || username.substring(0, 2).toUpperCase();
    user.textContent = username;
    msg.textContent = message;
    

    const now = new Date();
    time.textContent = now.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });

    // Show popup
    popup.classList.add('show');

    // Clear existing timeout
    if (notificationTimeout) {
        clearTimeout(notificationTimeout);
    }

    // Auto hide after 5 seconds
    notificationTimeout = setTimeout(() => {
        hideNotification();
    }, 5000);
}

export function hideNotification() {
    const popup = document.getElementById('notificationPopup');
    popup.classList.remove('show');

    if (notificationTimeout) {
        clearTimeout(notificationTimeout);
    }
}

// Example usage with different notifications
// setTimeout(() => {
//     showNotification('sayedSadiq', 'Just posted in Gaming category', 'Gaming', 'SS');
// }, 2000);

// setTimeout(() => {
//     showNotification('ralhalwa', 'Liked your post in Sport', 'Sport', 'RA');
// }, 4000);