<script lang="ts">
  import { onMount } from "svelte";
  import { Search, TrendingUp, Users, Verified } from "lucide-svelte";
  import { getAccessToken } from "../../lib/Middleware";
  import { getHashtag, formatNumber } from "../../lib/action";
  import type { Hashtag, UserProfile } from "../../lib/interface";
  import { navigate } from "svelte-routing";

  let recentSearches: string[] = $state([]);
  let trendingHashtags: Hashtag[] = $state([]);
  let topUsers: UserProfile[] = $state([]);
  let isLoading: boolean = $state(true);

  const getTopUsers = async () => {
      const token = await getAccessToken();
      const res = await fetch("http://localhost:7900/api/user/get-user-profiles", {
        method: "POST",
        headers: {
          "Content-type": "application/json",
          "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
          bySearch: false,
          query: "",
          byProvidedIds: false,
          hasLimit: true,
          limit: 3,
          orderDescBy: "followers_count",
          orderAscBy: "",
          byPage: false,
          page: 0,
          includeUser: false,
          includeNotAllowedUserIds: true,
        }),
      });

      if (res.ok) {
        const data = await res.json();
        topUsers = data.data.userProfiles || [];
      }
  };

  const getTrendingHashtags = async () => {
      const hashtags = await getHashtag(5, "tweet_count");
      trendingHashtags = hashtags || [];
  };

  const retrieveRecentSearches = () => {
    const saved = localStorage.getItem("recentSearches");
    if (saved) {
      recentSearches = JSON.parse(saved);
    }
  };

  const clearRecentSearches = () => {
    recentSearches = [];
    localStorage.removeItem("recentSearches");
  };

  const searchFromRecent = () => {
    navigate("/explore");
  };

  const redirectToProfile = (username: string) => {
    window.location.href = `/profile/${username}`;
  };

  onMount(async () => {
    retrieveRecentSearches();
    await Promise.all([getTrendingHashtags(), getTopUsers()]);
    isLoading = false;
  });
</script>

<aside class="right-sidebar">
  {#if recentSearches.length > 0}
    <div class="sidebar-section">
      <div class="section-header">
        <Search size={20} />
        <h3>Recent Searches</h3>
        {#if recentSearches.length > 0}
        <button type="button" class="clear-btn" onclick={clearRecentSearches}>
            Clear all
        </button>
        {/if}
      </div>
      <div class="recent-searches">
        {#each recentSearches as search, index (index)}
          <div class="recent-search-item">
            <button type="button" class="search-query" onclick={() => searchFromRecent()}>
              <Search size={16} />
              <span>{search}</span>
            </button>
          </div>
        {/each}
      </div>
    </div>
  {/if}

  <div class="sidebar-section">
    <div class="section-header">
      <TrendingUp size={20} />
      <h3>What's happening</h3>
    </div>
    <div class="trending-content">
      {#if isLoading}
        <div class="trending-item-skeleton"></div>
        <div class="trending-item-skeleton"></div>
        <div class="trending-item-skeleton"></div>
        <div class="trending-item-skeleton"></div>
        <div class="trending-item-skeleton"></div>
      {:else if trendingHashtags.length > 0}
        {#each trendingHashtags as hashtag, index (hashtag.hashtag)}
          <button type="button" class="trending-item">
            <div class="trending-rank">
              {index + 1}
            </div>
            <div class="trending-info">
              <p class="trending-title">{hashtag.hashtag}</p>
              <p class="trending-count">{formatNumber(hashtag.tweetCount || 0)} posts</p>
            </div>
          </button>
        {/each}
      {:else}
        <div class="no-data">
          <p>No trending topics available</p>
        </div>
      {/if}
    </div>
  </div>
  <div class="sidebar-section premium-section">
    <div class="premium-header">      <div class="premium-icon">
        <Verified fill="var(--blue)" size={24} />
      </div>
      <h3>Get Premium</h3>
    </div>
    <div class="premium-content">
      <p class="premium-description">Unlock exclusive features and get verified!</p>
      <div class="premium-features">
        <div class="feature-item">
          <Verified fill="var(--blue)" size={16} />
          <span>Blue checkmark verification</span>
        </div>
        <div class="feature-item">
          <TrendingUp size={16} />
          <span>Priority in conversations</span>
        </div>
        <div class="feature-item">
          <Users size={16} />
          <span>Exclusive content access</span>
        </div>
      </div>      <button type="button" class="premium-btn" onclick={() => navigate("/premium")}>
        <Verified fill="var(--contrast-color)" size={18} />
        Join Premium
      </button>
    </div>
  </div>

  <div class="sidebar-section">
    <div class="section-header">
      <Users size={20} />
      <h3>Who to follow</h3>
    </div>
    <div class="users-content">
      {#if isLoading}
        <div class="user-item-skeleton"></div>
        <div class="user-item-skeleton"></div>
        <div class="user-item-skeleton"></div>
      {:else if topUsers.length > 0}
        {#each topUsers as user (user)}
          <div class="user-item">
            <button type="button" class="user-info" onclick={() => redirectToProfile(user.username)}>
              <div class="user-avatar">
                <img src={user.profilePicture} alt={user.name} />
              </div>
              <div class="user-details">
                <div class="user-name-container">
                  <p class="user-name">{user.name}</p>
                  {#if user.isVerified}
                    <Verified fill="#1d9bf0" />
                  {/if}
                </div>
                <p class="user-username">@{user.username}</p>
              </div>
            </button>
          </div>
        {/each}
      {:else}
        <div class="no-data">
          <p>No users to follow</p>
        </div>
      {/if}
    </div>
  </div>
</aside>

<style>
  .right-sidebar {
    width: 350px;
    padding: 20px;
    height: 100vh;
    overflow-y: auto;
    border-left: 1px solid var(--tertiary-color);
    background-color: var(--primary-color);
  }

  .sidebar-section {
    background-color: var(--secondary-color);
    border-radius: 16px;
    margin-bottom: 20px;
    overflow: hidden;
    border: 1px solid var(--tertiary-color);
  }

  .section-header {
    padding: 16px 20px;
    border-bottom: 1px solid var(--tertiary-color);
    display: flex;
    align-items: center;
    gap: 8px;
    background-color: var(--secondary-color);
  }

  .section-header h3 {
    font-size: 20px;
    font-weight: 800;
    color: var(--contrast-color);
    margin: 0;
    flex: 1;
  }

  .clear-btn {
    background: none;
    border: none;
    color: var(--blue);
    font-size: 14px;
    cursor: pointer;
    padding: 4px 8px;
    border-radius: 8px;
    transition: background-color 0.2s;
  }

  .clear-btn:hover {
    background-color: var(--tertiary-color);
  }

  .recent-searches {
    padding: 8px 0;
  }

  .recent-search-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 20px;
    transition: background-color 0.2s;
  }

  .recent-search-item:hover {
    background-color: var(--tertiary-color);
  }

  .search-query {
    display: flex;
    align-items: center;
    gap: 12px;
    background: none;
    border: none;
    color: var(--contrast-color);
    font-size: 15px;
    cursor: pointer;
    flex: 1;
    text-align: left;
  }

  .trending-content {
    padding: 8px 0;
  }

  .trending-item {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 20px;
    background: none;
    border: none;
    cursor: pointer;
    transition: background-color 0.2s;
    text-align: left;
  }

  .trending-item:hover {
    background-color: var(--tertiary-color);
  }

  .trending-rank {
    font-size: 18px;
    font-weight: 700;
    color: var(--blue);
    width: 24px;
    text-align: center;
  }

  .trending-info {
    flex: 1;
  }

  .trending-title {
    font-size: 15px;
    font-weight: 700;
    color: var(--contrast-color);
    margin: 0 0 4px 0;
  }

  .trending-count {
    font-size: 13px;
    color: var(--tertiary-color);
    margin: 0;
  }

  .users-content {
    padding: 8px 0;
  }

  .user-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 20px;
    transition: background-color 0.2s;
  }

  .user-item:hover {
    background-color: var(--tertiary-color);
  }

  .user-info {
    display: flex;
    align-items: center;
    gap: 12px;
    background: none;
    border: none;
    cursor: pointer;
    flex: 1;
    text-align: left;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-details {
    flex: 1;
  }

  .user-name-container {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .user-name {
    font-size: 15px;
    font-weight: 700;
    color: var(--contrast-color);
    margin: 0 0 2px 0;
  }

  .user-username {
    font-size: 14px;
    color: var(--tertiary-color);
    margin: 0 0 2px 0;
  }

  .trending-item-skeleton,
  .user-item-skeleton {
    height: 60px;
    background: linear-gradient(90deg, var(--secondary-color) 25%, var(--tertiary-color) 50%, var(--secondary-color) 75%);
    background-size: 200% 100%;
    animation: pulse 1.5s infinite;
    margin: 8px 20px;
    border-radius: 8px;
  }

  .no-data {
    padding: 20px;
    text-align: center;
  }

  .no-data p {
    color: var(--tertiary-color);
    margin: 0;
    font-size: 14px;
  }

  @keyframes pulse {
    0% {
      background-position: -200% 0;
    }
    100% {
      background-position: 200% 0;
    }
  }

  .right-sidebar::-webkit-scrollbar {
    width: 6px;
  }

  .right-sidebar::-webkit-scrollbar-track {
    background: var(--primary-color);
  }

  .right-sidebar::-webkit-scrollbar-thumb {
    background: var(--tertiary-color);
    border-radius: 3px;
  }

  .right-sidebar::-webkit-scrollbar-thumb:hover {
    background: var(--contrast-color);
  }
  .premium-section {
    background: linear-gradient(135deg, var(--blue) 0%, var(--blue-hover) 100%);
    border: 1px solid var(--blue);
    position: relative;
    overflow: hidden;
    animation: premiumGlow 3s ease-in-out infinite alternate;
  }

  @keyframes premiumGlow {
    0% {
      box-shadow: 0 0 5px rgba(29, 155, 240, 0.3);
    }
    100% {
      box-shadow: 0 0 20px rgba(29, 155, 240, 0.6), 0 0 30px rgba(29, 155, 240, 0.3);
    }
  }

  .premium-section:hover {
    transform: translateY(-2px);
    transition: transform 0.3s ease;
  }

  .premium-header {
    padding: 20px 20px 16px 20px;
    display: flex;
    align-items: center;
    gap: 12px;
    border-bottom: 1px solid rgba(255,255,255,0.2);
    background: rgba(255,255,255,0.05);
  }
  .premium-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    background: var(--secondary-color);
    border-radius: 50%;
    opacity: 0.8;
  }
  .premium-header h3 {
    color: var(--contrast-color);
    font-size: 20px;
    font-weight: 800;
    margin: 0;
    text-shadow: 0 1px 2px rgba(0,0,0,0.1);
  }

  .premium-content {
    padding: 20px;
    position: relative;
    z-index: 1;
  }
  .premium-description {
    color: var(--contrast-color);
    opacity: 0.9;
    font-size: 16px;
    font-weight: 600;
    margin: 0 0 16px 0;
    text-shadow: 0 1px 2px rgba(0,0,0,0.1);
  }

  .premium-features {
    margin-bottom: 20px;
  }
  .feature-item {
    display: flex;
    align-items: center;
    gap: 12px;
    margin-bottom: 12px;
    color: var(--contrast-color);
    opacity: 0.9;
    font-size: 14px;
    font-weight: 500;
  }

  .feature-item:last-child {
    margin-bottom: 0;
  }  .feature-item :global(svg) {
    color: var(--contrast-color);
    opacity: 0.8;
    flex-shrink: 0;
  }
  .premium-btn {
    width: 100%;
    background: var(--secondary-color);
    border: 2px solid var(--tertiary-color);
    color: var(--contrast-color);
    font-size: 16px;
    font-weight: 700;
    padding: 12px 16px;
    border-radius: 25px;
    cursor: pointer;
    transition: all 0.3s ease;
    backdrop-filter: blur(10px);
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
    text-shadow: 0 1px 2px rgba(0,0,0,0.1);
    opacity: 0.9;
  }
  .premium-btn:hover {
    background: var(--tertiary-color);
    border-color: var(--contrast-color);
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(0,0,0,0.15);
    opacity: 1;
  }
  .premium-btn:active {
    transform: translateY(0);
  }

  /* Premium section entrance animation */
  .premium-section {
    animation: premiumGlow 3s ease-in-out infinite alternate;
  }

  @keyframes premiumGlow {
    0% {
      box-shadow: 0 0 5px rgba(29, 155, 240, 0.3);
    }
    100% {
      box-shadow: 0 0 20px rgba(29, 155, 240, 0.6), 0 0 30px rgba(29, 155, 240, 0.3);
    }
  }

  /* Hover effect for the entire premium section */
  .premium-section:hover {
    transform: translateY(-2px);
    transition: transform 0.3s ease;
  }
</style>