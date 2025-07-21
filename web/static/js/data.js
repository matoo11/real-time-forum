import { authentication } from './auth.js';
import * as render from './render.js';
export async function getMessage() {
    try {
        const res = await fetch(`/test`);
        const data = await res.json();
        document.getElementById('test').innerText = `${data.text}`;
    } catch (err) {
        console.error('Error:', err);
    }
}

export async function createPost(postText, catigories) {
    const data = {
        message: postText,
        catigories: catigories
    }

    const res = await fetch('/api/createPost', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(data),
    });
    if (!res.ok) {
        render.errorPage(res.status, await res.text());
        return;
    }
}

export async function createComment(postID, commentText) {
    const data = {
        postID: postID,
        commentText: commentText
    }

    const res = await fetch('/api/createComment', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(data),
    });
    if (!res.ok) {
        render.errorPage(res.status, await res.text())
        return;
    }
}


export async function postInformationByID(postID) {
    const res = await fetch('/post');
    const data = await res.json();
    
    if (!res.ok) {
        render.errorPage(res.status, await res.text());
        return;
    }
    let postData;
    
    for (let i = 0; i < data.displayedPosts?.length; i++) {
        
        if (String(data.displayedPosts[i].postID) === postID) {
            
            postData = data.displayedPosts[i]
            return postData
        }
    }
    if (postData) {
        return null;
    }

}

export async function postLikes(action, postID) {
    const data = {
        postID: postID
    }
    if (action.startsWith('post_like-')) {
        const res = await fetch('/api/post_like', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            keepalive: true,
            body: JSON.stringify(data),
        });
        if (!res.ok) {
            render.errorPage(res.status, await res.text());
            return;
        }
    } else if (action.startsWith('post_dislike-')) {
        const res = await fetch('/api/post_dislike', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            keepalive: true,
            body: JSON.stringify(data),
        });
        if (!res.ok) {
            render.errorPage(res.status, await res.text());
            return;
        }
    }
}

export async function commentLikes(action, postID, commentID) {
    const data = {
        postID: postID,
        action: action,
        commentID: commentID
    }
    if (action.startsWith('comment_like-')) {
        const res = await fetch('/api/comment_like', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            keepalive: true,
            body: JSON.stringify(data),
        });
        if (!res.ok) {
            render.errorPage(res.status, await res.text());
            return;
        }
    } else if (action.startsWith('comment_dislike-')) {
        const res = await fetch('/api/comment_dislike', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            keepalive: true,
            body: JSON.stringify(data),
        });
        if (!res.ok) {
            render.errorPage(res.status, await res.text());
            return;
        }
    }
}

export async function homeData() {

    if (!authentication) return;
    const res = await fetch('/post');
    if (!res.ok) {
        render.errorPage(res.status, await res.text());
        return;
    }
    const data = await res.json();
    return data;

}

export async function getChatMessages(toID) {
    const dataa = {
        toID: toID
    }
    const res = await fetch('/api/chatMessages', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        keepalive: true,
        body: JSON.stringify(dataa),
    });
    if (!res.ok) {
        render.errorPage(res.status, await res.text());
        return;
    }
    const data = await res.json();
    return data;
}
