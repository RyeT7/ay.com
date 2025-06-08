<script lang="ts">
    import RegisterImageUploader from "./RegisterImageUploader.svelte";
    import RegisterHandle from "./RegisterHandle.svelte";
    let username: string = "";
    let password: string = "";
    let confpassword: string = "";
    let gender: string = "";

    let profilePicture: number[] | null = null;
    let profilePictureContentType: string | null = null;
    let banner: number[] | null = null;
    let bannerContentType: string | null = null;

    if (localStorage.getItem("registration_data") === null) {
        window.location.href = "/register";
    } else {
        const registrationData = JSON.parse(localStorage.getItem("registration_data") || "{}");
        if (registrationData.username !== undefined) {
            username = registrationData.username;
        }
        if (registrationData.password !== undefined) {
            password = registrationData.password;
        }
        if (registrationData.profilePicture !== undefined) {
            profilePicture = registrationData.profilePicture;
        }
        if (registrationData.profilePictureContentType !== undefined) {
            profilePictureContentType = registrationData.profilePictureContentType;
        }
        if (registrationData.banner !== undefined) {
            banner = registrationData.banner;
        }
        if (registrationData.bannerContentType !== undefined) {
            bannerContentType = registrationData.bannerContentType;
        }
    }

    const registrationData = JSON.parse(localStorage.getItem("registration_data") || "{}");
    if (registrationData.name === undefined || registrationData.email === undefined || registrationData.dob === undefined) {
        window.location.href = "/register";
    }


    const invalidInputs: {
        username: boolean | null,
        password: boolean | null,
        confpassword: boolean | null,
        gender: boolean | null,
        profilePicture: boolean | null,
        banner: boolean | null
    } = {
        username: null,
        password: null,
        confpassword: null,
        gender: null,
        profilePicture: null,
        banner: null
    };

    const checkUsername = async () => {
        const res = await fetch("http://localhost:7900/api/user/check-username", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ "username": username })
        });

        const data = await res.json();
        if(res.ok && data && data.data && data.data.available === false) {
            invalidInputs.username = false;
        } else {
            invalidInputs.username = true;
        }
    };

    const onSubmit = async () => {
        invalidInputs.password = /^(?=.*[A-Za-z])(?=.*\d)(?=.*[.,@!_])[A-Za-z\d.,@!_]{8,20}$/.test(password);
        invalidInputs.confpassword = password === confpassword;
        await checkUsername();
        invalidInputs.gender = gender === "male" ||  gender === "female";

        if(!invalidInputs.password || !invalidInputs.confpassword || !invalidInputs.gender || !invalidInputs.username) {
            return;
        }

        localStorage.setItem("registration_data", JSON.stringify({
            ...JSON.parse(localStorage.getItem("registration_data") || "{}"),
            "username": username,
            "password": password,
            "gender": gender,
            "profilePicture": profilePicture,
            "profilePictureContentType": profilePictureContentType,
            "banner": banner,
            "bannerContentType": bannerContentType,
        }));

        window.location.href = "/register/section-3";
    };
</script>

<div class="register-body">
    <div class="register-container">
        <h1>Step 2</h1>
        <RegisterHandle currentStep={2} />
        <form on:submit|preventDefault={onSubmit} action="" class="register-form">
            <div class="register-input">
                <label class="register-label" for="username">
                    Username
                    {#if invalidInputs.username === false}
                        <p class="error">That username is taken!</p>
                    {/if}
                </label>
                <input type="text" name="username" id="username" bind:value={username} required>
            </div>
            <div class="register-input">
                <label class="register-label" for="password">
                    Password
                    {#if invalidInputs.password === false}
                        <p class="error">Password must be 8-20 characters long, alphanumeric, and must contain one of these symbols .,@!_</p>
                    {/if}
                </label>
                <input type="password" name="password" id="password" bind:value={password} required>
            </div>
            <div class="register-input">
                <label class="register-label" for="password">
                    Confirm your password
                    {#if invalidInputs.confpassword === false}
                        <p class="error">Must be the same as your password!</p>
                    {/if}
                </label>
                <input type="password" name="confpass" id="confpass" bind:value={confpassword} required>
            </div>
            <div class="register-input">
                <label for="gender" class="register-label">
                    Gender
                    {#if invalidInputs.gender === false}
                        <p class="error">You must pick between these two options</p>
                    {/if}
                </label>
                <div class="gender-container">
                    <input type="radio" name="gender" id="gender-male" value="male" required bind:group={gender}><p class="gender-label">Male</p>
                    <input type="radio" name="gender" id="gender-female" value="female" required bind:group={gender}><p class="gender-label">Female</p>
                </div>
            </div>
            <div class="register-input">
                <label class="register-label" for="profile-picture">Profile Picture</label>
                <RegisterImageUploader
                    uploadType="profile"
                    originalFile={profilePicture}
                    originalFileType={profilePictureContentType}
                    onFileSelected={(imageBytes: number[], imageType: string) => {
                        profilePicture = imageBytes;
                        profilePictureContentType = imageType;
                    }}
                />
            </div>
            <div class="register-input">
                <label class="register-label" for="banner">Banner</label>
                <RegisterImageUploader
                    uploadType="banner"
                    originalFile={banner}
                    originalFileType={bannerContentType}
                    onFileSelected={(imageBytes: number[], imageType: string) => {
                        banner = imageBytes;
                        bannerContentType = imageType;
                    }}
                />
            </div>
            <button class="sign-up-btn" type="submit">Next</button>
            <a class="login-link" href="/login">Already have an account?</a>
        </form>
    </div>
</div>