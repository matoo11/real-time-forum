# Simple Forum Website - Go Project Structure

This document outlines the recommended package structure for building a simple forum website locally using Go. The project is organized into multiple packages for better modularity, readability, and maintainability.

## Project Structure

```
├── internal
│   ├── store
│   │   └── store.go         # Contains models and related logic for the database (e.g., Post, User)
│   ├── handlers
│   │   └── handler.go       # Contains HTTP handlers to handle routes and render templates
│   ├── server
│   │   └── server.go        # Main server setup and routing
│   ├── web
│   │   ├── templates
│   │   │   ├── layout.html   # Base layout template
│   │   │   └── home.html     # Homepage template
│   │   ├── static
│   │   │   └── css
│   │   │       └── style.css  # CSS styles for the website
│   │   └── assets
│   │       └── images
│   │           └── logo.png   # Images (e.g., logo, icons, etc.)
└── main.go                  # Entry point of the application, starts the server
```

# Project Structure Breakdown

## 1. `internal/store/store.go`
- **Purpose**: Manages the data structures for the application.
  - **Models**: Defines `Post`, `User`, and other entities.
  - **Database Interactions**: Handles CRUD operations (e.g., fetching posts, creating users).
  - **Dependency**: None (models are used within the `handlers` for rendering).

## 2. `internal/handlers/handler.go`
- **Purpose**: Contains HTTP handler functions for route handling.
  - **HomeHandler**: Renders the homepage template.
  - **PostHandler**: Renders the individual post page.
  - **Template Rendering**: Loads templates like `home.html` and `post.html`, populates data, and serves HTML responses.
  - **Dependency**: Depends on `store` for fetching data (e.g., posts).

## 3. `internal/server/server.go`
- **Purpose**: Responsible for setting up the server and routing.
  - **Routes Setup**: Registers the routes (e.g., `/`, `/post`) with the corresponding handlers.
  - **Static File Serving**: Serves static files like CSS, images from the `/static/` and `/assets/` directories.
  - **Dependency**: Depends on `handlers` for route handling, `http` package for server functionality.

## 4. `internal/web/templates`
- **Purpose**: Stores HTML templates that are rendered by the handlers.
  - **Layout Templates**: Common layout for all pages (`layout.html`).
  - **Page-Specific Templates**: E.g., `home.html`, `post.html`, etc.
  - **Dependency**: Used by `handlers` to render dynamic content.

## 5. `internal/web/static/css/style.css`
- **Purpose**: Contains the CSS styling for the frontend.
  - **Basic Styles**: Includes website layout, colors, fonts, etc.
  - **Dependency**: Served statically through the `server.go` package.

## 6. `internal/web/assets/images/logo.png`
- **Purpose**: Stores static assets like images (e.g., logo, icons).
  - **Static Content**: Serves images that are displayed on the frontend.
  - **Dependency**: Served statically via `server.go`.

## 7. `main.go`
- **Purpose**: Entry point for the application.
  - **Server Initialization**: Calls `server.StartServer()` to initialize and run the HTTP server.
  - **Dependency**: Depends on `server` to start the app.

---

# Short Summary

- **store**: Contains models (`Post`, `User`) and related logic (data handling).
- **handlers**: Contains route handlers (e.g., `HomeHandler`, `PostHandler`).
- **server**: Sets up routing, static file serving, and starts the HTTP server.
- **web**:
  - **templates**: Contains HTML files for rendering pages.
  - **static/css**: Contains stylesheets for the frontend.
  - **assets/images**: Stores images (e.g., logos).
- **main.go**: Entry point to initialize and run the server.
