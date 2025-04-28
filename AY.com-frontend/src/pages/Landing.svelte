<script>
  import { navigate } from "svelte-routing";

    let registerBtn = document.getElementById("register");
    let loginBtn = document.getElementById("login");
</script>

<div class="landing-container">
    <div class="right-landing-container"></div>
    <div class="left-landing-container">
        <h1>What's Happening?</h1>
        <h3>Join today.</h3>
        <h4>Connect, share, engage.</h4>
        <h5>Don't have an account?</h5>
        <button on:click={() => navigate("/register")} class="landing-button register-button" id="register">Create account</button>
        <h5>Already have an account?</h5>
        <button on:click={() => navigate("/login")} class="landing-button login-buton" id="login">Sign in</button>
    </div>
</div>