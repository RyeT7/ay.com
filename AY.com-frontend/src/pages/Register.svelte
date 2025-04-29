<script lang="ts">
    import { onMount } from "svelte";
    import App from "../App.svelte";
    
    let captchaContainer: any;
    let captchaToken = '';
    
    let GOOGLE_CLIENT_ID="GOOGLE_CLIENT_ID_REMOVED";
    let GOOGLE_CLIENT_SECRET_ID="GOOGLE_CLIENT_SECRET_REMOVED";
    let RECAPTCHA_ID="RECAPTCHA_ID_REMOVED";
    
    onMount(() => {
        window.google.accounts.id.initialize({
            client_id: GOOGLE_CLIENT_ID,
        })

        window.google.accounts.id.renderButton(
            document.getElementById('google-login-button'),
            { theme: 'outline', size: 'large' }
        );
    });
   
    let name: string = "";
    let username: string = "";
    let email: string = "";
    let password: string = "";
    let confpassword: string = "";
    let dobmonth: number = 0;
    let dobday: number = 0;
    let dobyear: number = 0;

    let invalidFormats: {
        name: boolean | null,
        email: boolean | null,
        password: boolean | null,
        confpassword: boolean | null,
        dobmonth: boolean | null,
        dobday: boolean | null,
        dobyear: boolean | null,
        dob: boolean | null
    } = {
        name: null,
        email: null,
        password: null,
        confpassword: null,
        dobmonth: null,
        dobday: null,
        dobyear: null,
        dob: null
    }

    const onSubmit = (e: SubmitEvent) => {
        invalidFormats.name = /^[A-Za-z]{4,}$/.test(name);
        invalidFormats.email = /^[a-zA-Z0-9._]+@[a-zA-Z0-9._]+\.com$/.test(email);

        if(!invalidFormats.name || !invalidFormats.email){
            e.preventDefault()
            return;
        }
    }


    
    let days = Array.from({length:31}, (_, i) => i + 1);
    const currentYear = new Date().getFullYear();
    let years = Array.from({length:currentYear - 1970 + 1}, (_, i) => currentYear - i);
</script>

<div class="register-container">
    <form on:submit={onSubmit} action="" method="post" class="register-form">
        <h1>Create your account</h1>
        <div class="register-input">
            <label class="register-label" for="name">
                Name
                {#if invalidFormats.name === false}
                    <p class="error">Name must be 4 or more characters and alphabetic</p>
                {/if}
            </label>
            <input type="text" name="name" id="name" bind:value={name} required>
        </div>
        <div class="register-input">
            <label class="register-label" for="username">
                Username
            </label>
            <input type="text" name="username" id="username" bind:value={username} required>
        </div>
        <div class="register-input">
            <label class="register-label" for="email">
                Email
                {#if invalidFormats.email === false}
                    <p class="error">Email invalid format</p>
                {/if}
            </label>
            <input type="email" name="email" id="email" bind:value={email} required>
        </div>
        <div class="register-input">
            <label class="register-label" for="password">
                Password
            </label>
            <input type="password" name="password" id="password" bind:value={password} required>
        </div>
        <div class="register-input">
            <label class="register-label" for="password">
                Confirm your password
            </label>
            <input type="password" name="confpass" id="confpass" bind:value={confpassword} required>
        </div>
        <div class="register-input">
            <label class="register-label" for="profile-picture">Profile Picture</label>
            <input type="file" name="profile-picture" id="profile-picture" accept=".jpg, .jpeg, .png">
        </div>
        <div class="register-input">
            <label class="register-label" for="banner">Banner</label>
            <input type="file" name="banner" id="banner" accept=".jpg, .jpeg, .png">
        </div>
        <div class="register-input">
            <p>Date of Birth</p>
            <div class="dob-form">
                <select name="month" id="month" bind:value={dobmonth} required>
                    <option value="" disabled selected>Month</option>
                    <option value="1">January</option>
                    <option value="2">February</option>
                    <option value="3">March</option>
                    <option value="4">April</option>
                    <option value="5">May</option>
                    <option value="6">June</option>
                    <option value="7">July</option>
                    <option value="8">August</option>
                    <option value="9">September</option>
                    <option value="10">October</option>
                    <option value="11">November</option>
                    <option value="12">December</option>
                </select>
                <select name="day" id="day" bind:value={dobday} required>
                    <option value="" disabled selected>Day</option>
                    {#each days as day}
                        <option value="{day}">{day}</option>
                    {/each}
                </select>
                <select name="year" id="year" bind:value={dobyear} required>
                    <option value="" disabled selected>Year</option>
                    {#each years as year}
                        <option value="{year}">{year}</option>
                    {/each}
                </select>
            </div>
        </div>
        <div id="google-login-button"></div>
        <div class="g-recaptcha" data-sitekey={RECAPTCHA_ID} data-action="LOGIN"></div>
        <button class="sign-up-btn" type="submit">Sign up</button>
        <a href="/login">Already have an account?</a>
    </form>
    <script src="https://www.google.com/recaptcha/enterprise.js" async defer></script>
</div>