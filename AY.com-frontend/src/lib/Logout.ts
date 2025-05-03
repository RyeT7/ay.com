import { accessToken } from "./Memory";

export const logout = async () => {
    const resp = await fetch("http://localhost:7900/api/auth/logout", {
        method: "POST",
        credentials: "include",
    });
    if(resp.status !== 401 && resp.ok) {
        const data = await resp.json();
        if(data && data.data && data.data.status === true) {
            accessToken.set(null);
            window.location.href = "/";
        }
    } else {
        accessToken.set(null);
        window.location.href = "/";
    }
};