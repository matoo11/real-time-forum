import * as data from './data.js'
import * as render from './render.js'
import * as chat from './chat.js'
// console.log(data.postInformationByID())

document.addEventListener('DOMContentLoaded', () => {
    document.addEventListener('submit', async (e) => {
        // e.preventDefault();

        if (e.target.id === 'createPost') {
            const formData = new FormData(e.target);
            const postText = formData.get('post');
            const categories = formData.getAll('category');
            // console.log(postText);
            await data.createPost(postText, categories);
            // render.renderHome();
            return;
        }

        if (e.target.id.startsWith('createComment-')) {
            e.preventDefault();
            const formData = new FormData(e.target);
            const postID = formData.get('postID');
            const commentText = formData.get('commentText');
            await data.createComment(postID, commentText);
            await render.renderHome();
            console.log('comments')
            return;
        }

        if (e.target.id.startsWith('post_like-')) {
            e.preventDefault();
            const formData = new FormData(e.target);
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.postLikes(action, postID)
            await render.renderHome();
            return;
        }

        if (e.target.id.startsWith('post_dislike-')) {
            e.preventDefault()
            const formData = new FormData(e.target);
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.postLikes(action, postID)
            await render.renderHome();
            return;
        }

        if (e.target.id.startsWith('comment_like-')) {
            e.preventDefault()
            const formData = new FormData(e.target);
            const commentID = formData.get('commentID');
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.commentLikes(action, postID, commentID);
            await render.renderHome();
            return;
        }

        if (e.target.id.startsWith('comment_dislike-')) {
            e.preventDefault()
            const formData = new FormData(e.target);
            const commentID = formData.get('commentID');
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.commentLikes(action, postID, commentID);
            await render.renderHome();
            return;
        }

    });

    let isOpen = false;
    document.addEventListener('click', (e) => {
        if (e.target.id === 'signupb') {
            render.renderSignUp();
        } else if (e.target.id === 'signinb') {
            location.reload();
        } else if (e.target.id.startsWith("user-")) {
            // console.log('clicked')
            chat.openChat(e.target.id, isOpen)
            // isOpen = !isOpen
        } else {
            chat.closeChat(e.target)
            isOpen = false;
        }
    });
})
