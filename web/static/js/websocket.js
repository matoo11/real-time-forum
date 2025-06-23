import * as render from './render.js';
import * as chat from './chat.js';
import * as notification from './notification.js';

let ws;

export function initWebSocket() {
    console.log('fuck')
    ws = new WebSocket('/api/ws');

    ws.onopen = function () {
        console.log('Connected');
    };

    ws.onmessage = function (event) {
        const msg = JSON.parse(event.data);

        if (msg.type === 'onlineUsers') {
            render.renderOnlineUsers(msg.data)
            console.log(msg.data)
        } else if (msg.type === 'chat') {
            const username = document.querySelector('#popupChatWindow h3').textContent
            const message = msg.data.message;
            const openedID = document.querySelector('#popupChatWindow h3').dataset.id
            console.log("opened: " + openedID)
            console.log(openedID === String(msg.data.senderID))
            if (openedID === String(msg.data.senderID)) {
                console.log('worked')
                chat.addMessage(username, message, 'Just now', 'sa');
            } else {
                notification.showNotification(msg.data.senderUsername, message, "catigorie")
            }
            

        } else {
            console.log('else')
        }
    };

    // Usage
    setTimeout(() => {
        sendMessage('chat', 'Hello!');
        sendMessage('orders', { action: 'get_status' });
    }, 1000);
}

export function sendMessage(type, data) {
    
    console.log('sent')
    
    ws.send(JSON.stringify({ type: type, data: data }));
}