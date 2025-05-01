import * as data from './data.js';

document.addEventListener('DOMContentLoaded', () => {
    document.head.innerHTML = `
    <title>Login Form</title>
 
    <link rel="preconnect" href="https://fonts.gstatic.com">
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/5.15.4/css/all.min.css">
    <link href="https://fonts.googleapis.com/css2?family=Poppins:wght@300;500;600&display=swap" rel="stylesheet">
    <link href="../static/css/style.css" rel="stylesheet">
    `;
    data.getMessage();  
});

