<script lang="ts">
  import { Bell, Bookmark, Home, MessageCircleMore, MoreHorizontal, PersonStanding, Search } from "@lucide/svelte";

  const {activeMenu} = $props();
</script>

<aside class="left-bar-container">
    <div class="left-container">
      <div class="left-logo">
        <img src="./AY-dot-com-dark.jpg" alt="">
      </div>

      <nav class="left-nav">
        <a href="#" class="left-menu" class:active={activeMenu==="Home"}>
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
        <a href="#" class="left-menu" class:active={activeMenu==="Bookmarks"}>
          <Bookmark />
          Bookmarks
        </a>
        <a href="#" class="left-menu" class:active={activeMenu==="Profile"}>
          <PersonStanding />
          Profile
        </a>
        <a href="#" class="left-menu" class:active={activeMenu==="More"}>
          <MoreHorizontal />
          More
        </a>
      </nav>

      <button type="button" class="left-post-btn">
        Post
      </button>

      <div class="left-user-profile">
        <div class="left-user-profile-content">
          <img src="./vite.svg" alt="Profile" />
          <div class="left-user-handler">
            <p class="left-user-nickname">Name</p>
            <p class="left-username">@handler</p>
          </div>
        </div>
        <MoreHorizontal />
      </div>
    </div>
  </aside>