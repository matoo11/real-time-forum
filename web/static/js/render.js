import * as Data from './data.js';
import * as auth from './auth.js';
import './chat.js';
import * as ws from './websocket.js';

document.addEventListener('DOMContentLoaded', () => {
    renderPage();

})

export function errorPage(errorCode, errorMessage) {
    document.head.innerHTML = `
        <meta charset="UTF-8">
        <meta name="viewport" content="width=device-width, initial-scale=1">
        <link rel="stylesheet" href="../static/css/error.css">
        <title>Error ${errorCode}</title>`
    document.getElementById('errorCode').textContent = errorCode;
    document.getElementById('errorMessage').textContent = errorMessage;
}


export function renderPage() {
    auth.authCookie().then(async result => {
        if (window.location.pathname !== '/') {
            errorPage(404, 'Page not found');

        } else if (result === true) {
            document.head.innerHTML = `
                <meta charset="UTF-8">
            <meta name="viewport" content="width=device-width, initial-scale=1.0">
            <title>Home</title>
            <link href="https://maxcdn.bootstrapcdn.com/font-awesome/4.3.0/css/font-awesome.min.css" rel="stylesheet">
            <link rel="stylesheet" href="../static/css/home.css">
            `;
            ws.initWebSocket();
            await renderHome();

        } else {
            document.head.innerHTML = `
            <title>Login Form</title>
            <link href="../static/css/style.css" rel="stylesheet">
            `;
        }
    });
}

export function renderSignUp() {
    document.getElementById('signup').style.display = 'flex';
    document.getElementById('signin').style.display = 'none';
}

export async function renderOnlineUsers(onlineUsers) {
    const data = await Data.homeData();
    document.getElementById("username").innerText = data.username;
    let users = document.getElementById("sidebar-links");
    users.innerHTML = "";
    let onlineList = [];
    let offlineList = [];

    for (let i = 0; i < data.displayedUsers.length; i++) {
        const user = data.displayedUsers[i];
        const isOnline = onlineUsers.includes(user.userID);
        const onlineStatus = isOnline ? `<div class="online-status"></div>` : ``;
        const userHTML = `
     <a class="sidebar-link" id="user-${user.userID}">
       <div class="user-avatar">
         JD
         ${onlineStatus}
       </div>
       ${user.username}
     </a>`;

        const messages = await Data.getChatMessages(String(user.userID));
        const lastMessageTime = messages.length > 0 ? new Date(messages[messages.length - 1].time) : new Date(0);
        if (isOnline) {
            onlineList.push({
                html: userHTML,
                lastMessageTime: lastMessageTime,
                username: user.username
            });
        } else {
            offlineList.push({
                html: userHTML.replace('sidebar-link', 'sidebar-link offline-user'),
                lastMessageTime: lastMessageTime,
                username: user.username
            });
        }
    }

    onlineList.sort((a, b) => {
        if (a.lastMessageTime.getTime() !== b.lastMessageTime.getTime()) {
            return b.lastMessageTime.getTime() - a.lastMessageTime.getTime();
        }
        return a.username.localeCompare(b.username);
    });

    offlineList.sort((a, b) => {
        if (a.lastMessageTime.getTime() !== b.lastMessageTime.getTime()) {
            return b.lastMessageTime.getTime() - a.lastMessageTime.getTime();
        }
        return a.username.localeCompare(b.username);
    });

    users.innerHTML = onlineList.map(user => user.html).join('') + offlineList.map(user => user.html).join('');
}

export async function updatePostLikes() {
    const data = await Data.homeData();
    for (let i = 0; i < data.displayedPosts?.length; i++) {
        const d = data.displayedPosts[i];

        let isLiked = d.isLiked
            ? `<button type="submit" class="btn text-green">
                    <i class="fa fa-thumbs-up"></i> ${d.numberOfLikes}
                </button>`
            : `<button type="submit" class="btn text-gray">
                    <i class="fa fa-thumbs-up"></i> ${d.numberOfLikes}
                </button>`;

        let isDisLiked = d.isDisLiked
            ? `<button type="submit" class="btn text-red">
                    <i class="fa fa-thumbs-down"></i> ${d.numberOfDislikes}
                </button>`
            : `<button type="submit" class="btn text-gray">
                    <i class="fa fa-thumbs-down"></i> ${d.numberOfDislikes}
                </button>`;

        const likeForm = document.getElementById(`post_like-${d.postID}`);
        const dislikeForm = document.getElementById(`post_dislike-${d.postID}`);

        if (likeForm) likeForm.innerHTML = `
            <input type="hidden" name="postID" value="${d.postID}">
            ${isLiked}`;

        if (dislikeForm) dislikeForm.innerHTML = `
            <input type="hidden" name="postID" value="${d.postID}">
            ${isDisLiked}`;
    }
}


export async function renderHome() {

    const data = await Data.homeData();
    const Text = (text) => {
        const span = document.createElement("span");
        span.textContent = text;
        return span.outerHTML;
    };
    document.querySelector('.header').dataset.id = data.userID
    let postlist = document.getElementById("posts-list");
    postlist.innerHTML = `
            <form method="post" class="post-form" id="createPost">
                <textarea id="postt" name="post" placeholder="Enter a message" required class="post-input"></textarea>
                <div class="category-container">
                    <div class="category-label">Choose your categories:</div>
                    <div class="checkbox-container">
                        <input type="checkbox" id="general" name="category" value="General">
                        <label for="general">General</label>

                        <input type="checkbox" id="sport" name="category" value="Sport">
                        <label for="sport">Sport</label>

                        <input type="checkbox" id="gaming" name="category" value="Gaming">
                        <label for="gaming">Gaming</label>
                    </div>
                </div>
                <button type="submit" class="post-submit">Post</button>
            </form>`;
    for (let i = 0; i < data.displayedPosts?.length; i++) {
        let d = data.displayedPosts[i];
        let catigories = ``;
        for (let j = 0; j < d.categories?.length; j++) {
            catigories += `
            <span class="category-tag">${d.categories[j]}</span>`;
        }

        let isLiked = ``;
        let isDisLiked = ``;
        if (d.isLiked) {
            isLiked = `
            <button type="submit" class="btn text-green">
                <i class="fa fa-thumbs-up"></i> ${d.numberOfLikes}
            </button>`;
        } else {
            isLiked = `
            <button type="submit" class="btn text-gray">
                <i class="fa fa-thumbs-up"></i> ${d.numberOfLikes}
            </button>`
        }

        if (d.isDisLiked) {
            isDisLiked = `
            <button type="submit" class="btn text-red">
                <i class="fa fa-thumbs-down"></i> ${d.numberOfDislikes}
            </button>`;
        } else {
            isDisLiked = `
            <button type="submit" class="btn text-gray">
                <i class="fa fa-thumbs-down"></i> ${d.numberOfDislikes}
            </button>`
        }

        let comments = ``;
        for (let j = 0; j < d.comments?.length; j++) {
            let comment = d.comments[j];
            let cisLiked = ``;
            let cisDisLiked = ``;
            if (comment.isLiked) {
                cisLiked = `
                <button type="submit" class="btn text-green">
                    <i class="fa fa-thumbs-up"></i> ${comment.numberOfLikes}
                </button>`;
            } else {
                cisLiked = `
                <button type="submit" class="btn text-gray">
                    <i class="fa fa-thumbs-up"></i> ${comment.numberOfLikes}
                </button>`
            }

            if (comment.isDisLiked) {
                cisDisLiked = `
                <button type="submit" class="btn text-red">
                    <i class="fa fa-thumbs-down"></i> ${comment.numberOfDislikes}
                </button>`;
            } else {
                cisDisLiked = `
                <button type="submit" class="btn text-gray">
                   <i class="fa fa-thumbs-down"></i> ${comment.numberOfDislikes}
                </button>`
            }

            comments += `
            <div class="post-comment">

                <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
                <p><b>${Text(comment.commenterUsername)}: </b> ${Text(comment.commentText)} <br>
                    <span class="text-muted">${new Date(comment.commentTime).toLocaleDateString('en-US', { timeZone: 'Africa/Accra', year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', hour12: true }).replace(', ', ' at ')}</span>
                </p>

                <div class="comment-reaction">
                    <form id="comment_like-${comment.commentID}" method="POST" class="reaction-form">
                        <input type="hidden" name="postID" value="${d.postID}">
                        <input type="hidden" name="commentID" value="${comment.commentID}">
                        
                        ${cisLiked}
                        
                    </form>

                    <form id="comment_dislike-${comment.commentID}" method="POST" class="reaction-form">
                        <input type="hidden" name="postID" value="${d.postID}">
                        <input type="hidden" name="commentID" value="${comment.commentID}">
                        
                        ${cisDisLiked}
                        
                    </form>
                </div>
            </div>`
            if (j === d.comments.length - 1) {
                comments += `
                <div class="post-comment">
                <form method="POST" id="createComment-${d.postID}">
                    <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
                    <input type="text" class="form-control" name="commentText" placeholder="Post a comment" required>
                    <input type="hidden" name="postID" value="${d.postID}">
                    <button type="submit" class="custom-btn custom-btn-primary">Comment</button>
                </form>
            </div>`
            }

        }
        let form = ``;
        if (d.comments < 1) {
            form += `
            <div class="post-comment">
                <form method="POST" id="createComment-${d.postID}">
                    <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
                    <input type="text" class="form-control" name="commentText" placeholder="Post a comment" required>
                    <input type="hidden" name="postID" value="${d.postID}">
                    <button type="submit" class="custom-btn custom-btn-primary">Comment</button>
                </form>
            </div>`
        }


        postlist.innerHTML += `
        <div class="post-content">
        <div class="post-container">
        <img src="../static/images/no-profile-picture-icon.webp" alt="user" class="profile-photo-md pull-left">
        <div class="post-detail">
            <div class="user-info">
                <h3><b>${Text(d.posterUsername)}</b></h3>
                <p class="text-muted">Posted on ${new Date(d.postTime).toLocaleDateString('en-US', { timeZone: 'Africa/Accra', year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', hour12: true }).replace(', ', ' at ')}</p>
            </div>
            <div class="post-text">
                <p>${Text(d.postText)}</p>
            </div>

            <div class="category-tags">
                ${catigories}
            </div>

            <div class="reaction">
                <form id="post_like-${d.postID}" method="POST" class="reaction-form">
                    <input type="hidden" name="postID" value="${d.postID}">
                    ${isLiked}
                </form>
                <form id="post_dislike-${d.postID}" method="POST" class="reaction-form">
                    <input type="hidden" name="postID" value="${d.postID}">
                    ${isDisLiked}
                </form>
            </div>

            <div class="line-divider"></div>

            
            <button class="post-submit toggle-comments-btn" data-post-id="${d.postID}">Show Comments</button>

            <div id="comments-${d.postID}" class="comments-container" style="display: none;">
                ${comments}
                ${form}
                </div>
                
            
            
        </div>
    </div>
    </div>`;


    }
}

export async function updateComments(postID) {

    const d = await Data.postInformationByID(postID);

    const Text = (text) => {
        const span = document.createElement("span");
        span.textContent = text;
        return span.outerHTML;
    };

    let comments = ``;

    for (let j = 0; j < d.comments?.length; j++) {
        let comment = d.comments[j];
        let cisLiked = comment.isLiked
            ? `<button type="submit" class="btn text-green"><i class="fa fa-thumbs-up"></i> ${comment.numberOfLikes}</button>`
            : `<button type="submit" class="btn text-gray"><i class="fa fa-thumbs-up"></i> ${comment.numberOfLikes}</button>`;

        let cisDisLiked = comment.isDisLiked
            ? `<button type="submit" class="btn text-red"><i class="fa fa-thumbs-down"></i> ${comment.numberOfDislikes}</button>`
            : `<button type="submit" class="btn text-gray"><i class="fa fa-thumbs-down"></i> ${comment.numberOfDislikes}</button>`;

        comments += `
        <div class="post-comment">
            <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
            <p><b>${Text(comment.commenterUsername)}: </b> ${Text(comment.commentText)} <br>
                <span class="text-muted">${new Date(comment.commentTime).toLocaleDateString('en-US', { timeZone: 'Africa/Accra', year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', hour12: true }).replace(', ', ' at ').toLowerCase()}</span>
            </p>

            <div class="comment-reaction">
                <form id="comment_like-${comment.commentID}" method="POST" class="reaction-form">
                    <input type="hidden" name="postID" value="${postID}">
                    <input type="hidden" name="commentID" value="${comment.commentID}">
                    ${cisLiked}
                </form>

                <form id="comment_dislike-${comment.commentID}" method="POST" class="reaction-form">
                    <input type="hidden" name="postID" value="${postID}">
                    <input type="hidden" name="commentID" value="${comment.commentID}">
                    ${cisDisLiked}
                </form>
            </div>
        </div>`;
    }

    comments += `
    <div class="post-comment">
        <form method="POST" id="createComment-${postID}">
            <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
            <input type="text" class="form-control" name="commentText" placeholder="Post a comment" required>
            <input type="hidden" name="postID" value="${postID}">
            <button type="submit" class="custom-btn custom-btn-primary">Comment</button>
        </form>
    </div>`;

    const container = document.getElementById(`comments-${postID}`);
    if (container) container.innerHTML = comments;
}

export async function updatePosts() {
    const data = await Data.homeData();

    const Text = (text) => {
        const span = document.createElement("span");
        span.textContent = text;
        return span.outerHTML;
    };

    let postlist = document.getElementById("posts-list");
    if (!postlist) return;

    // Reset the container
    postlist.innerHTML = `
        <form method="post" class="post-form" id="createPost">
            <textarea id="postt" name="post" placeholder="Enter a message" required class="post-input"></textarea>
            <div class="category-container">
                <div class="category-label">Choose your categories:</div>
                <div class="checkbox-container">
                    <input type="checkbox" id="general" name="category" value="General">
                    <label for="general">General</label>

                    <input type="checkbox" id="sport" name="category" value="Sport">
                    <label for="sport">Sport</label>

                    <input type="checkbox" id="gaming" name="category" value="Gaming">
                    <label for="gaming">Gaming</label>
                </div>
            </div>
            <button type="submit" class="post-submit">Post</button>
        </form>`;

    for (let i = 0; i < data.displayedPosts?.length; i++) {
        let d = data.displayedPosts[i];

        // categories
        let categories = d.categories?.map(cat => `<span class="category-tag">${cat}</span>`).join('') || ``;

        // post reactions
        let isLiked = d.isLiked
            ? `<button type="submit" class="btn text-green"><i class="fa fa-thumbs-up"></i> ${d.numberOfLikes}</button>`
            : `<button type="submit" class="btn text-gray"><i class="fa fa-thumbs-up"></i> ${d.numberOfLikes}</button>`;

        let isDisLiked = d.isDisLiked
            ? `<button type="submit" class="btn text-red"><i class="fa fa-thumbs-down"></i> ${d.numberOfDislikes}</button>`
            : `<button type="submit" class="btn text-gray"><i class="fa fa-thumbs-down"></i> ${d.numberOfDislikes}</button>`;

        // comments
        let comments = ``;
        for (let j = 0; j < d.comments?.length; j++) {
            let comment = d.comments[j];

            let cisLiked = comment.isLiked
                ? `<button type="submit" class="btn text-green"><i class="fa fa-thumbs-up"></i> ${comment.numberOfLikes}</button>`
                : `<button type="submit" class="btn text-gray"><i class="fa fa-thumbs-up"></i> ${comment.numberOfLikes}</button>`;

            let cisDisLiked = comment.isDisLiked
                ? `<button type="submit" class="btn text-red"><i class="fa fa-thumbs-down"></i> ${comment.numberOfDislikes}</button>`
                : `<button type="submit" class="btn text-gray"><i class="fa fa-thumbs-down"></i> ${comment.numberOfDislikes}</button>`;

            comments += `
            <div class="post-comment">
                <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
                <p><b>${Text(comment.commenterUsername)}: </b> ${Text(comment.commentText)} <br>
                    <span class="text-muted">${new Date(comment.commentTime).toLocaleDateString('en-US', { timeZone: 'Africa/Accra', year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', hour12: true }).replace(', ', ' at ')}</span>
                </p>
                <div class="comment-reaction">
                    <form id="comment_like-${comment.commentID}" method="POST" class="reaction-form">
                        <input type="hidden" name="postID" value="${d.postID}">
                        <input type="hidden" name="commentID" value="${comment.commentID}">
                        ${cisLiked}
                    </form>
                    <form id="comment_dislike-${comment.commentID}" method="POST" class="reaction-form">
                        <input type="hidden" name="postID" value="${d.postID}">
                        <input type="hidden" name="commentID" value="${comment.commentID}">
                        ${cisDisLiked}
                    </form>
                </div>
            </div>`;
        }

        // always include new comment form at the end
        comments += `
        <div class="post-comment">
            <form method="POST" id="createComment-${d.postID}">
                <img src="../static/images/no-profile-picture-icon.webp" alt="" class="profile-photo-sm">
                <input type="text" class="form-control" name="commentText" placeholder="Post a comment" required>
                <input type="hidden" name="postID" value="${d.postID}">
                <button type="submit" class="custom-btn custom-btn-primary">Comment</button>
            </form>
        </div>`;

        // final render for one post
        postlist.innerHTML += `
        <div class="post-content">
            <div class="post-container">
                <img src="../static/images/no-profile-picture-icon.webp" alt="user" class="profile-photo-md pull-left">
                <div class="post-detail">
                    <div class="user-info">
                        <h3><b>${Text(d.posterUsername)}</b></h3>
                        <p class="text-muted">Posted on ${new Date(d.postTime).toLocaleDateString('en-US', { timeZone: 'Africa/Accra', year: 'numeric', month: 'long', day: 'numeric', hour: 'numeric', minute: '2-digit', hour12: true }).replace(', ', ' at ')}</p>
                    </div>
                    <div class="post-text"><p>${Text(d.postText)}</p></div>
                    <div class="category-tags">${categories}</div>
                    <div class="reaction">
                        <form id="post_like-${d.postID}" method="POST" class="reaction-form">
                            <input type="hidden" name="postID" value="${d.postID}">
                            ${isLiked}
                        </form>
                        <form id="post_dislike-${d.postID}" method="POST" class="reaction-form">
                            <input type="hidden" name="postID" value="${d.postID}">
                            ${isDisLiked}
                        </form>
                    </div>
                    <div class="line-divider"></div>
                    <button class="post-submit toggle-comments-btn" data-post-id="${d.postID}">Show Comments</button>
                    <div id="comments-${d.postID}" class="comments-container" style="display: none;">
                        ${comments}
                    </div>
                </div>
            </div>
        </div>`;
    }
}
