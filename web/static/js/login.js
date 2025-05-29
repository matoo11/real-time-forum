import * as data from './data.js'

const loginform = document.getElementById('loginForm');

loginform.onsubmit = (e) => {
  e.preventDefault();
  const username = loginform.username.value;
  const password = loginform.password.value;

  data.login(username, password);
};