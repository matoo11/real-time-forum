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
    try {

        const feedBack = await res.json();
        console.log(feedBack)
        document.getElementById('test').innerHTML = `${feedBack.Feedback}`
    } catch (error) {
        console.log("success login")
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
    const dateOfBirth = signupForm.dateOfBirth.value;
    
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
    
    await fetch('/signup', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(signupData),
    });
    render.renderPage();
}