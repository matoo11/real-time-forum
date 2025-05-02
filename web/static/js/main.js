import './render.js'
import * as data from './data.js'

const loginform = document.getElementById('loginForm');

loginform.onsubmit = () => {
  const username = loginform.username.value;
  const password = loginform.password.value;

  data.login(username, password);
};