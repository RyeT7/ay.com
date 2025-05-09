<script lang="ts">
    import { onMount } from "svelte";
    import type { User } from "../../lib/interface";
    import { logout } from "../../lib/Logout";
    import { getAccessToken } from "../../lib/Middleware";
    import CreateTweetModal from "./CreateTweetModal.svelte";
    import LeftBar from "./LeftBar.svelte";
    import Tweets from "./Tweets.svelte";
  import TweetReplies from "./TweetReplies.svelte";

    const currentMenu = "Home";

    let createTweet: boolean = $state(false);
    let currUser: User | null = $state(null);
    let currTweet: string | null = $state(null);

    const fetchUser = async () => {
      const token = await getAccessToken();
      const res = await fetch("http://localhost:7900/api/user/get-user", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
      });

      if(res.ok) {
        return await res.json();
      } else {
        await logout();
      }
    };

    onMount(async () => {
      currUser = await fetchUser();
    });
</script>

<div class="home-container">
  {#if currUser === null}
    <div>
      Loading...
    </div>
  {:else}
    <LeftBar activeMenu={currentMenu} showModal={() => createTweet = true} user={currUser} />
    {#if currTweet === null}
      <Tweets showModal={() => createTweet = true} user={currUser} getTweetById={(tweetId: string) => {currTweet = tweetId;}} />
    {:else}
      <TweetReplies tweetId={currTweet} back={() => currTweet = null} getReply={(tweetId: string) => {currTweet = tweetId;}} />
    {/if}
    <div>help</div>
    {#if createTweet && currUser}
      <CreateTweetModal closeModal={() => createTweet = false} user={currUser} repliesTo={currTweet} />
    {/if}
  {/if}
</div>