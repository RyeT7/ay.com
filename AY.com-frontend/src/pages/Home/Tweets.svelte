<script lang="ts">
    import { Heart, LucideBarChart, MessageCircle, Recycle, Share, Verified } from "@lucide/svelte";

    const tweets = [
    {
      id: 1,
      user: {
        name: "Jane Smith",
        handle: "janesmith",
        avatar: "./vite.svg"
      },
      content: "Just launched our new product! Check it out at example.com #innovation #tech",
      time: "2h",
      stats: {
        replies: 24,
        reposts: 142,
        likes: 847,
        views: "124.5K"
      },
      verified: true
    },
    {
      id: 2,
      user: {
        name: "Tech News",
        handle: "technews",
        avatar: "./vite.svg"
      },
      content: "Breaking: Major tech company announces new AI features for their flagship product. This could change how we interact with technology. #AI #TechNews",
      time: "4h",
      stats: {
        replies: 342,
        reposts: 1024,
        likes: 5382,
        views: "1.2M"
      },
      verified: true
    },
    {
      id: 3,
      user: {
        name: "Travel Enthusiast",
        handle: "travelguru",
        avatar: "./vite.svg"
      },
      content: "The sunrise at this beach was absolutely breathtaking! Definitely worth waking up at 5am. #travel #beachlife #sunrise",
      time: "6h",
      stats: {
        replies: 56,
        reposts: 87,
        likes: 1243,
        views: "45.2K"
      },
      verified: false
    },
    {
      id: 4,
      user: {
        name: "Coding Tips",
        handle: "codetips",
        avatar: "./vite.svg"
      },
      content: "Pro tip: Learn keyboard shortcuts for your IDE. It will save you hours of development time in the long run. What's your favorite shortcut? #coding #developerlife",
      time: "8h",
      stats: {
        replies: 128,
        reposts: 256,
        likes: 1024,
        views: "89.7K"
      },
      verified: true
    }
  ];

  function formatNumber(num: number) {
    if (num >= 1000000) {
      return (num / 1000000).toFixed(1) + "M";
    } else if (num >= 1000) {
      return (num / 1000).toFixed(1) + "K";
    }
    return num.toString();
  }
</script>

<main class="main-content">
    <header class="main-header">
        <div class="header-content">
            <h1>Home</h1>
        </div>

        <div class="tabs">
            <button type="button" class="tab active">For you</button>
            <button type="button" class="tab">Following</button>
        </div>
    </header>

    <div class="compose-tweet">
        <div class="compose-content">
            <img src="/placeholder.svg?height=48&width=48" alt="Your avatar" />
            <div class="compose-input-area">
                <textarea placeholder="What's happening?"></textarea>
                <div class="compose-actions">
                    <button type="button" class="post-tweet-button" disabled>Post</button>
                </div>
            </div>
        </div>
    </div>

    <div class="tweets-container">
        {#each tweets as tweet (tweet)}
            <article class="tweet">
                <div class="tweet-content">
                    <img src={tweet.user.avatar || "/placeholder.svg"} alt={tweet.user.name} class="tweet-avatar" />
                    <div class="tweet-body">
                        <div class="tweet-header">
                            <span class="tweet-author">{tweet.user.name}</span>
                                {#if tweet.verified}
                                <Verified fill="#1d9bf0" />
                                {/if}
                            <span class="tweet-meta">@{tweet.user.handle} · {tweet.time}</span>
                        </div>
                        <p class="tweet-text">{tweet.content}</p>
                        <div class="tweet-actions">
                            <button type="button" class="tweet-action reply">
                                <div class="action-icon">
                                    <MessageCircle />
                                </div>
                                <span>{formatNumber(tweet.stats.replies)}</span>
                            </button>
                            <button type="button" class="tweet-action repost">
                                <div class="action-icon">
                                    <Recycle />
                                </div>
                                <span>{formatNumber(tweet.stats.reposts)}</span>
                            </button>
                            <button type="button" class="tweet-action like">
                                <div class="action-icon">
                                    <Heart />
                                </div>
                                <span>{formatNumber(tweet.stats.likes)}</span>
                            </button>
                            <button type="button" class="tweet-action views">
                                <div class="action-icon">
                                    <LucideBarChart />
                                </div>
                                <span>{tweet.stats.views}</span>
                            </button>
                            <button type="button" class="tweet-action share">
                                <div class="action-icon">
                                    <Share />
                                </div>
                            </button>
                        </div>
                    </div>
                </div>
            </article>
        {/each}
    </div>
</main>