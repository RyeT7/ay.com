<script lang="ts">
    import { onMount, type Component } from "svelte";
    import { getAccessToken, getUserRole } from "../../lib/Middleware";
    import { navigate } from "svelte-routing";

    const {RouteComponent} : {
        RouteComponent: Component
    } = $props();

    let authenticated: boolean = $state(true);

    onMount(async () => {
        const token = await getAccessToken();
        const role = await getUserRole();
        if(token) {
            if(role === "admin") {
                navigate("/admin/premium-requests");
            } else if(role === "user") {
                navigate("/home");
            } else {
                authenticated = false;
            }
            navigate("/home");
        } else {
            authenticated = false;
        }
    });
</script>

{#if !authenticated}
    <RouteComponent />
{/if}