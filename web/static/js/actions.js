import * as data from './data.js'
import * as render from './render.js'
import * as chat from './chat.js'

document.addEventListener('DOMContentLoaded', () => {
    document.addEventListener('submit', async (e) => {

        if (e.target.id === 'createPost') {
            e.preventDefault();
            const formData = new FormData(e.target);
            const postText = formData.get('post');
            const categories = formData.getAll('category');
            await data.createPost(postText, categories);
            render.updatePosts()
            return;
        }

        if (e.target.id.startsWith('createComment-')) {
            e.preventDefault();
            const formData = new FormData(e.target);
            const postID = formData.get('postID');
            const commentText = formData.get('commentText');
            await data.createComment(postID, commentText);
            await render.updateComments(postID);
            console.log('comments')
            return;
        }

        if (e.target.id.startsWith('post_like-')) {
            e.preventDefault();
            const formData = new FormData(e.target);
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.postLikes(action, postID)
            await render.updatePostLikes()
            return;
        }

        if (e.target.id.startsWith('post_dislike-')) {
            e.preventDefault()
            const formData = new FormData(e.target);
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.postLikes(action, postID)
            await render.updatePostLikes()
            return;
        }

        if (e.target.id.startsWith('comment_like-')) {
            e.preventDefault()
            const formData = new FormData(e.target);
            const commentID = formData.get('commentID');
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.commentLikes(action, postID, commentID);
            await render.updateComments(postID);
            return;
        }

        if (e.target.id.startsWith('comment_dislike-')) {
            e.preventDefault()
            const formData = new FormData(e.target);
            const commentID = formData.get('commentID');
            const postID = formData.get('postID')
            const action = e.target.id;
            await data.commentLikes(action, postID, commentID);

            await render.updateComments(postID);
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
            chat.openChat(e.target.id, isOpen)
        } else {
            chat.closeChat(e.target)
            isOpen = false;
        }


        if (e.target.classList.contains('toggle-comments-btn')) {
            const postID = e.target.dataset.postId;
            const container = document.getElementById(`comments-${postID}`);

            if (container) {
                const isHidden = container.style.display === "none";
                container.style.display = isHidden ? "block" : "none";
                e.target.textContent = isHidden ? "Hide Comments" : "Show Comments";
            }
        }

    });
})
