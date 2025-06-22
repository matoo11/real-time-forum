import * as render from './render.js';

export function initWebSocket() {
    console.log('fuck')
    const ws = new WebSocket('/api/ws');
    
    ws.onopen = function() {
        console.log('Connected');
    };
    
    ws.onmessage = function(event) {
        const msg = JSON.parse(event.data);
        
        if (msg.type === 'test') {
            render.renderOnlineUsers(msg.onlineUsers)
            console.log(msg.onlineUsers)
            console.log('here')
            console.log('Chat:', msg.userID);
        } else if (msg.type === 'orders') {
            console.log('Order:', msg.data);
        } else if (msg.type === 'notifications') {
            console.log('Notification:', msg.data);
        } else {
            console.log('else')
        }
    };
    
    function sendMessage(type, data) {
        ws.send(JSON.stringify({type: type, data: data}));
    }
    
    // Usage
    setTimeout(() => {
        // sendMessage('chat', 'Hello!');
        // sendMessage('orders', {action: 'get_status'});
    }, 1000);
}
