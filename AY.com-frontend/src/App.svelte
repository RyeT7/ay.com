<script>
  import {Router, Route} from "svelte-routing";
  import { routes } from "./lib/RouteConfig";
  import Auth from "./pages/Auth/Auth.svelte";
  import { theme } from "./lib/themeStore";
  import { onMount } from "svelte";
  import AdminAuth from "./pages/Auth/AdminAuth.svelte";
  // Initialize theme on app load
  onMount(() => {
    // Subscribe to theme to ensure it's applied on mount
    const unsubscribe = theme.subscribe(() => {});
    return unsubscribe;
  });
</script>

<Router>
  {#each routes as route (route)}
    <Route path={route.path}>
      {#if route.authRequired}
        <Auth RouteComponent={route.component} />
      {:else if route.adminOnly}
        <AdminAuth RouteComponent={route.component} />
      {:else}
          <route.component />
      {/if}
    </Route>
  {/each}

  <!-- <Route path="/"><Landing /></Route>
  <Route path="/register"><RegisterPartOne /></Route>
  <Route path="/register/section-2"><RegisterPartTwo /></Route>
  <Route path="/register/section-3"><RegisterPartThree /></Route>
  <Route path="/register/section-4"><RegisterPartFour /></Route>

  <Route path="/login"><Login /></Route>
  <Route path="/auth/callback"><GoogleLogin /></Route>

  <Route path="/home"><HomePage /></Route>
  <Route path="/tweet/:tweetId"><HomePage /></Route>
  <Route path="/bookmarks"><HomePage /></Route>
  <Route path="/messages"><HomePage /></Route>
  <Route path="/messages/:chatroom"><HomePage /></Route>
  <Route path="/explore"><HomePage /></Route>
  <Route path="/notification"><HomePage /></Route>
  <Route path="/settings"><HomePage /></Route>
  <Route path="/profile/:username"><HomePage /></Route>
  <Route path="/profile/:username/likes"><HomePage /></Route>
  <Route path="/profile/:username/replies"><HomePage /></Route>
  <Route path="/profile/:username/media"><HomePage /></Route>
  <Route path="/communities"><HomePage /></Route>
  <Route path="/create-community"><HomePage /></Route>

  <Route path="/logout"><Logout /></Route> -->
</Router>