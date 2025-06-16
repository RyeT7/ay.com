<script lang="ts">
  import { Bell, Bookmark, Home, MessageCircleMore, MoreHorizontal, PersonStanding, Scroll, Search, Sun, Moon, LogOut } from "@lucide/svelte";
  import { Settings, Verified } from "lucide-svelte";
  import { navigate } from "svelte-routing";
  import { theme, toggleTheme } from "../../lib/themeStore";

  const {activeMenu, showModal, user} = $props();

  const changePage = (tab: string) => {
    if(tab === "Home") {
      navigate("/home");
    } else if(tab === "Explore"){
      navigate("/explore");
    } else if(tab === "Notification"){
      navigate("/notification");
    } else if(tab === "Messages"){
      navigate("/messages");
    } else if(tab === "Bookmarks"){
      navigate("/bookmarks");
    } else if(tab === "Profile"){
      navigate(`/profile/${user.username}`);
    } else if(tab === "Settings"){
      navigate("/settings");
    } else if(tab === "Communities"){
      navigate("/communities");
    } else if(tab === "Premium"){
      navigate("/premium");
    } else {
      navigate("/home");
    }
  };
  const handleLogout = async () => {
    navigate("/logout");
  };
</script>

<aside class="left-bar-container">
  <div class="left-container">
    <div class="left-logo">
      <img src="https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/assets/AY-dot-com-dark.jpg" alt="">
    </div>
    <nav class="left-nav">
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Home");}} class="left-menu" class:active={activeMenu==="Home"}>
        <Home />
        <span class="menu-text">Home</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Explore");}} class="left-menu" class:active={activeMenu==="Explore"}>
        <Search />
        <span class="menu-text">Explore</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Notification");}} class="left-menu" class:active={activeMenu==="Notifications"}>
        <Bell />
        <span class="menu-text">Notifications</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Messages");}} class="left-menu" class:active={activeMenu==="Messages"}>
        <MessageCircleMore />
        <span class="menu-text">Messages</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Bookmarks");}} class="left-menu" class:active={activeMenu==="Bookmarks"}>
        <Bookmark />
        <span class="menu-text">Bookmarks</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Communities");}} class="left-menu" class:active={activeMenu==="Communities"}>
        <Scroll />
        <span class="menu-text">Community</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Profile");}} class="left-menu" class:active={activeMenu==="Profile"}>
        <PersonStanding />
        <span class="menu-text">Profile</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Premium");}} class="left-menu" class:active={activeMenu==="Premium"}>
        <Verified />
        <span class="menu-text">Premium</span>
      </button>
      <button type="button" onclick={(e: MouseEvent) => {e.preventDefault(); changePage("Settings");}} class="left-menu" class:active={activeMenu==="More"}>
        <Settings />
        <span class="menu-text">Settings</span>
      </button>
    </nav>

    <button type="button" class="left-post-btn" onclick={() => showModal()}>
      Post
    </button>    <div class="left-user-profile">
      <div class="left-user-profile-content">
        <div class="left-user-profile-picture">
          <img src={user.profilePicture} alt="Profile" />
        </div>
        <div class="left-user-handler">
          <p class="left-user-nickname">{user.name}</p>
          <p class="left-username">@{user.username}</p>
        </div>
      </div>
      <MoreHorizontal />
    </div>

    <button type="button" class="theme-toggle" onclick={toggleTheme}>
      {#if $theme === "dark"}
        <Sun size={20} />
        Light Mode
      {:else}
        <Moon size={20} />
        Dark Mode
      {/if}
    </button>

    <button type="button" class="logout-btn" onclick={async () => {await handleLogout();}}>
      <LogOut size={20} />
      Logout
    </button>
  </div>
</aside>