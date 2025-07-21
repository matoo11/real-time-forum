export async function authCookie() {
    const res = await fetch('/auth', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
    });

    const data = await res.json();
    
    if (data.cookie === true) {
        return true;
        
    } else {

        return false;
    }
}

export function authentication() {
    auth.authCookie().then(result => {
        return result;
    });
}