<script lang="ts">
    const googleLogin = (e: MouseEvent) => {
        e.preventDefault();
        let GOOGLE_CLIENT_ID="GOOGLE_CLIENT_ID_REMOVED";

        let REDIRECT_URI="http://localhost:5173/auth/callback";
        let SCOPE="openid https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/userinfo.profile";
        let GOOGLEAUTHURI="https://accounts.google.com/o/oauth2/v2/auth?client_id="+encodeURIComponent(GOOGLE_CLIENT_ID)+"&redirect_uri="+encodeURIComponent(REDIRECT_URI)+"&response_type=code&scope="+encodeURIComponent(SCOPE)+"&prompt=consent&access_type=offline&include_granted_scopes=true";

        window.location.href = GOOGLEAUTHURI;
    }
</script>

<button class="sign-up-btn" on:click={googleLogin}>Sign in using Google</button>