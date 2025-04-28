let content = document.getElementById('content');
let head = document.head;

function set() {
    head.innerHTML = `<meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>test</title>
    <link href="../static/css/style.css" rel="stylesheet">`
    
    content.innerHTML = `<form action="/signin" method="post">
        <h3>Sign In Here</h3>

        <div class="feedback">
          {{if .Feedback}}
              <div class="feedback error">{{.Feedback}}</div>
          {{end}}
        </div>

        <label for="username">Username</label>
        <input type="text" placeholder="Email or Phone" id="username" name="username" required>
        <label for="password">Password</label>
        <input type="password" placeholder="Password" id="password" name="password" required>
        
        <div class="button-container">
          <button class="btn btn-login" type="submit" value="Submit">Sign In</button>
          <div class="anchor-container">
            <a href="/signup" class="btn btn-login btn-signupe">Sign Up</a>
            <a href="/home" class="text-muted">Go home</a>
          </div>
        </div>
    </form>`;
}
