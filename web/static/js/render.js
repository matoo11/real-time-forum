let content = document.getElementById('content');
let head = document.head;

let b = document.getElementById('testB');
let b2 = document.getElementById('testB2');
b.addEventListener('click' ,() => {
    set();
});
b2.addEventListener('click' ,() => {
    set2();
});

function set2() {
    head.innerHTML = `<meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>test</title>
    <link href="../static/css/style.css" rel="stylesheet">`;

    content.innerHTML = `<form action="/signup" method="post" class="signup-form">
        <h3>Sign up</h3>

        <!-- ---------------- -->
        <!-- Feedback Section -->
        <!-- ---------------- -->
        <div class="feedback">
            {{if .Feedback}}
              {{if eq .FeedbackType "success"}}
                <div class="feedback success">{{.Feedback}}</div>
              {{else}}
                <div class="feedback error">{{.Feedback}}</div>
              {{end}}
            {{end}}
          </div>

        <!-- ---------------- -->
        <!-- Feedback Section -->
        <!-- ---------------- -->
        <div class="form-group">
            <label for="username">Username</label>
            <input type="text" placeholder="Enter your username" id="username" name="username" required>
        </div>

        <div class="form-group">
            <label for="email">Email</label>
            <input type="text" placeholder="Enter your Email" id="email" name="email" required>
        </div>

        <div class="form-group">
            <label for="firstName">First Name</label>
            <input type="text" placeholder="Enter your First Name" id="firstName" name="firstName" required>
        </div>

        <div class="form-group">
            <label for="lastName">Last Name</label>
            <input type="text" placeholder="Enter your Last Name" id="lastName" name="lastName" required>
        </div>

        <div class="form-group">
            <label for="password">Password</label>
            <input type="password" placeholder="Password" id="password" name="password" required>
        </div>

        <div class="form-group">
            <label for="confirmPassword">Confirm Password</label>
            <input type="password" placeholder="Confirm Password" id="confirmPassword" name="confirmPassword" required>
        </div>

        <div class="form-group">
            <label for="birthday">Birthday</label>
            <input type="date" id="dateOfBirth" name="dateOfBirth" required>
        </div>

        <!-- Submit Button Section -->
        <button type="submit" value="Submit" class="btn btn-signup">Sign up</button>

        <div class="form-group">
            <label for="birthday">Already have an account?</label>
            <a href="/signin" class="btn btn-signup">Login</a>
        </div>
    </form>`;
}

function set() {
    head.innerHTML = `<title>Login Form</title>
    <link rel="preconnect" href="https://fonts.gstatic.com">
    <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/5.15.4/css/all.min.css">
    <link href="https://fonts.googleapis.com/css2?family=Poppins:wght@300;500;600&display=swap" rel="stylesheet">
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
