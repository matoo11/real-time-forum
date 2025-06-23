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
    let res = await fetch('/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(loginData),
    });

    if (!res.ok) {
        const feedBack = await res.json();
        const hrar = document.getElementById('test');
        hrar.style.display = 'block';
        hrar.innerHTML = `${feedBack.Feedback}`


        console.log(feedBack)
    }

    render.renderPage();

}

const signupForm = document.getElementById('signupForm');
signupForm.onsubmit = (e) => {
    e.preventDefault();
    const username = signupForm.username.value;
    const email = signupForm.email.value;
    const firstName = signupForm.firstName.value;
    const lastName = signupForm.lastName.value;
    const password = signupForm.password.value;
    const confirmPassword = signupForm.confirmPassword.value;
    const dateOfBirth = new Date(signupForm.dateOfBirth.value).toISOString();

    signup(username, email, firstName, lastName, password, confirmPassword, dateOfBirth);
};

export async function signup(username, email, firstName, lastName, password, confirmPassword, dateOfBirth) {
    const signupData = {
        username: username,
        email: email,
        firstName: firstName,
        lastName: lastName,
        password: password,
        confirmPassword: confirmPassword,
        dateOfBirth: dateOfBirth
    }

    let res = await fetch('/signup', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(signupData),
    });
    // console.log(await res.text())
    const hrar = document.getElementById('signupFeedback');
    if (!res.ok) {
        const feedBack = await res.json();
        hrar.style.display = 'block';
        hrar.innerHTML = `${feedBack.Feedback}`


        console.log(feedBack)
    } else {
        const hrar2 = document.getElementById('signupFeedbackSuccess');
        hrar.style.display = 'none';
        hrar2.style.display = 'block';
        hrar2.innerHTML = `success`
        setTimeout(() => {
            location.reload();
        }, 1000);
    }

    // render.renderPage();
}