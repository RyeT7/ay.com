<script lang="ts">
    import RegisterHandle from "./RegisterHandle.svelte";

    let otp: string | null = null;
    let isSending: boolean = false;

    const invalidInput : {
        otpEmpty: boolean | null,
        wrongOTP: boolean | null,
    } = {
        otpEmpty: null,
        wrongOTP: null,
    };

    if (localStorage.getItem("registration_data") === null) {
        window.location.href = "/register";
    }

    const register = async () => {
        const formData = JSON.parse(localStorage.getItem("registration_data") || "{}");

        const res = await fetch("http://localhost:7900/api/auth/register", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
            },
            body: JSON.stringify({
                "name": formData.name,
                "username": formData.username,
                "email": formData.email,
                "password": formData.password,
                "gender": formData.gender,
                "profile_picture": formData.profilePicture,
                "profile_picture_content_type": formData.profilePictureContentType,
                "banner": formData.banner,
                "banner_content_type": formData.bannerContentType,
                "dob": formData.dob,
                "security_question": formData.question,
                "security_answer": formData.answer,
                "otp": otp,
            }),
        });

        const data = await res.json();
        if (data && data.data && data.data.status === true) {
            invalidInput.wrongOTP = true;
        } else {
            invalidInput.wrongOTP = false;
        }

    };

    const fetchOTP = async () => {
    isSending = true;

        const res = await fetch("http://localhost:7900/api/auth/send-otp", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
            },
            body: JSON.stringify({
                "email": JSON.parse(localStorage.getItem("registration_data") || "{}").email,
            }),
        });

        const data = await res.json();
        if (data) {
            isSending = false;
        } else {
            isSending = true;
        }
    };

    const onSubmit = async () => {
        invalidInput.otpEmpty = otp?.trim() !== "" && otp !== null;
        await register();

        if(!invalidInput.wrongOTP || !invalidInput.otpEmpty) {
            return;
        }

        localStorage.clear();
        window.location.href = "/login";
    };
  </script>

<div class="register-body">
    <div class="register-container">
        <h1>Step 4</h1>
        <RegisterHandle currentStep={4} />
        <form on:submit|preventDefault={onSubmit} action="" class="register-form">
            <div class="register-input">
                <label for="otp" class="register-label">
                    OTP
                    {#if invalidInput.otpEmpty === false}
                        <p class="error">OTP can not be empty!</p>
                    {:else if invalidInput.wrongOTP === false}
                        <p class="error">Wrong OTP code!</p>
                    {/if}
                </label>
                <div class="otp-input-container">
                    <input type="text" name="otp" id="otp" placeholder="Enter your OTP" bind:value={otp} required />
                    {#if isSending}
                        <button type="button" class="otp-btn inactive" disabled>Sending...</button>
                    {:else}
                        <button type="button" class="otp-btn" on:click={fetchOTP}>Send OTP</button>
                    {/if}
                </div>
            </div>
            <button class="sign-up-btn" type="submit">Sign Up</button>
            <a class="login-link" href="/login">Already have an account?</a>
        </form>
    </div>
</div>