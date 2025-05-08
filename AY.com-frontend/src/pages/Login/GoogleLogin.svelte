<script lang="ts">
    import { onMount } from "svelte";
    import { accessToken } from "../../lib/Memory";
  import FinishGoogleLogin from "./FinishGoogleLogin.svelte";

    let login: boolean = true;
    let userId: string | null = null;

    onMount(async () => {
        const urlParams = new URLSearchParams(window.location.search);
        const code = urlParams.get("code");

        const res = await fetch("http://localhost:7900/api/auth/google/login", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ "code": code }),
            credentials: "include",
        });

        const data = await res.json();
        if (data && data.data) {
            login = true;
            userId = data.data.userID;
        } else if(data && data.access_token) {
            login = false;
            userId = null;
            accessToken.set(data.access_token);
            window.location.href = "/home";
        }
    });
</script>

{#if login === true && userId !== null}
    <FinishGoogleLogin userId={userId as string} />
{/if}