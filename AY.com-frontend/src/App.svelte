<script>
  import {Router, Route} from "svelte-routing"
    import Landing from "./pages/Landing.svelte";
  import Register from "./pages/Register.svelte";
  import GoogleLogin from "./pages/GoogleCallback/GoogleLogin.svelte";
  import Login from "./pages/Login.svelte";
</script>

<Router>
  <Route path="/"><Landing /></Route>
  <Route path="/register"><Register /></Route>
  <Route path="/login"><Login /></Route>
  <Route path="/auth/callback"><GoogleLogin /></Route>
</Router>