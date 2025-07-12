import * as ws from './websocket.js';
import * as notification from './notification.js';
import * as data from './data.js';

let allMessages = [];
let messageIndex = 0;
const BATCH_SIZE = 10;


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
        allMessages = await data.getChatMessages(id.replace('user-', '')) || [];
        messageIndex = allMessages.length;

        clearMessages();
        loadNextBatch();
        scrollToBottom();

        const box = document.getElementById('popupChatMessages');
        box.removeEventListener('scroll', callLoad); // avoid duplicates
        box.addEventListener('scroll', callLoad);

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
            throttleChatMessages()
            // sendMessage();
        } else {
            throttleTyping();
            // sendTypingNotification()

        }
    });

    // ChatWidget.addMessage('System', 'Chat is ready!', 'Just now', '🤖');
});

// Add message function - use this to add messages dynamically
export function addMessage(username, content, timestamp, avatar = null, toID) {
    if (content.length >= 100) {
        return;
    }
    const chatDiv = document.getElementById('popupChatWindow');
    if (!chatDiv.classList.contains('popup-active')) {
        console.log('here')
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
        console.log('here')
        displayTime = timestamp.toLocaleDateString('en-US', {
            year: 'numeric',
            month: 'long',
            day: 'numeric',
            hour: 'numeric',
            minute: '2-digit',
            hour12: true
        }).replace(', ', ' at ')
    }
    const Text = (text) => {
        const span = document.createElement("span");
        span.textContent = text;
        return span.outerHTML;
    };
    //edit this
    messageDiv.innerHTML = `
        <div class="popup-message-header">
        <div class="popup-user-avatar">${displayAvatar}</div>
        <div class="popup-user-info">
        <h4>${Text(username)}</h4>
        <p>${displayTime}</p>
        </div>
        </div>
        <div class="popup-message-content">${Text(content)}</div>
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

function loadNextBatch() {
    console.log('fucking')
    const box = document.getElementById('popupChatMessages');
    const start = Math.max(0, messageIndex - BATCH_SIZE);
    const batch = allMessages.slice(start, messageIndex);
    const scrollBefore = box.scrollHeight;

    for (let i = batch.length - 1; i >= 0; i--) {
        const msg = batch[i];
        const msgDiv = document.createElement('div');
        msgDiv.className = 'popup-message-item';
        // console.log(msg)
        const displayAvatar = msg.senderUsername.charAt(0).toUpperCase();
        const displayTimee = new Date(msg.time);
        // console.log(new Date(displayTime))
        const displayTime = displayTimee.toLocaleDateString('en-US', {
            timeZone: 'Africa/Accra',
            year: 'numeric',
            month: 'long',
            day: 'numeric',
            hour: 'numeric',
            minute: '2-digit',
            hour12: true
        }).replace(', ', ' at ');

        const Text = (text) => {
            const span = document.createElement("span");
            span.textContent = text;
            return span.outerHTML;
        };

        msgDiv.innerHTML = `
            <div class="popup-message-header">
                <div class="popup-user-avatar">${displayAvatar}</div>
                <div class="popup-user-info">
                    <h4>${Text(msg.senderUsername)}</h4>
                    <p>${displayTime}</p>
                </div>
            </div>
            <div class="popup-message-content">${Text(msg.message)}</div>
        `;
        box.prepend(msgDiv);
    }

    messageIndex = start;

    if (scrollBefore > 0) {
        box.scrollTop = box.scrollHeight - scrollBefore;
    }
}

function callLoad() {
    // console.log('fucking2')
    const box = document.getElementById('popupChatMessages');
    // console.log(box.scrollTop)
    if ((box.scrollTop <= 1) && messageIndex > 0) {
        throttledScrollLoader()
    }
}

const throttledScrollLoader = throttle(() => {
    loadNextBatch();
}, 1000);

const throttleChatMessages = throttle(() => {
    sendMessage();
}, 500);

const throttleTyping = throttle(() => {
    sendTypingNotification();
},500);


function getMessageCount() {
    const popupChatMessages = document.getElementById('popupChatMessages');
    return popupChatMessages.children.length;
}

function sendMessage() {
    const popupMessageInput = document.getElementById('popupMessageInput');
    const message = popupMessageInput.value.trim();
    const username = document.getElementById('username').textContent;
    if (message) {
        console.log('here')
        addMessage(username, message, new Date(Date.now()), 'sa');
        const data = {
            message: message,
            sento: document.querySelector('#popupChatWindow h3').dataset.id
        }
        ws.sendMessage('chat', data)
        popupMessageInput.value = '';
    }
}

export function throttle(fn, delay) {
    let lastCall = 0;
    return function (...args) {
        const now = Date.now();
        if (now - lastCall >= delay) {
            lastCall = now;
            fn(...args);
        }
    };
}


function sendTypingNotification() {
    console.log('test1');

    const popupMessageInput = document.getElementById('popupMessageInput');
    const username = document.getElementById('username').textContent;
    const recipientId = document.querySelector('#popupChatWindow h3').dataset.id;

    const data = {
        type: 'typing',
        username: username,
        sento: recipientId
    };
    ws.sendTypingnotification('typing', data);
}

let typingCount = 0;

export function showTypingNotification() {
    console.log('typing');
    const jaffar = document.getElementById('typing');
    
    
    typingCount++;
    jaffar.innerText = 'typing';
    
    setTimeout(() => {
        
        typingCount--;
               
        if (typingCount === 0) {
            jaffar.innerText = 'Online';
        }
    }, 2000);
}