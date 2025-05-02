<script lang="ts">
    export let currentStep;

    const handleClick = (index: number) => {
        if (localStorage.getItem("registration_data") === null) {
            window.location.href = "/register";
        }

        if (index === 1){
            window.location.href = "/register";
            return;
        }

        if (index <= currentStep) {
            window.location.href = `/register/section-${index}`;
        }
    };
</script>

<div class="register-progress-bar">
    {#each [1, 2, 3, 4] as index (index)}
        <span
            role="aria-label={index}"
            on:click={() => handleClick(index)}
            class="register-progress"
            class:active={index <= currentStep}
        >
        </span>
    {/each}
</div>