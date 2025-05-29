import * as data from './data.js';
import * as auth from './auth.js';


data.getMessage();
document.addEventListener('DOMContentLoaded', () => {
    renderPage();
})


export function renderPage() {
    auth.authCookie().then(result => {
        if (result === true) {
            console.log('here')
            document.head.innerHTML = `
                <meta charset="UTF-8">
            <meta name="viewport" content="width=device-width, initial-scale=1.0">
            <title>Home</title>
            <link href="https://maxcdn.bootstrapcdn.com/font-awesome/4.3.0/css/font-awesome.min.css" rel="stylesheet">
            <link rel="stylesheet" href="../static/css/home.css">
            `;
        } else {
            document.head.innerHTML = `
            <title>Login Form</title>
                
            <link rel="preconnect" href="https://fonts.gstatic.com">
            <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/5.15.4/css/all.min.css">
            <link href="https://fonts.googleapis.com/css2?family=Poppins:wght@300;500;600&display=swap" rel="stylesheet">
            <link href="../static/css/style.css" rel="stylesheet">
            `;
        }
    });
}