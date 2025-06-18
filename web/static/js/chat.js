

export function openChat(id, isOpen = false) {
    // console.log('clicked2')
    const popupChatTrigger = document.getElementById(id);
    const popupChatWindow = document.getElementById('popupChatWindow');
    const popupMessageInput = document.getElementById('popupMessageInput');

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

        document.getElementById('popupChatWindow').innerHTML = `
        <div class="popup-chat-header" id="popupChatHeader">
                        <h3>${username}</h3>
                        <p>real time chat</p>
                    </div>

                    <div class="popup-chat-messages" id="popupChatMessages">
                        <div class="popup-message-item">
                            <div class="popup-message-header">
                                <div class="popup-user-avatar">AI</div>
                                <div class="popup-user-info">
                                    <h4>ChatBot</h4>
                                    <p>Just now</p>
                                </div>
                            </div>
                            <div class="popup-message-content">
                                Welcome to the chat! How can I help you today?
                            </div>
                        </div>
                    </div>

                    <div class="popup-chat-input">
                        <div class="popup-input-container">
                            <input type="text" id="popupMessageInput" placeholder="Post a comment">
                            <button class="popup-send-btn" id="popupSendBtn">
                                <svg viewBox="0 0 24 24">
                                    <path d="M2.01 21L23 12 2.01 3 2 10l15 2-15 2z" />
                                </svg>
                            </button>
                        </div>
                    </div>`;
        window.ChatWidget.addMessage('System', 'Chat is ready!', 'Just now', '🤖');
        // console.log('here')
        popupChatTrigger.classList.add('popup-active');
        popupChatWindow.classList.add('popup-active');
        popupMessageInput.focus();
        // scrollToBottom();
        window.ChatWidget.scrollToBottom();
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
    const popupChatTrigger = document.getElementById('popupChatTrigger');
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

    // Add message function - use this to add messages dynamically
    function addMessage(username, content, timestamp, avatar = null, isCurrentUser = false) {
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

    // Scroll to bottom of chat
    function scrollToBottom() {
        const popupChatMessages = document.getElementById('popupChatMessages');
        popupChatMessages.scrollTop = popupChatMessages.scrollHeight;
    }

    // Get message count
    function getMessageCount() {
        const popupChatMessages = document.getElementById('popupChatMessages');
        return popupChatMessages.children.length;
    }

    // Toggle chat popup
    // popupChatTrigger.addEventListener('click', function () {
    //     isOpen = !isOpen;
    //     if (isOpen) {
    //         popupChatTrigger.classList.add('popup-active');
    //         popupChatWindow.classList.add('popup-active');
    //         popupMessageInput.focus();
    //         scrollToBottom();
    //     } else {
    //         popupChatTrigger.classList.remove('popup-active');
    //         popupChatWindow.classList.remove('popup-active');
    //     }
    // });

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

    // Send message function
    function sendMessage() {
        const message = popupMessageInput.value.trim();
        if (message) {
            // Trigger custom event that you can listen to
            const sendEvent = new CustomEvent('chatMessageSend', {
                detail: { message: message }
            });
            document.dispatchEvent(sendEvent);

            popupMessageInput.value = '';
        }
    }

    // Event listeners
    popupSendBtn.addEventListener('click', sendMessage);

    popupMessageInput.addEventListener('keypress', function (e) {
        if (e.key === 'Enter') {
            sendMessage();
        }
    });

    // Close chat when clicking outside
    // document.addEventListener('click', function (e) {
    //     if (popupChatWindow.classList.contains('popup-active') &&
    //     !e.target.id.startsWith('user-')) {
    //     // isOpen = false;
    //     console.log('here123')
    //     popupChatTrigger.classList.remove('popup-active');
    //     popupChatWindow.classList.remove('popup-active');

    // }
    // });

    // Expose functions globally for easy access
    window.ChatWidget = {
        addMessage: addMessage,
        scrollToBottom: scrollToBottom,
        clearMessages: clearMessages,
        getMessageCount: getMessageCount,
        open: function () {
            if (!isOpen) {
                popupChatTrigger.click();
            }
        },
        close: function () {
            if (isOpen) {
                popupChatTrigger.click();
            }
        }
    };

    // Example usage (remove this in production)

    ChatWidget.addMessage('System', 'Chat is ready!', 'Just now', '🤖');
});