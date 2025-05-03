<script lang="ts">
    import { onMount } from "svelte";
    import LeftBar from "./LeftBar.svelte";
  import Tweets from "./Tweets.svelte";

    let currentMenu = "Home";

    onMount(async () => {
        // await refresh();
    });
</script>

<div class="home-container">
  <LeftBar activeMenu={currentMenu} />
  <Tweets />
  <div>help</div>
</div>