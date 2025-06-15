<script lang="ts">
    import { onMount, type Component } from "svelte";
    import { getAccessToken } from "../../lib/Middleware";
    import { navigate } from "svelte-routing";

    const {RouteComponent} : {
        RouteComponent: Component
    } = $props();

    let authenticated: boolean = $state(true);

    onMount(async () => {
        const token = await getAccessToken();
        if(!token) {
            navigate("/login");
        } else {
            authenticated = true;
        }
    });
</script>

{#if authenticated}
    <RouteComponent />
{/if}