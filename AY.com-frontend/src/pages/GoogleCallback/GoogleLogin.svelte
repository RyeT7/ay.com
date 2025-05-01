<script lang="ts">
    import { onMount } from 'svelte';

    onMount(async () => {
        const urlParams = new URLSearchParams(window.location.search);
        const code = urlParams.get('code');

        const res = await fetch('http://localhost:7900/api/auth/google/login', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify({ 'code': code })
        });

        const data = await res.json();
        if (data.status === 'success') {
            localStorage.setItem('token', data.token);
            window.location.href = '/';
        }
    });
</script>

<h1>Logging in...</h1>