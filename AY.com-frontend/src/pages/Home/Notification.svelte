<script lang="ts">
  import { ArrowLeft } from "lucide-svelte";
  import type { Retweet, Tweet, TweetMessage, TweetPoll, TweetType, UserProfile } from "../../lib/interface.js";
  import { Verified } from "@lucide/svelte";

  function createTimestamp(hoursAgo = 0): { seconds: number; nanos: number } {
    const now = new Date();
    const timestamp = new Date(now.getTime() - hoursAgo * 60 * 60 * 1000);
    return {
      seconds: Math.floor(timestamp.getTime() / 1000),
      nanos: (timestamp.getTime() % 1000) * 1000000,
    };
  }

  export const mockUserProfiles: UserProfile[] = [
    {
      name: "Sarah Chen",
      username: "sarahchen",
      profilePicture: "/placeholder.svg?height=40&width=40",
      banner: "/placeholder.svg?height=200&width=600",
      joinedWhen: createTimestamp(8760),
      followersCount: 12500,
      followingCount: 850,
      bio: "Frontend Developer | React enthusiast | Coffee lover ☕ Building amazing user experiences",
      isFollowing: false,
      isFollower: true,
      isVerified: true,
      isBlocked: false,
      isCurrentUser: false,
    },
    {
      name: "Alex Rodriguez",
      username: "alexdev",
      profilePicture: "/placeholder.svg?height=40&width=40",
      banner: "/placeholder.svg?height=200&width=600",
      joinedWhen: createTimestamp(4380),
      followersCount: 8900,
      followingCount: 1200,
      bio: "Full-stack developer | Open source contributor | Tech enthusiast 🚀",
      isFollowing: true,
      isFollower: false,
      isVerified: false,
      isBlocked: false,
      isCurrentUser: false,
    },
    {
      name: "Emma Wilson",
      username: "emmawilson",
      profilePicture: "/placeholder.svg?height=40&width=40",
      banner: "/placeholder.svg?height=200&width=600",
      joinedWhen: createTimestamp(17520),
      followersCount: 15600,
      followingCount: 650,
      bio: "UI/UX Designer | Creating beautiful interfaces | Design systems advocate ✨",
      isFollowing: true,
      isFollower: true,
      isVerified: true,
      isBlocked: false,
      isCurrentUser: false,
    },
    {
      name: "Current User",
      username: "currentuser",
      profilePicture: "/placeholder.svg?height=40&width=40",
      banner: "/placeholder.svg?height=200&width=600",
      joinedWhen: createTimestamp(2190),
      followersCount: 450,
      followingCount: 320,
      bio: "Software Engineer | Learning in public | Tech blogger 📝",
      isFollowing: false,
      isFollower: false,
      isVerified: false,
      isBlocked: false,
      isCurrentUser: true,
    },
  ];

  const tweetMessage1: TweetMessage = {
    content: "Just shipped a new React component library! The developer experience is amazing 🚀 #React #WebDev",
    media: ["/placeholder.svg?height=200&width=300"],
  };

  const tweetMessage2: TweetMessage = {
    content: "Working on an exciting AI project. The possibilities are endless! #AI #TechNews",
  };

  const tweetMessage3: TweetMessage = {
    content: "Beautiful sunset today! Nature never fails to amaze me 🌅",
    media: ["/placeholder.svg?height=300&width=400", "/placeholder.svg?height=300&width=400"],
  };

  const tweetPoll1: TweetPoll = {
    content: "What's your favorite programming language for web development?",
    participants: "1,234",
    option1: "JavaScript",
    option1count1: 450,
    option2: "TypeScript",
    option1count2: 380,
    option3: "Python",
    option1count3: 250,
    option4: "Go",
    option1count4: 154,
  };

  const retweet1: Retweet = {
    repostedTweetId: "original-tweet-123",
    repostedTweetUsernickname: "Tech Guru",
    repostedTweetUsername: "techguru",
    repostedTweetProfilePicture: "/placeholder.svg?height=40&width=40",
    repostedTweetIsVerified: true,
    repostedTweetIsAdvertisement: false,
    repostedTweetType: "TweetMessage",
    repostedTweetContent: "The future of web development is here! Excited to see what's coming next.",
    repostedTweetMedia: ["/placeholder.svg?height=200&width=350"],
    repostedTweetLikes: 1250,
    repostedTweetComments: 89,
    repostedTweetReposts: 234,
    userReposted: true,
    repostedTweetCreatedAt: createTimestamp(6),
  };

  export const mockTweets: Tweet[] = [
    {
      tweetId: "tweet-001",
      usernickname: "Sarah Chen",
      username: "sarahchen",
      userProfilePicture: "/placeholder.svg?height=40&width=40",
      isVerified: true,
      TweetType: { TweetMessage: tweetMessage1 },
      isAdvertisement: false,
      likeCount: 234,
      replyCount: 45,
      retweetCount: 67,
      createdAt: createTimestamp(2),
    },
    {
      tweetId: "tweet-002",
      usernickname: "Alex Rodriguez",
      username: "alexdev",
      userProfilePicture: "/placeholder.svg?height=40&width=40",
      isVerified: false,
      TweetType: { TweetMessage: tweetMessage2 },
      isAdvertisement: false,
      likeCount: 189,
      replyCount: 23,
      retweetCount: 34,
      createdAt: createTimestamp(4),
    },
    {
      tweetId: "tweet-003",
      usernickname: "Emma Wilson",
      username: "emmawilson",
      userProfilePicture: "/placeholder.svg?height=40&width=40",
      isVerified: true,
      TweetType: { TweetPoll: tweetPoll1 },
      isAdvertisement: false,
      likeCount: 567,
      replyCount: 123,
      retweetCount: 89,
      createdAt: createTimestamp(8),
    },
    {
      tweetId: "tweet-004",
      usernickname: "John Doe",
      username: "johndoe",
      userProfilePicture: "/placeholder.svg?height=40&width=40",
      isVerified: false,
      TweetType: { Retweet: retweet1 },
      isAdvertisement: false,
      likeCount: 45,
      replyCount: 12,
      retweetCount: 23,
      createdAt: createTimestamp(12),
    },
    {
      tweetId: "tweet-005",
      usernickname: "Emma Wilson",
      username: "emmawilson",
      userProfilePicture: "/placeholder.svg?height=40&width=40",
      isVerified: true,
      TweetType: { TweetMessage: tweetMessage3 },
      isAdvertisement: false,
      likeCount: 892,
      replyCount: 156,
      retweetCount: 234,
      createdAt: createTimestamp(24),
    },
  ];

  interface Notification {
    notificationId: string;
    type: string;
    user: UserProfile;
    thread?: Tweet;
    timestamp: string;
    read: boolean;
  }

  export const mockNotifications: Notification[] = [
    {
      notificationId: "notif-001",
      type: "like",
      user: mockUserProfiles[0],
      thread: mockTweets[0],
      timestamp: "5m",
      read: false,
    },
    {
      notificationId: "notif-002",
      type: "follow",
      user: mockUserProfiles[1],
      timestamp: "1h",
      read: false,
    },
    {
      notificationId: "notif-003",
      type: "repost",
      user: mockUserProfiles[2],
      thread: mockTweets[1],
      timestamp: "3h",
      read: true,
    },
    {
      notificationId: "notif-004",
      type: "mention",
      user: mockUserProfiles[1],
      thread: {
        tweetId: "tweet-mention-001",
        usernickname: "Alex Rodriguez",
        username: "alexdev",
        userProfilePicture: "/placeholder.svg?height=40&width=40",
        isVerified: false,
        TweetType: {
          TweetMessage: {
            content: "Hey @currentuser, check out this amazing tutorial on React hooks!",
            media: ["/placeholder.svg?height=200&width=300"],
          },
        },
        isAdvertisement: false,
        likeCount: 45,
        replyCount: 12,
        retweetCount: 8,
        createdAt: createTimestamp(6),
      },
      timestamp: "6h",
      read: true,
    },
    {
      notificationId: "notif-005",
      type: "like",
      user: mockUserProfiles[2],
      thread: mockTweets[4],
      timestamp: "12h",
      read: true,
    },
    {
      notificationId: "notif-006",
      type: "repost",
      user: mockUserProfiles[0],
      thread: mockTweets[2],
      timestamp: "1d",
      read: true,
    },
    {
      notificationId: "notif-007",
      type: "follow",
      user: {
        name: "Tech Enthusiast",
        username: "techenthusiast",
        profilePicture: "/placeholder.svg?height=40&width=40",
        banner: "/placeholder.svg?height=200&width=600",
        joinedWhen: createTimestamp(720),
        followersCount: 2500,
        followingCount: 180,
        bio: "Love all things tech! Always learning something new 🤓",
        isFollowing: false,
        isFollower: true,
        isVerified: false,
        isBlocked: false,
        isCurrentUser: false,
      },
      timestamp: "2d",
      read: true,
    },
    {
      notificationId: "notif-008",
      type: "mention",
      user: mockUserProfiles[2],
      thread: {
        tweetId: "tweet-mention-002",
        usernickname: "Emma Wilson",
        username: "emmawilson",
        userProfilePicture: "/placeholder.svg?height=40&width=40",
        isVerified: true,
        TweetType: {
          TweetMessage: {
            content: "Thanks @currentuser for the feedback on the new design! Really appreciate it 🙏",
          },
        },
        isAdvertisement: false,
        likeCount: 23,
        replyCount: 5,
        retweetCount: 2,
        createdAt: createTimestamp(18),
      },
      timestamp: "18h",
      read: true,
    },
  ];

  let activeTab = $state("all");
  let notifications = mockNotifications;

  const filteredNotifications = () => {
    if (activeTab === "mentions") {
      return notifications.filter(n => n.type === "mention");
    }
    return notifications;
  };

  function handleNotificationClick(notification: Notification) {
    notifications = notifications.map(n => n.notificationId === notification.notificationId ? { ...n, read: true } : n
    );

    if (notification.type === "mention") {
      window.location.href = `/profile/${notification.user.username}`;
    } else if (notification.thread) {
      window.location.href = `/tweet/${notification.thread.tweetId}`;
    } else if (notification.type === "follow") {
      window.location.href = `/profile/${notification.user.username}`;
    }
  }

  function getTweetContent(tweetType: TweetType): string {
    if (tweetType.TweetMessage) {
      return tweetType.TweetMessage.content;
    } else if (tweetType.TweetPoll) {
      return tweetType.TweetPoll.content;
    } else if (tweetType.Retweet) {
      return tweetType.Retweet.repostedTweetContent;
    }
    return "";
  }

  function getNotificationText(notification: Notification): string {
    switch (notification.type) {
      case "like":
        return "liked your thread";
      case "repost":
        return "reposted your thread";
      case "follow":
        return "started following you";
      case "mention":
        return "mentioned you in a thread";
      default:
        return "";
    }
  }
</script>

<div class="notifications-page">
  <div class="container">
    <header class="main-header">
      <div class="header-content">
          <button type="button" class="tweet-back" onclick={() => history.back()}>
              <ArrowLeft />
              <h1>Notification</h1>
          </button>
      </div>
    </header>
    <div class="header">

      <div class="tabs">
        <button
          type="button"
          class="tab-button"
          class:active={activeTab === "all"}
          onclick={() => activeTab = "all"}
        >
          All
        </button>
        <button
          type="button"
          class="tab-button"
          class:active={activeTab === "mentions"}
          onclick={() => activeTab = "mentions"}
        >
          Mentions
        </button>
      </div>
    </div>

    <div class="notifications-list">
      {#if filteredNotifications().length === 0}
        <div class="empty-state">
          <div class="empty-icon">🔔</div>
          <h3>No notifications yet</h3>
          <p>When someone interacts with your content, you'll see it here.</p>
        </div>
      {:else}
        {#each filteredNotifications() as notification (notification)}
          <div
            class="notification-item"
            class:unread={!notification.read}
            onclick={() => handleNotificationClick(notification)}
            role="button"
            tabindex="0"
            onkeydown={(e) => { if (e.key === "Enter") handleNotificationClick(notification); }}
          >

            <div class="notification-avatar">
              <img src="https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg" alt="" />
            </div>

            <div class="notification-content">
              <div class="notification-text">                <span class="user-name">
                  {notification.user.name}
                  {#if notification.user.isVerified}
                    <Verified fill="var(--blue)" />
                  {/if}
                </span>
                <span class="action-text">{getNotificationText(notification)}</span>
                <span class="timestamp">{notification.timestamp}</span>
              </div>

              {#if notification.thread}
                <div class="thread-preview">
                  {getTweetContent(notification.thread.TweetType)}
                </div>
              {/if}
            </div>

            {#if !notification.read}
              <div class="unread-indicator"></div>
            {/if}
          </div>
        {/each}
      {/if}
    </div>
  </div>
</div>

<style>
  .notifications-page {
    min-height: 100vh;
    background-color: var(--primary-color);
    color: var(--contrast-color);
    width: 100%;
  }
  .container {
    margin: 0 auto;
    border-left: 1px solid var(--secondary-color);
    border-right: 1px solid var(--secondary-color);
    height: 100vh;
    overflow-y: auto;
  }
  .header {
    position: sticky;
    top: 0;
    background-color: var(--primary-color);
    backdrop-filter: blur(12px);
    border-bottom: 1px solid var(--secondary-color);
    padding: 16px;
    z-index: 10;
  }

  .tabs {
    display: flex;
    border-bottom: 1px solid var(--secondary-color);
    margin: 0 -16px;
  }

  .tab-button {
    flex: 1;
    background: none;
    border: none;
    color: var(--tertiary-color);
    padding: 16px;
    font-size: 15px;
    font-weight: 600;
    cursor: pointer;
    position: relative;
    transition: color 0.2s;
  }

  .tab-button:hover {
    color: var(--contrast-color);
  }

  .tab-button.active {
    color: var(--contrast-color);
  }

  .tab-button.active::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    height: 2px;
    background-color: var(--blue);
  }

  .notifications-list {
    padding-bottom: 80px;
  }

  .empty-state {
    text-align: center;
    padding: 80px 32px;
  }

  .empty-icon {
    font-size: 48px;
    margin-bottom: 16px;
  }

  .empty-state h3 {
    font-size: 24px;
    font-weight: 700;
    margin: 0 0 8px 0;
  }
  .empty-state p {
    color: var(--tertiary-color);
    font-size: 16px;
    margin: 0;
  }

  .notification-item {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 16px;
    border-bottom: 1px solid var(--secondary-color);
    cursor: pointer;
    transition: background-color 0.2s;
    position: relative;
  }

  .notification-item:hover {
    background-color: var(--secondary-color);
  }

  .notification-item.unread {
    background-color: rgba(29, 155, 240, 0.05);
  }

  .notification-avatar {
    width: 40px;
    height: 40px;
    flex-shrink: 0;
  }

  .notification-avatar img {
    width: 100%;
    height: 100%;
    border-radius: 50%;
    object-fit: cover;
  }

  .notification-content {
    flex: 1;
    min-width: 0;
  }

  .notification-text {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-wrap: wrap;
    margin-bottom: 4px;
  }

  .user-name {
    display: flex;
    align-items: center;
    gap: 4px;
    font-weight: 600;
  }
  .action-text {
    color: var(--tertiary-color);
  }

  .timestamp {
    color: var(--tertiary-color);
    font-size: 14px;
    margin-left: auto;
  }

  .thread-preview {
    color: var(--tertiary-color);
    font-size: 14px;
    line-height: 1.4;
    margin-top: 4px;
    padding: 8px 12px;
    background-color: var(--secondary-color);
    border-radius: 8px;
    border-left: 3px solid var(--blue);
  }

  .unread-indicator {
    width: 8px;
    height: 8px;
    background-color: var(--blue);
    border-radius: 50%;
    position: absolute;
    right: 16px;
    top: 20px;
  }
</style>