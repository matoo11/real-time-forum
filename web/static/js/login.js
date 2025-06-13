import * as render from './render.js'

const loginform = document.getElementById('loginForm');

loginform.onsubmit = (e) => {
    e.preventDefault();
    const username = loginform.username.value;
    const password = loginform.password.value;

    login(username, password);
};

export async function login(username, password) {
    const loginData = {
        username: username,
        password: password
    }
    await fetch('/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(loginData),
    });
    render.renderPage();

}