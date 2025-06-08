<script>
  import {Router, Route} from "svelte-routing";
  import Landing from "./pages/Landing.svelte";
  import GoogleLogin from "./pages/Login/GoogleLogin.svelte";
  import Login from "./pages/Login/Login.svelte";
  import RegisterPartOne from "./pages/Register/RegisterPartOne.svelte";
  import RegisterPartTwo from "./pages/Register/RegisterPartTwo.svelte";
  import RegisterPartThree from "./pages/Register/RegisterPartThree.svelte";
  import RegisterPartFour from "./pages/Register/RegisterPartFour.svelte";
  import HomePage from "./pages/Home/HomePage.svelte";
  import Logout from "./pages/Logout.svelte";
</script>

<Router>
  <Route path="/"><Landing /></Route>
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

  <Route path="/logout"><Logout /></Route>
</Router>