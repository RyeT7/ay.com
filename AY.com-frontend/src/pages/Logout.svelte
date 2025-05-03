<script lang="ts">
  import { onMount } from "svelte";
  import { logout } from "../lib/Logout";

    onMount(async () => {
        await logout();
    });
</script>