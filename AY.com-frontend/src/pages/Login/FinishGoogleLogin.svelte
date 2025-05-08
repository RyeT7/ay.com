<script lang="ts">
    import { onMount } from "svelte";
    import RegisterImageUploader from "../Register/RegisterImageUploader.svelte";

    export let userId: string;

    if(userId === null) {
        window.location.href = "/";
    }

    let username: string = "";
    let gender: string = "";

    let dobmonth: number = 0;
    let dobday: number = 0;
    let dobyear: number = 0;

    let securityQuestions: string[] = [];
    let selectedQuestion: string | null = null;
    let answer: string | null = null;

    let profilePicture: number[] | null = null;
    let profilePictureContentType: string | null = null;
    let banner: number[] | null = null;
    let bannerContentType: string | null = null;

    const invalidInputs: {
        username: boolean | null,
        gender: boolean | null,
        banner: boolean | null,
        dobFormat: boolean | null,
        dobAge: boolean | null,
        question: boolean | null,
        answer: boolean | null,
    } = {
        username: null,
        gender: null,
        banner: null,
        dobFormat: null,
        dobAge: null,
        question: null,
        answer: null,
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

    const fetchQuestions = async () => {
        const res = await fetch("http://localhost:7900/api/user/security-questions", {
            method: "GET",
            headers: {
                "Content-type": "application/json",
            },
        });

        const data = await res.json();
        securityQuestions = data.data.questions;
    };

    onMount(() => {
        fetchQuestions();
    });

    const onSubmit = async () => {
        await checkUsername();
        invalidInputs.gender = gender === "male" ||  gender === "female";
        invalidInputs.dobFormat = isValidDate(`${dobyear}-${dobmonth}-${dobday}`) || Date.parse(`${dobyear}-${dobmonth}-${dobday}`) > Date.now();
        invalidInputs.dobAge = (new Date().getFullYear() - dobyear) >= 13;
        invalidInputs.answer = answer?.trim() !== "" && answer !== null;
        invalidInputs.question = selectedQuestion?.trim() !== "" && selectedQuestion !== null;

        if(!invalidInputs.gender || !invalidInputs.dobFormat || !invalidInputs.dobAge || !invalidInputs.answer || !invalidInputs.question) {
            return;
        }

        const res = await fetch("http://localhost:7900/api/user/google-login", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
            },
            body: JSON.stringify({
                "userid": userId,
                "username": username,
                "gender": gender,
                "profile_picture": profilePicture,
                "profile_picture_content_type": profilePictureContentType,
                "banner": banner,
                "banner_content_type": bannerContentType,
                "dob": `${dobyear}-${dobmonth}-${dobday}`,
                "security_question": selectedQuestion,
                "security_answer": answer,
            }),
            credentials: "include",
        });

        if(res.ok) {
            const data = await res.json();
            if(data && data.data && data.data.status === true) {
                window.location.href = "/login";
            }
        }
    };

    const days = Array.from({length:31}, (_, i) => i + 1);
    const currentYear = new Date().getFullYear();
    const years = Array.from({length:currentYear - 1970 + 1}, (_, i) => currentYear - i);
</script>

<div class="register-container">
    <h1>Finish Setting Up Your Login</h1>
    <div class="register-container">
        <form action="" method="POST" class="register-form" on:submit|preventDefault={onSubmit}>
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
            <div class="register-input">
                <label for="dob" class="register-label">
                    Date of Birth
                    {#if invalidInputs.dobFormat === false}
                        <p class="error">DOB invalid format</p>
                    {:else if invalidInputs.dobAge === false}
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
            <div class="register-input">
                <label for="security" class="register-label">
                    Security Question
                    {#if invalidInputs.question === false}
                        <p class="error">Security Question must not be empty!</p>
                    {/if}
                </label>
                <select name="security" id="security" class="security-select" bind:value={selectedQuestion} required>
                    {#each securityQuestions as securityQuestion (securityQuestion)}
                        <option value={securityQuestion}>{securityQuestion}</option>
                    {/each}
                </select>
            </div>
            <div class="register-input">
                <label for="answer" class="register-label">
                    Answer
                    {#if invalidInputs.answer === false}
                        <p class="error">Answer can not be empty!</p>
                    {/if}
                </label>
                <input type="text" name="answer" id="answer" placeholder="Enter your answer" bind:value={answer} required />
            </div>
            <button class="sign-up-btn" type="submit">Next</button>
        </form>
    </div>
</div>