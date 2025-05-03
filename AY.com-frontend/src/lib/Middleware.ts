import { accessToken } from "./Memory";


export const refresh = async () => {
    if(accessToken === null) {
        window.location.href = "/";
        return;
    }

    const res = await fetch("http://localhost:7900/api/auth/refresh",{
        method: "POST",
        credentials: "include",
    });

    if(res.ok) {
        const data = await res.json();
        accessToken.set(data.access_token);
        return;
    } else {
        accessToken.set(null);
        window.location.href = "/";
        return;
    }
};
