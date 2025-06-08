<script lang="ts">
  import { onMount } from "svelte";
    import RegisterHandle from "./RegisterHandle.svelte";

    let securityQuestions: string[] = [];
    let selectedQuestion: string | null = null;
    let answer: string | null = null;

    if (localStorage.getItem("registration_data") === null) {
        window.location.href = "/register";
    } else {
        const registrationData = JSON.parse(localStorage.getItem("registration_data") || "{}");
        if (registrationData.question !== undefined) {
            selectedQuestion = registrationData.question;
        }
        if (registrationData.answer !== undefined) {
            answer = registrationData.answer;
        }
    }

    const invalidInput : {
        question: boolean | null,
        answer: boolean | null,
    } = {
        question: null,
        answer: null,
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

    const onSubmit = () => {
        invalidInput.answer = answer?.trim() !== "" && answer !== null;
        invalidInput.question = selectedQuestion?.trim() !== "" && selectedQuestion !== null;

        if(!invalidInput.answer || !invalidInput.question) {
            return;
        }

        localStorage.setItem("registration_data", JSON.stringify({
            ...JSON.parse(localStorage.getItem("registration_data") || "{}"),
            question: selectedQuestion,
            answer: answer,
        }));

        window.location.href = "/register/section-4";
    };
</script>

<div class="register-body">
    <div class="register-container">
        <h1>Step 3</h1>
        <RegisterHandle currentStep={3} />
        <form on:submit|preventDefault={onSubmit} action="" class="register-form">
            <div class="register-input">
                <label for="security" class="register-label">
                    Security Question
                    {#if invalidInput.question === false}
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
                    {#if invalidInput.answer === false}
                        <p class="error">Answer can not be empty!</p>
                    {/if}
                </label>
                <input type="text" name="answer" id="answer" placeholder="Enter your answer" bind:value={answer} required />
            </div>
            <button class="sign-up-btn" type="submit">Next</button>
            <a class="login-link" href="/login">Already have an account?</a>
        </form>
    </div>
</div>