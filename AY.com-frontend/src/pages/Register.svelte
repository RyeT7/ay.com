<script>
    let days = Array.from({length:31}, (_, i) => i + 1);
    const currentYear = new Date().getFullYear();
    let years = Array.from({length:currentYear - 1970 + 1}, (_, i) => currentYear - i);
</script>

<div class="register-container">
    <form action="" method="post" class="register-form">
        <h1>Create your account</h1>
        <div class="register-input">
            <label for="name">Name</label>
            <input type="text" name="name" id="name" required>
        </div>
        <div class="register-input">
            <label for="username">Username</label>
            <input type="text" name="username" id="username" required>
        </div>
        <div class="register-input">
            <label for="email">Email</label>
            <input type="text" name="email" id="email" required>
        </div>
        <div class="register-input">
            <label for="password">Password</label>
            <input type="password" name="password" id="password" required>
        </div>
        <div class="register-input">
            <label for="password">Confirm your password</label>
            <input type="password" name="confpass" id="confpass" required>
        </div>
        <div class="register-input">
            <label for="profile-picture">Profile Picture</label>
            <input type="file" name="profile-picture" id="profile-picture" accept=".jpg, .jpeg, .png">
        </div>
        <div class="register-input">
            <label for="banner">Banner</label>
            <input type="file" name="banner" id="banner" accept=".jpg, .jpeg, .png">
        </div>
        <div class="register-input">
            <p>Date of Birth</p>
            <div class="dob-form">
                <select name="month" id="month" required>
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
                <select name="day" id="day" required>
                    <option value="" disabled selected>Day</option>
                    {#each days as day}
                        <option value="{day}">{day}</option>
                    {/each}
                </select>
                <select name="year" id="year" required>
                    <option value="" disabled selected>Year</option>
                    {#each years as year}
                        <option value="{year}">{year}</option>
                    {/each}
                </select>
            </div>
        </div>
        <button class="sign-up-btn" type="submit">Sign Up</button>
        <a href="/login">Already have an account?</a>
    </form>
</div>