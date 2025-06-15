import { get } from "svelte/store";
import { accessToken } from "./Memory";

export const refresh = async () => {
    const res = await fetch("http://localhost:7900/api/auth/refresh",{
        method: "POST",
        credentials: "include",
    });

    if(res.ok) {
        const data = await res.json();
        accessToken.set(data.access_token);
        return data.access_token;
    }

    accessToken.set(null);
    window.location.href = "/";
    return null;
};

export const getAccessToken = async () => {
    if(!get(accessToken) || typeof get(accessToken) !== "string" || get(accessToken)?.split(".").length !== 3) {
        return await refresh();
    }

    if(isTokenExpired(get(accessToken) || "")) {
        return await refresh();
    }

    return get(accessToken);
};

const isTokenExpired = (token: string) => {
    try {
        const payload = JSON.parse(atob(token.split(".")[1]));
        return payload.exp * 1000 < Date.now();
    } catch {
        return true;
    }
};

export const getUserRole = async () => {
    const token = await getAccessToken();

    const resp = await fetch("http://localhost:7900/api/auth/get-user-role", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`,
        },
        credentials: "include",
    });

    if(resp.ok) {
        const data = await resp.json();
        return data.data;
    }
};