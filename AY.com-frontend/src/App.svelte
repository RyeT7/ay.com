<script>
  import {Router, Route} from "svelte-routing"
    import Landing from "./pages/Landing.svelte";
  import Register from "./pages/Register.svelte";
</script>

<Router>
  <Route path="/"><Landing /></Route>
  <Route path="/register"><Register /></Route>
</Router>