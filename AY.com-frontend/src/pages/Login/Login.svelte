<script lang="ts">
  import { accessToken } from "../../lib/Memory";

    const googleLogin = (e: MouseEvent) => {
        e.preventDefault();
        const GOOGLE_CLIENT_ID=import.meta.env.VITE_GOOGLE_CLIENT_ID;

        const REDIRECT_URI=import.meta.env.VITE_GOOGLE_REDIRECT_URI;
        const SCOPE="openid https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/userinfo.profile";
        const GOOGLEAUTHURI="https://accounts.google.com/o/oauth2/v2/auth?client_id="+encodeURIComponent(GOOGLE_CLIENT_ID)+"&redirect_uri="+encodeURIComponent(REDIRECT_URI)+"&response_type=code&scope="+encodeURIComponent(SCOPE)+"&prompt=consent&access_type=offline&include_granted_scopes=true";

        window.location.href = GOOGLEAUTHURI;
    };

    let email: string = "";
    let password: string = "";

    let error: boolean | null = null;

    const login = async () => {
        const response = await fetch("http://localhost:7900/api/auth/login", {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify({
                "email": email,
                "password": password,
            }),
            credentials: "include",
        });

        const data = await response.json();
        if (response.ok && data && data.access_token) {
            error = true;
            accessToken.set(data.access_token);
            window.location.href = "/home";
        } else {
            error = false;
        }
    };
</script>

<div class="login-body">
    <div class="login-container">
        <div class="login-header">
            <h1>Login</h1>
        </div>
        <button type="button" class="google-btn" on:click={googleLogin}>
            <h1>G</h1>
            Sign in using Google
        </button>
        <div class="divider">
            <span></span><h5>or</h5><span></span>
        </div>
        <div class="login-container">
            <form action="" method="POST" class="login-form" on:submit|preventDefault={login}>
                <input type="text" name="email" placeholder="Email" required bind:value={email} />
                <input type="password" name="password" placeholder="Password" required bind:value={password} />
                <div class="login-btn-container">
                    <button type="submit" class="login-btn">Login</button>
                    {#if error === false}
                        <p class="error">That user does not exist</p>
                    {/if}
                </div>
            </form>
            <div class="register-link">
                <p>Don't have an account? <a href="/register">Register</a></p>
            </div>
            <div class="register-link">
                <p>Forgot your password? <a href="/forgot-password">Reset password</a></p>
            </div>
        </div>
    </div>
</div>