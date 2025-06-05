<script lang="ts">
  import { Bell, Bookmark, Home, MessageCircleMore, MoreHorizontal, PersonStanding, Search } from "@lucide/svelte";

  const {activeMenu, showModal, user} = $props();
</script>

<aside class="left-bar-container">
  <div class="left-container">
    <div class="left-logo">
      <img src="https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/assets/AY-dot-com-dark.jpg" alt="">
    </div>

    <nav class="left-nav">
      <a href="/home" class="left-menu" class:active={activeMenu==="Home"}>
        <Home />
        Home
      </a>
      <a href="#" class="left-menu" class:active={activeMenu==="Explore"}>
        <Search />
        Explore
      </a>
      <a href="#" class="left-menu" class:active={activeMenu==="Notifications"}>
        <Bell />
        Notifications
      </a>
      <a href="#" class="left-menu" class:active={activeMenu==="Messages"}>
        <MessageCircleMore />
        Messages
      </a>
      <a href="/bookmarks" class="left-menu" class:active={activeMenu==="Bookmarks"}>
        <Bookmark />
        Bookmarks
      </a>
      <a href={"/profile/" + user.username} class="left-menu" class:active={activeMenu==="Profile"}>
        <PersonStanding />
        Profile
      </a>
      <a href="#" class="left-menu" class:active={activeMenu==="More"}>
        <MoreHorizontal />
        More
      </a>
    </nav>

    <button type="button" class="left-post-btn" onclick={() => showModal()}>
      Post
    </button>

    <div class="left-user-profile">
      <div class="left-user-profile-content">
        <img src={user.profilePicture} alt="Profile" />
        <div class="left-user-handler">
          <p class="left-user-nickname">{user.name}</p>
          <p class="left-username">@{user.username}</p>
        </div>
      </div>
      <MoreHorizontal />
    </div>
  </div>
</aside>