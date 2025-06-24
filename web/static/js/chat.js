import * as ws from './websocket.js';
import * as notification from './notification.js';
import * as data from './data.js';

export async function openChat(id, isOpen = false) {
    // console.log('clicked2')
    const popupChatTrigger = document.getElementById(id);
    const popupChatWindow = document.getElementById('popupChatWindow');
    const popupMessageInput = document.getElementById('popupMessageInput');
    clearMessages()
    // console.log(isOpen)
    isOpen = !isOpen;
    // console.log(isOpen)
    if (isOpen) {

        // Get JD
        const avatarDiv = popupChatTrigger.querySelector('.user-avatar');
        const avatar = avatarDiv.childNodes[0].nodeValue.trim();

        // Get username (remove avatar then read)
        const clone = popupChatTrigger.cloneNode(true);
        clone.querySelector('.user-avatar')?.remove();
        const username = clone.textContent.trim();
        document.querySelector('#popupChatWindow h3').textContent = username;
        document.querySelector('#popupChatWindow h3').dataset.id = id.replace('user-', '');

        if (id.replace('user-', '') === document.querySelector('header').dataset.id) {
            console.log('worked')
            popupChatTrigger.classList.remove('popup-active');
            popupChatWindow.classList.remove('popup-active');
            notification.showNotification("System", "you cannot message yourself", "SY")
            return
        }

        // addMessage('System', 'Chat is ready!', 'Just now', 'sa');

        popupChatTrigger.classList.add('popup-active');
        popupChatWindow.classList.add('popup-active');
        popupMessageInput.focus();
        const messages = await data.getChatMessages(id.replace('user-', ''));
        for (let i = 0; i < messages?.length; i++) {
            console.log(messages[i].senderUsername)
            addMessage(messages[i].senderUsername, messages[i].message, 'just now', 'av', messages[i].recieverID)
        }
        scrollToBottom();
    } else {
        popupChatTrigger.classList.remove('popup-active');
        popupChatWindow.classList.remove('popup-active');
    }


}

export function closeChat(id) {
    const popupChatTrigger = document.getElementById('popupChatTrigger');
    const popupChatWindow = document.getElementById('popupChatWindow');
    if (
        !popupChatWindow.contains(id) &&
        !popupChatTrigger.contains(id)) {

        popupChatTrigger.classList.remove('popup-active');
        popupChatWindow.classList.remove('popup-active');
    }

}

document.addEventListener('DOMContentLoaded', function () {
    // const popupChatTrigger = document.getElementById('popupChatTrigger');
    const popupChatWindow = document.getElementById('popupChatWindow');
    const popupChatHeader = document.getElementById('popupChatHeader');
    const popupChatMessages = document.getElementById('popupChatMessages');
    const popupMessageInput = document.getElementById('popupMessageInput');
    const popupSendBtn = document.getElementById('popupSendBtn');

    // let isOpen = false;
    let isDragging = false;
    let dragOffset = { x: 0, y: 0 };

    // Clear initial static content
    popupChatMessages.innerHTML = '';

    // Make chat draggable
    popupChatHeader.addEventListener('mousedown', function (e) {
        isDragging = true;
        popupChatWindow.classList.add('popup-dragging');
        const rect = popupChatWindow.getBoundingClientRect();
        dragOffset.x = e.clientX - rect.left;
        dragOffset.y = e.clientY - rect.top;

        document.addEventListener('mousemove', handleDrag);
        document.addEventListener('mouseup', stopDrag);
    });

    function handleDrag(e) {
        if (!isDragging) return;

        let newX = e.clientX - dragOffset.x;
        let newY = e.clientY - dragOffset.y;

        const maxX = window.innerWidth - popupChatWindow.offsetWidth;
        const maxY = window.innerHeight - popupChatWindow.offsetHeight;

        newX = Math.max(0, Math.min(newX, maxX));
        newY = Math.max(0, Math.min(newY, maxY));

        popupChatWindow.style.left = newX + 'px';
        popupChatWindow.style.top = newY + 'px';
        popupChatWindow.style.right = 'auto';
        popupChatWindow.style.bottom = 'auto';
    }

    function stopDrag() {
        isDragging = false;
        popupChatWindow.classList.remove('popup-dragging');
        document.removeEventListener('mousemove', handleDrag);
        document.removeEventListener('mouseup', stopDrag);
    }

    // Event listeners
    popupSendBtn.addEventListener('click', sendMessage);

    popupMessageInput.addEventListener('keypress', function (e) {
        if (e.key === 'Enter') {
            sendMessage();
        }
    });

    // ChatWidget.addMessage('System', 'Chat is ready!', 'Just now', '🤖');
});

// Add message function - use this to add messages dynamically
export function addMessage(username, content, timestamp, avatar = null, toID) {
    const chatDiv = document.getElementById('popupChatWindow');
    if (!chatDiv.classList.contains('popup-active')) {
        notification.showNotification(username, content, "av");
        return;
    }
    const messageDiv = document.createElement('div');
    const popupChatMessages = document.getElementById('popupChatMessages');
    messageDiv.className = 'popup-message-item';

    // Use initials if no avatar provided
    const displayAvatar = avatar || username.charAt(0).toUpperCase();

    // Format timestamp if it's a Date object
    let displayTime = timestamp;
    if (timestamp instanceof Date) {
        displayTime = timestamp.toLocaleDateString('en-US', {
            month: 'long',
            day: 'numeric',
            year: 'numeric',
            hour: 'numeric',
            minute: '2-digit',
            hour12: true
        }).toLowerCase().replace(/(\d+:\d+)\s*(am|pm)/, '$1$2');
    }

    messageDiv.innerHTML = `
        <div class="popup-message-header">
        <div class="popup-user-avatar">${displayAvatar}</div>
        <div class="popup-user-info">
        <h4>${username}</h4>
        <p>${displayTime}</p>
        </div>
        </div>
        <div class="popup-message-content">${content}</div>
        `;

    popupChatMessages.appendChild(messageDiv);
    scrollToBottom();
    // console.log('arrived')
    return messageDiv;
}

// Clear all messages
function clearMessages() {
    const popupChatMessages = document.getElementById('popupChatMessages');
    popupChatMessages.innerHTML = '';
}

function scrollToBottom() {
    const popupChatMessages = document.getElementById('popupChatMessages');
    popupChatMessages.scrollTop = popupChatMessages.scrollHeight;
}

function getMessageCount() {
    const popupChatMessages = document.getElementById('popupChatMessages');
    return popupChatMessages.children.length;
}

function sendMessage() {
    const popupMessageInput = document.getElementById('popupMessageInput');
    const message = popupMessageInput.value.trim();
    const username = document.getElementById('username').textContent;
    if (message) {
        addMessage(username, message, 'Just now', 'sa');
        const data = {
            message: message,
            sento: document.querySelector('#popupChatWindow h3').dataset.id
        }
        ws.sendMessage('chat', data)
        popupMessageInput.value = '';
    }
}