import * as render from './render.js';
import * as chat from './chat.js';
import * as notification from './notification.js';

let ws;

export function initWebSocket() {
    console.log('fuck')
    ws = new WebSocket('/api/ws');

    ws.onopen = function () {
        console.log('Websocket Connected Successfully');
    };

    ws.onmessage = function (event) {
        const msg = JSON.parse(event.data);

        if (msg.type === 'onlineUsers') {
            render.renderOnlineUsers(msg.data)
            // console.log(msg.data)
        } else if (msg.type === 'chat') {
            const username = document.querySelector('#popupChatWindow h3').textContent
            const message = msg.data.message;
            if (String(message) === "user is not online") {
                chat.closeChat();
            }
            const time = new Date(Date.now());
            const openedID = document.querySelector('#popupChatWindow h3').dataset.id
            // console.log("opened: " + openedID)
            // console.log(openedID === String(msg.data.senderID))
            if (openedID === String(msg.data.senderID)) {
                console.log('worked')
                chat.addMessage(username, message, time, 'sa');
            } else {
                notification.showNotification(msg.data.senderUsername, message)
            }
            

        } else if (msg.type === 'typing') {
            const username = document.querySelector('#popupChatWindow h3').textContent
            
            const openedID = document.querySelector('#popupChatWindow h3').dataset.id
            console.log("opened: " + openedID)
            console.log(openedID === String(msg.data.senderID))
            if (openedID === String(msg.data.senderID)) {
                console.log('worked')
                chat.showTypingNotification();
            }
        } else {
            console.log('else')
        }
    };

    ws.onclose = (e) => {
        console.log('Websocket disconnected')
        document.getElementsByClassName('sidebar-logo').innerText = 'Websocket disconnected'
        // location.reload();
        render.errorPage('Undifined', 'Websocket disconnected')
    }

    ws.onerror = (e) => {
        render.errorPage('undefined', 'Websocket error')
    }

    // Usage
    // setTimeout(() => {
        // sendMessage('chat', 'Hello!');
        // sendMessage('orders', { action: 'get_status' });
    // }, 1000);
}

export function sendTypingnotification(type, data) {
    console.log(data)
    ws.send(JSON.stringify({ type: type, data: data }));
}

export function sendMessage(type, data) {

    console.log('sent')

    ws.send(JSON.stringify({ type: type, data: data }));
}
