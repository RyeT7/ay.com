<script lang="ts">
    import RegisterHandle from "./RegisterHandle.svelte";

    let name: string = "";
    let email: string = "";
    let dobmonth: number = 0;
    let dobday: number = 0;
    let dobyear: number = 0;

    if (localStorage.getItem("registration_data") != null) {
        const registrationData = JSON.parse(localStorage.getItem("registration_data") || "{}");
        if (registrationData.name !== undefined){
            name = registrationData.name;
        }
        if (registrationData.email !== undefined){
            email = registrationData.email;
        }
        if (registrationData.dob !== undefined) {
            const dob = new Date(registrationData.dob);
            dobmonth = dob.getMonth() + 1;
            dobday = dob.getDate();
            dobyear = dob.getFullYear();
        }
    }

    const invalidInputs: {
        name: boolean | null,
        emailInvalidFormat: boolean | null,
        emailUnavailable: boolean | null,
        invalidDob: boolean | null
        invalidAge: boolean | null
    } = {
        name: null,
        emailInvalidFormat: null,
        emailUnavailable: null,
        invalidDob: null,
        invalidAge: null,
    };

    function isValidDate(date: string): boolean {
        const [year, month, day] = date.split("-").map(Number);

        if (!year || !month || !day) return false;

        const dateD = new Date(date);
        return (
            dateD.getFullYear() === year &&
            dateD.getMonth() + 1 === month &&
            dateD.getDate() === day
        );
    }

    const checkEmail = async () => {
        const res = await fetch("http://localhost:7900/api/user/check-email", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ "email": email })
        });
        const data = await res.json();
        if (!data) {
            invalidInputs.emailUnavailable = false;
            return;
        }
        invalidInputs.emailUnavailable = data.available;
    };

    const onSubmit = async () => {
        invalidInputs.name = /^[A-Za-z]{4,}$/.test(name);
        invalidInputs.emailInvalidFormat = /^[a-zA-Z0-9._]+@[a-zA-Z0-9._]+\.com$/.test(email);
        invalidInputs.invalidDob = isValidDate(`${dobyear}-${dobmonth}-${dobday}`) || Date.parse(`${dobyear}-${dobmonth}-${dobday}`) > Date.now();
        invalidInputs.invalidAge = (new Date().getFullYear() - dobyear) >= 13;
        await checkEmail();

        if(!invalidInputs.name || !invalidInputs.emailInvalidFormat || !invalidInputs.invalidDob || !invalidInputs.invalidAge) {
            return;
        }

        localStorage.setItem("registration_data", JSON.stringify({
            ...JSON.parse(localStorage.getItem("registration_data") || "{}"),
            "name": name,
            "email": email,
            "dob": `${dobyear}-${dobmonth}-${dobday}`
        }));

        window.location.href = "/register/section-2";
    };

    const days = Array.from({length:31}, (_, i) => i + 1);
    const currentYear = new Date().getFullYear();
    const years = Array.from({length:currentYear - 1970 + 1}, (_, i) => currentYear - i);
</script>

<div class="register-body">
    <div class="register-container">
        <h1 class="register-header">Step 1</h1>
        <RegisterHandle currentStep={1} />
        <form on:submit|preventDefault={onSubmit} class="register-form">
            <div class="register-input">
                <label class="register-label" for="name">
                    Name
                    {#if invalidInputs.name === false}
                        <p class="error">Name must be 4 or more characters and alphabetic</p>
                    {/if}
                </label>
                <input type="text" name="name" id="name" bind:value={name} required>
            </div>
            <div class="register-input">
                <label class="register-label" for="email">
                    Email
                    {#if invalidInputs.emailInvalidFormat === false}
                        <p class="error">Email invalid format</p>
                    {:else if invalidInputs.emailUnavailable === false}
                        <p class="error">Email already in use</p>
                    {/if}
                </label>
                <input type="email" name="email" id="email" bind:value={email} required>
            </div>
            <div class="register-input">
                <label for="dob" class="register-label">
                    Date of Birth
                    {#if invalidInputs.invalidDob === false}
                        <p class="error">DOB invalid format</p>
                    {:else if invalidInputs.invalidAge === false}
                        <p class="error">You must be at least 13 years old</p>
                    {/if}
                </label>
                <div class="dob-form">
                    <select name="dob" id="month" bind:value={dobmonth} required>
                        <option value="" disabled selected>Month</option>
                        <option value={1}>January</option>
                        <option value={2}>February</option>
                        <option value={3}>March</option>
                        <option value={4}>April</option>
                        <option value={5}>May</option>
                        <option value={6}>June</option>
                        <option value={7}>July</option>
                        <option value={8}>August</option>
                        <option value={9}>September</option>
                        <option value={10}>October</option>
                        <option value={11}>November</option>
                        <option value={12}>December</option>
                    </select>
                    <select name="dob" id="day" bind:value={dobday} required>
                        <option value="" disabled selected>Day</option>
                        {#each days as day (day)}
                            <option value={day}>{day}</option>
                        {/each}
                    </select>
                    <select name="dob" id="year" bind:value={dobyear} required>
                        <option value="" disabled selected>Year</option>
                        {#each years as year (year)}
                            <option value={year}>{year}</option>
                        {/each}
                    </select>
                </div>
            </div>
            <button class="sign-up-btn" type="submit">Next</button>
            <a class="login-link" href="/login">Already have an account?</a>
        </form>
        <script src="https://www.google.com/recaptcha/enterprise.js" async defer></script>
    </div>
</div>