import * as render from './render.js';
export async function getMessage() {
    try {
      const res = await fetch(`http://${window.location.hostname}:8080/test`);
      const data = await res.json();
      console.log(data)
      document.getElementById('test').innerText = `${data.text}`;
    } catch (err) {
      console.error('Error:', err);
    }
}

export async function login(username, password) {
    const loginData = {
        username: username,
        password: password
    }
    const res = await fetch('/login', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(loginData),
      });
      render.renderPage();
    
}