<script lang="ts">
    let currentStep: number = $state(1);
    let email: string = $state("");
    let securityQuestion: string = $state("");
    let correctSecurityAnswer: string = $state("");
    let securityAnswer: string = $state("");
    let newPassword: string = $state("");
    let confirmPassword: string = $state("");

    let emailError: string = $state("");
    let securityAnswerError: string = $state("");
    let passwordError: string = $state("");
    let confirmPasswordError: string = $state("");

    let isLoading: boolean = $state(false);

    function validateEmail(email: string): boolean {
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        return emailRegex.test(email);
    }    const handleEmailSubmit = async (e: SubmitEvent) => {
        e.preventDefault();
        emailError = "";

        if (!email.trim()) {
            emailError = "Email is required";
            return;
        }

        if (!validateEmail(email)) {
            emailError = "Please enter a valid email address";
            return;
        }

        isLoading = true;

        const response = await fetch("http://localhost:7900/api/user/get-security-question", {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify({ email }),
        });

        const data = await response.json();

        if (response.ok && data && data.status) {
            securityQuestion = data.securityQuestion;
            correctSecurityAnswer = data.securityAnswer;
            currentStep = 2;
        } else {
            emailError = "This email is not registered or has been banned";
        }

        isLoading = false;
    };    const handleSecurityAnswerSubmit = async (e: SubmitEvent) => {
        e.preventDefault();
        securityAnswerError = "";

        if (!securityAnswer.trim()) {
            securityAnswerError = "Security answer is required";
            return;
        }

        if (securityAnswer.toLowerCase().trim() !== correctSecurityAnswer.toLowerCase()) {
            securityAnswerError = "Incorrect answer. Please try again.";
            return;
        }

        isLoading = true;

        setTimeout(() => {
            currentStep = 3;
            isLoading = false;
        }, 1000);
    };    const handlePasswordSubmit = async (e: SubmitEvent) => {
        e.preventDefault();
        passwordError = "";
        confirmPasswordError = "";

        if (!newPassword.trim()) {
            passwordError = "New password is required";
            return;
        }

        if (!/^(?=.*[A-Za-z])(?=.*\d)(?=.*[.,@!_])[A-Za-z\d.,@!_]{8,20}$/.test(newPassword)) {
            passwordError = "Password must be 8-20 characters long, alphanumeric, and must contain one of these symbols .,@!_";
            return;
        }

        if (!confirmPassword.trim()) {
            confirmPasswordError = "Please confirm your new password";
            return;
        }

        if (newPassword !== confirmPassword) {
            confirmPasswordError = "Passwords do not match";
            return;
        }

        isLoading = true;

        const response = await fetch("http://localhost:7900/api/user/update-password", {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify({
                email,
                newPassword
            }),        });

        const data = await response.json();
        isLoading = false;

        if (response.ok && data && data.status) {
            currentStep = 4;
        } else {
            passwordError = "Failed to update password. Please try again.";
        }
    };
    const handleStartOver = () => {
        currentStep = 1;
        email = "";
        securityQuestion = "";
        correctSecurityAnswer = "";
        securityAnswer = "";
        newPassword = "";
        confirmPassword = "";
        emailError = "";
        securityAnswerError = "";
        passwordError = "";
        confirmPasswordError = "";
    };

    const goToLanding = () => {
        window.location.href = "/";
    };

    const goToLogin = () => {
        window.location.href = "/login";
    };

    function getStepTitle(step: number): string {
        switch (step) {
            case 1: return "Step 1";
            case 2: return "Step 2";
            case 3: return "Step 3";
            case 4: return "Complete";
            default: return "";
        }
    }
</script>

<div class="register-body">
    <div class="register-container">
        <h1 class="register-header">{getStepTitle(currentStep)}</h1>
        <div class="register-progress-bar">
            <div class="register-progress {currentStep >= 1 ? "active" : ""}"></div>
            <div class="register-progress {currentStep >= 2 ? "active" : ""}"></div>
            <div class="register-progress {currentStep >= 3 ? "active" : ""}"></div>
            <div class="register-progress {currentStep >= 4 ? "active" : ""}"></div>        </div>        {#if currentStep === 1}
            <form onsubmit={handleEmailSubmit} class="register-form">
                <h2>Reset your password</h2>
                <div class="register-input">
                    <label for="email" class="register-label">
                        Email address
                        {#if emailError}
                            <p class="error">{emailError}</p>
                        {/if}
                    </label>
                    <input
                        type="email"
                        id="email"
                        name="email"
                        bind:value={email}
                        placeholder="Enter your email"
                        disabled={isLoading}
                        required
                    />
                </div>

                <button type="submit" class="sign-up-btn" disabled={isLoading}>
                    {#if isLoading}
                        Verifying...
                    {:else}
                        Continue
                    {/if}
                </button>
                <a class="login-link" href="/login">Remember your password?</a>
            </form>
        {/if}
        {#if currentStep === 2}
            <form onsubmit={handleSecurityAnswerSubmit} class="register-form">
                <h2>Security Question</h2>
                <div class="register-input">
                    <div class="register-label">Security Question:</div>
                    <div class="security-question-display">
                        {securityQuestion}
                    </div>
                </div>

                <div class="register-input">
                    <label for="security-answer" class="register-label">
                        Your answer
                        {#if securityAnswerError}
                            <p class="error">{securityAnswerError}</p>
                        {/if}
                    </label>
                    <input
                        type="text"
                        id="security-answer"
                        name="security-answer"
                        bind:value={securityAnswer}
                        placeholder="Enter your answer"
                        disabled={isLoading}
                        required
                    />
                </div>

                <button type="submit" class="sign-up-btn" disabled={isLoading}>
                    {#if isLoading}
                        Verifying...
                    {:else}
                        Continue
                    {/if}
                </button>
                <button type="button" class="login-link" onclick={handleStartOver} disabled={isLoading}>
                    Use different email
                </button>
            </form>
        {/if}
        {#if currentStep === 3}
            <form onsubmit={handlePasswordSubmit} class="register-form">
                <h2>Create new password</h2>
                <div class="register-input">
                    <label for="new-password" class="register-label">
                        New password
                        {#if passwordError}
                            <p class="error">{passwordError}</p>
                        {/if}
                    </label>
                    <input
                        type="password"
                        id="new-password"
                        name="new-password"
                        bind:value={newPassword}
                        placeholder="Enter new password"
                        disabled={isLoading}
                        required
                    />
                </div>

                <div class="register-input">
                    <label for="confirm-password" class="register-label">
                        Confirm new password
                        {#if confirmPasswordError}
                            <p class="error">{confirmPasswordError}</p>
                        {/if}
                    </label>
                    <input
                        type="password"
                        id="confirm-password"
                        name="confirm-password"
                        bind:value={confirmPassword}
                        placeholder="Confirm new password"
                        disabled={isLoading}
                        required
                    />
                </div>

                <button type="submit" class="sign-up-btn" disabled={isLoading}>
                    {#if isLoading}
                        Updating password...
                    {:else}
                        Reset password
                    {/if}                </button>
                <button type="button" class="login-link" onclick={handleStartOver} disabled={isLoading}>
                    Start over
                </button>
            </form>
        {/if}

        {#if currentStep === 4}
            <div class="register-form">
                <h2>Password reset successful!</h2>
                <button type="button" class="sign-up-btn" onclick={goToLogin}>
                    Go to Login
                </button>

                <button type="button" class="login-link" onclick={goToLanding}>
                    Back to Home
                </button>
            </div>
        {/if}
    </div>
</div>

<style>
    .security-question-display {
        margin: 8px 0 16px 0;
        font-weight: 500;
        color: var(--contrast-color);
        padding: 12px;
        background-color: var(--secondary-color);
        border-radius: 8px;
        border: 1px solid var(--tertiary-color);
        font-size: 14px;
    }

    .register-form h2 {
        font-size: 24px;
        font-weight: 700;
        margin-bottom: 8px;
        color: var(--contrast-color);
    }

    .register-form p {
        color: var(--tertiary-color);
        margin-bottom: 24px;
        font-size: 14px;
    }

    .login-link {
        background: none;
        border: none;
        color: var(--blue);
        cursor: pointer;
        text-decoration: none;
        font-size: 14px;
        margin-top: 16px;
        display: block;
        text-align: center;
    }

    .login-link:hover {
        text-decoration: underline;
    }

    .login-link:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }
</style>