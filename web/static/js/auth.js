export async function authCookie() {
    const res = await fetch('/auth', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
    });

    const data = await res.json();
    console.log(data)
    
    if (data.Cookie === true) {
        console.log("true")
        return true;
        
    } else {

        console.log("false")
        return false;
    }
}