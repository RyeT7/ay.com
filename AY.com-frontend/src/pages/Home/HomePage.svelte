<script lang="ts">
    import { onMount } from "svelte";
    import type { User } from "../../lib/interface";
    import { logout } from "../../lib/Logout";
    import { getAccessToken } from "../../lib/Middleware";
    import CreateTweetModal from "./CreateTweetModal.svelte";
    import LeftBar from "./LeftBar.svelte";
    import Tweets from "./Tweets.svelte";
    import TweetReplies from "./TweetReplies.svelte";
    import Bookmarks from "./Bookmarks.svelte";
    import ProfilePage from "./ProfilePage.svelte";
    import MessagePage from "./Message/MessagePage.svelte";
    import Communities from "./Community/Communities.svelte";
    import CreateCommunity from "./Community/CreateCommunity.svelte";
    import CommunityDetail from "./Community/CommunityDetail.svelte";
    import Explore from "./Explore.svelte";
    import RightSideBar from "./RightSideBar.svelte";
  import Premium from "./Premium.svelte";    let currentMenu: string = $state("");
  import { PlusIcon } from "lucide-svelte";
  import Settings from "./Settings.svelte";
  import Notification from "./Notification.svelte";
    let url: string = $state(window.location.pathname || "");
    let createTweet: boolean = $state(false);
    let currUser: User | null = $state(null);
    let currTweet: string | null = $state(null);
    let currChatroom: string | null = $state(null);
    let isDesktop: boolean = $state(false);

    let path = $derived((): string => url.split("/")[1]);
    let page = $derived((): string => {
      if(path() === "home") {
        return "Home";
      } else if(path() === "tweet"){
        return "Reply";
      } else if(path() === "bookmarks") {
        return "Bookmarks";
      } else if(path() === "profile") {
        return "Profile";
      } else if(path() === "messages"){
        return "Messages";
      } else if(path() === "communities"){
        return "Communities";
      } else if(path() === "create-community"){
        return "Create Community";
      } else if(path() === "community"){
        return "Community";
      } else if(path() === "explore"){
        return "Explore";
      } else if(path() === "premium"){
        return "Premium";
      } else if(path() === "settings"){
        return "Settings";
      } else if(path() === "notification"){
        return "Notifications";
      } else {
        return "Loading";
      }
    });

    $effect(() => {
      if (path() === "tweet") {
        currTweet = url.split("/")[2] || null;
      } else {
        currTweet = null;
      }

      if (path() === "messages") {
        currChatroom = url.split("/")[2] || null;
      } else {
        currChatroom = null;
      }
    });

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
      const updateUrl = (): void => {
        url = window.location.pathname;
      };
      window.addEventListener("popstate", updateUrl);
      const updateScreenSize = () => {
        isDesktop = window.innerWidth > 1024;
      };

      updateScreenSize();
      window.addEventListener("resize", updateScreenSize);

      currUser = await fetchUser();

      if(path() === "home") {
        currentMenu = "Home";
      } else if(path() === "tweet"){
        currentMenu = "";
      } else if(path() === "bookmarks") {
        currentMenu = "Bookmarks";
      } else if(path() === "profile") {
        currentMenu = "Profile";
      } else if(path() === "messages"){
        currentMenu = "Messages";
      } else if(path() === "communities"){
        currentMenu = "Communities";
      } else if(path() === "create-community"){
        currentMenu = "Communities";
      } else if(path() === "community"){
        currentMenu = "Communities";
      } else if(path() === "explore"){
        currentMenu = "Explore";
      } else if(path() === "premium"){
        currentMenu = "Premium";
      } else if(path() === "settings"){
        currentMenu = "Settings";
      } else if(path() === "notification"){
        currentMenu = "Notifications";
      } else {
        currentMenu = "";
      }
    });
</script>

{#if currUser === null}
  <div>
    Loading...
  </div>
{:else}
<div class="home-container" class:chat-page={page() === "Messages"}>
    <LeftBar activeMenu={currentMenu} showModal={() => createTweet = true} user={currUser} />
    {#if page() === "Home"}
      <Tweets showModal={() => createTweet = true} user={currUser} {url} getTweetById={(tweetId: string) => {
        window.location.href = `/tweet/${tweetId}`;
      }} />
    {:else if page() === "Bookmarks"}
      <Bookmarks back={() => history.back()} getTweetById={(tweetId: string) => {
        window.location.href = `/tweet/${tweetId}`;
      }} />
    {:else if page() === "Reply"}
      <TweetReplies back={() => history.back()} getReply={(tweetId: string) => {
        window.location.href = `/tweet/${tweetId}`;
      }} />
    {:else if page() === "Profile"}
      <ProfilePage back={() => history.back()} profileUrl={url} username={url.split("/")[2] || ""} getTweetById={(tweetId: string) => {
        window.location.href = `/tweet/${tweetId}`;
      }} />
    {:else if page() === "Messages"}
      <MessagePage chatroomId={currChatroom} />
    {:else if page() === "Communities"}
      <Communities back={() => history.back()} />
    {:else if page() === "Create Community"}
      <CreateCommunity back={() => history.back()} />
    {:else if page() === "Community"}
      <CommunityDetail back={() => history.back()} communityId={url.split("/")[2] || ""} communityUrl={url} getTweetById={(tweetId: string) => {
        window.location.href = `/tweet/${tweetId}`;
      }} />
    {:else if page() === "Explore"}
      <Explore back={() => history.back()} getTweetById={(tweetId: string) => {
        window.location.href = `/tweet/${tweetId}`;
      }} />
    {:else if page() === "Premium"}
      <Premium back={() => history.back()} />
    {:else if page() === "Settings"}
      <Settings />
    {:else if page() === "Notifications"}
      <Notification />
    {/if}
    {#if (page() !== "Messages" && page() !== "Settings") && isDesktop}
      <RightSideBar />
    {/if}
    {#if createTweet && currUser}
      <CreateTweetModal closeModal={() => createTweet = false} user={currUser} repliesTo={currTweet} />
    {/if}
    <button type="button" class="mobile-fab" onclick={() => createTweet = true} aria-label="Create new tweet">
      <PlusIcon />
    </button>
  </div>
{/if}