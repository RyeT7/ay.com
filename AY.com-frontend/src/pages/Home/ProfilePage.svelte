<script lang="ts">
    import { ArrowLeft, Verified } from "lucide-svelte";
    import { onMount } from "svelte";
    import type { Tweet, UserProfile } from "../../lib/interface";
    import { getAccessToken } from "../../lib/Middleware";
    import { Bookmark, Calendar, Heart, MessageCircle, Recycle } from "@lucide/svelte";
    import TweetSkeleton from "./TweetSkeleton.svelte";
    import { bookmark, fetchTweetsWithConditions, formatTime, like, redirectToTweet, retweet } from "../../lib/action";

    const {back, username, getTweetById, profileUrl} = $props();

    let currUser: UserProfile | null = $state(null);
    let activeTab: string = $state("posts");

    let tweets: Tweet[] = $state([]);
    let cursor: {
        seconds: number,
        nanos: number,
    } = $state({
        seconds: 0,
        nanos: 0,
    });
    let hasMoreTweets: boolean = $state(true);
    let isFetching: boolean = $state(false);

    const setActiveTab = (tab: string) => {
        if(tab === activeTab) {
            return;
        }

        if(tab === "posts") {
            window.location.href = `/profile/${username}`;
        } else {
            window.location.href = `/profile/${username}/${tab}`;
        }
    };

    const fetchTweets = async () => {
        let filter_by_like: boolean = false;
        let filter_by_user: string = "";
        let replies_to: string = "";

        switch (activeTab) {
            case "posts":
                filter_by_user = username;
                break;
            case "replies":
                replies_to = "";
                break;
            case "media":
                break;
            case "likes":
                filter_by_like = true;
                break;
            default:
                break;
        }

        const data = await fetchTweetsWithConditions(
            false,
            filter_by_like,
            filter_by_user,
            [],
            "",
            replies_to,
            cursor,
        );
        if(!data.tweets || data.tweets.length <= 0) {
            hasMoreTweets = false;
            return;
        }
        tweets = [...tweets, ...data.tweets];
        isFetching = false;
        cursor = data.next_cursor;
    };

    const fetchUserProfile = async () => {
        const token = await getAccessToken();
        const res = await fetch(`http://localhost:7900/api/user/get-user-profile/${username}`, {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
        });

        const data = await res.json();
        currUser = data.data as UserProfile;
    };

    const typecastTimestampbbToDate = (timestamp: {
        seconds: number,
        nanos: number,
    }) => {
        if(!timestamp || (timestamp.seconds === 0 && timestamp.nanos === 0)) {
            return "";
        }

        const date = new Date(timestamp.seconds * 1000 + timestamp.nanos / 1000000);
        return date;
    };

    const formatNumber = (num: number) => {
        if (num >= 1000000) {
            return (num / 1000000).toFixed(1) + "M";
        } else if (num >= 1000) {
            return (num / 1000).toFixed(1) + "K";
        }
        return num.toString();
    };

    let mainContainer: HTMLElement;

    onMount(async () => {
        if (!username || username.trim() === "") {
            back();
            return;
        }

        if(profileUrl && profileUrl.trim() !== "") {
            const urlParts = profileUrl.split("/")[3];

            switch (urlParts) {
                case "posts":
                    activeTab = "posts";
                    break;
                case "replies":
                    activeTab = "replies";
                    break;
                case "media":
                    activeTab = "media";
                    break;
                case "likes":
                    activeTab = "likes";
                    break;
                default:
                    activeTab = "posts";
            }
        }

        await fetchUserProfile();

        await fetchTweets();

        if(mainContainer){
            mainContainer.addEventListener("scroll", async () => {
                if (mainContainer.scrollTop + mainContainer.clientHeight >= mainContainer.scrollHeight && hasMoreTweets && !isFetching) {
                    isFetching = true;
                    await fetchTweets();
                } else {
                    isFetching = false;
                }
            });
        }
    });
</script>

<main class="main-content" bind:this={mainContainer}>
  <header class="header">
    <div class="header-content">
      <header class="main-header">
        <div class="header-content">
            <button type="button" class="tweet-back" onclick={() => back()}>
                <ArrowLeft />
                <h1>{currUser?.username}</h1>
            </button>
        </div>
    </header>
  </header>

  <div class="profile-main-content">
    <div class="profile-section">
      <div class="cover-photo">
        <img src={currUser?.banner || "/placeholder.svg"} alt="Cover" />
      </div>
      <div class="profile-info">
        <div class="profile-header">
          <div class="profile-profile-picture">
            <img src={currUser?.profilePicture || "/placeholder.svg"} alt={currUser?.name} />
          </div>
          {#if !currUser?.isCurrentUser}
          <button
            type="button"
            class="follow-button"
            class:following={currUser?.isFollowing}
          >
            {currUser?.isFollowing ? "Following" : "Follow"}
          </button>
          {/if}
        </div>
        <div class="profile-details">
          <div class="profile-name-section">
            <h2 class="profile-user-name">{currUser?.name}</h2>
            {#if currUser?.isVerified}
                <Verified fill="#1d9bf0" />
            {/if}
          </div>
          <p class="profile-handle">@{currUser?.username}</p>
          <p class="bio">{currUser?.bio}</p>
          <div class="profile-meta">
            <div class="profile-meta-item">
              <Calendar />
              <span>Joined {typecastTimestampbbToDate(currUser?.joinedWhen as {seconds: number; nanos: number;}).toLocaleString()}</span>
            </div>
          </div>
          <div class="follow-stats">
            <div class="stat">
              <span class="stat-number">{formatNumber(currUser?.followingCount || 0)}</span>
              <span class="stat-label">Following</span>
            </div>
            <div class="stat">
              <span class="stat-number">{formatNumber(currUser?.followersCount || 0)}</span>
              <span class="stat-label">Followers</span>
            </div>
          </div>
        </div>
      </div>
      <nav class="profile-nav">
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === "posts"}
          onclick={() => setActiveTab("posts")}
        >
          Posts
        </button>
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === "replies"}
          onclick={() => setActiveTab("replies")}
        >
          Replies
        </button>
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === "media"}
          onclick={() => setActiveTab("media")}
        >
          Media
        </button>
        {#if (currUser?.isCurrentUser)}
          <button
            type="button"
            class="nav-tab"
            class:active={activeTab === "likes"}
            onclick={() => setActiveTab("likes")}
          >
            Likes
          </button>
        {/if}
      </nav>
    </div>

    <div class="content-area">
      <div class="feed">
        <div class="tweets-container">
          <!-- svelte-ignore a11y_click_events_have_key_events -->
          {#each tweets as tweet (tweet)}
              <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
              <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
              <article class="tweet" onclick={(e: MouseEvent) => {
                  e.preventDefault();
                  if(tweet.TweetType.Retweet){
                      redirectToTweet(getTweetById, tweet.TweetType.Retweet.repostedTweetId);
                  } else {
                      redirectToTweet(getTweetById, tweet.tweetId);
                  }
              }} role="main" tabindex="0">
                  {#if tweet.TweetType.Retweet}
                      <p class="retweet-label">
                          {#if tweet.TweetType.Retweet.userReposted}
                              <Recycle /> You reposted
                          {:else}
                              <Recycle /> {tweet.usernickname} reposted
                          {/if}
                      </p>
                      <div class="tweet-content">
                          <img src={tweet.TweetType.Retweet.repostedTweetProfilePicture} alt={tweet.TweetType.Retweet.repostedTweetUsername} class="tweet-avatar" />
                          <div class="tweet-body">
                              <div class="tweet-header">
                                  <span class="tweet-author">{tweet.TweetType.Retweet.repostedTweetUsernickname}</span>
                                      {#if tweet.isVerified}
                                          <Verified fill="#1d9bf0" />
                                      {/if}
                                  <span class="tweet-meta">@{tweet.TweetType.Retweet.repostedTweetUsername} · {formatTime(tweet.TweetType.Retweet.repostedTweetCreatedAt)}</span>
                              </div>
                              {#if tweet.repliedTo?.username}
                                  <div class="tweet-reply"><pre>Replied to </pre> <pre class="tag">@{tweet.repliedTo.username}</pre></div>
                              {/if}
                              <p class="tweet-text">{tweet.TweetType.Retweet.repostedTweetContent}</p>
                              {#if tweet.TweetType.Retweet.repostedTweetoption1}
                                  <div class="poll-container">
                                      <button type="button" class="poll-options">
                                          {tweet.TweetType.Retweet.repostedTweetoption1}
                                      </button>
                                      <button type="button" class="poll-options">
                                          {tweet.TweetType.Retweet.repostedTweetoption2}
                                      </button>
                                      {#if tweet.TweetType.Retweet.repostedTweetoption3}
                                          <button type="button" class="poll-options">
                                              {tweet.TweetType.Retweet.repostedTweetoption3}
                                          </button>
                                      {/if}
                                      {#if tweet.TweetType.Retweet.repostedTweetoption4}
                                          <button type="button" class="poll-options">
                                              {tweet.TweetType.Retweet.repostedTweetoption4}
                                          </button>
                                      {/if}
                                  </div>
                              {:else if tweet.TweetType.Retweet.repostedTweetMedia && tweet.TweetType.Retweet.repostedTweetMedia.length > 0}
                                  <div class="media-item-container" class:media-item-1={tweet.TweetType.Retweet.repostedTweetMedia.length === 1} class:media-item-2={tweet.TweetType.Retweet.repostedTweetMedia.length === 2} class:media-item-3={tweet.TweetType.Retweet.repostedTweetMedia.length === 3} class:media-item-4={tweet.TweetType.Retweet.repostedTweetMedia.length === 4}>
                                      {#each tweet.TweetType.Retweet.repostedTweetMedia as media, index (index)}
                                          <div class="media-item"  class:media-item-just-one={tweet.TweetType.Retweet.repostedTweetMedia.length === 1} class:media-item-3-first={tweet.TweetType.Retweet.repostedTweetMedia.length === 3 && index === 0} class:media-number-2={tweet.TweetType.Retweet.repostedTweetMedia.length === 2}>
                                              {#if media.endsWith(".mp4")}
                                                  <video src={media} controls><track kind="captions"></video>
                                              {:else}
                                                  <img src={media} alt="">
                                              {/if}
                                          </div>
                                      {/each}
                                  </div>
                              {/if}
                              <div class="tweet-actions">
                                  <button type="button" class="tweet-action reply">
                                      <div class="action-icon">
                                          <MessageCircle />
                                      </div>
                                      <span>{formatNumber(tweet.TweetType.Retweet.repostedTweetComments || 0)}</span>
                                  </button>
                                  <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(tweet.TweetType.Retweet?.repostedTweetId as string, tweets);}}>
                                      <div class="action-icon">
                                          <Recycle />
                                      </div>
                                      <span>{formatNumber(tweet.TweetType.Retweet.repostedTweetReposts || 0)}</span>
                                  </button>
                                  <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await like(tweet.TweetType.Retweet?.repostedTweetId as string, tweets);}}>
                                      <div class="action-icon">
                                          <Heart />
                                      </div>
                                      <span>{formatNumber(tweet.TweetType.Retweet.repostedTweetLikes || 0)}</span>
                                  </button>
                                  <button type="button" class="tweet-action bookmark" onclick={async(e: MouseEvent) => {e.stopPropagation(); await bookmark(tweet.tweetId);}}>
                                      <div class="action-icon">
                                          <Bookmark />
                                      </div>
                                  </button>
                              </div>
                          </div>
                      </div>
                  {:else}
                      <div class="tweet-content">
                          <img src={tweet.userProfilePicture} alt={tweet.username} class="tweet-avatar" />
                          <div class="tweet-body">
                              <div class="tweet-header">
                                  <span class="tweet-author">{tweet.usernickname}</span>
                                      {#if tweet.isVerified}
                                          <Verified fill="#1d9bf0" />
                                      {/if}
                                  <span class="tweet-meta">@{tweet.username} · {formatTime(tweet.createdAt)}</span>
                              </div>
                              {#if tweet.repliedTo?.username}
                                  <div class="tweet-reply"><pre>Replied to </pre> <pre class="tag">@{tweet.repliedTo.username}</pre></div>
                              {/if}
                              {#if tweet.TweetType.TweetMessage}
                                  <p class="tweet-text">{tweet.TweetType.TweetMessage?.content}</p>
                                  {#if tweet.TweetType.TweetMessage && tweet.TweetType.TweetMessage.media && tweet.TweetType.TweetMessage.media.length > 0}
                                      <div class="media-item-container" class:media-item-1={tweet.TweetType.TweetMessage.media.length === 1} class:media-item-2={tweet.TweetType.TweetMessage.media.length === 2} class:media-item-3={tweet.TweetType.TweetMessage.media.length === 3} class:media-item-4={tweet.TweetType.TweetMessage.media.length === 4}>
                                          {#each tweet.TweetType.TweetMessage.media as media, index (index)}
                                              <div class="media-item"  class:media-item-just-one={tweet.TweetType.TweetMessage.media.length === 1} class:media-item-3-first={tweet.TweetType.TweetMessage.media.length === 3 && index === 0} class:media-number-2={tweet.TweetType.TweetMessage.media.length === 2}>
                                                  {#if media.endsWith(".mp4")}
                                                      <video src={media} controls><track kind="captions"></video>
                                                  {:else}
                                                      <img src={media} alt="">
                                                  {/if}
                                              </div>
                                          {/each}
                                      </div>
                                  {/if}
                              {:else if tweet.TweetType.TweetPoll}
                                  <p class="tweet-text">{tweet.TweetType.TweetPoll.content}</p>
                                  <div class="poll-container">
                                      <button type="button" class="poll-options">
                                          {tweet.TweetType.TweetPoll.option1}
                                      </button>
                                      <button type="button" class="poll-options">
                                          {tweet.TweetType.TweetPoll.option2}
                                      </button>
                                      {#if tweet.TweetType.TweetPoll.option3}
                                          <button type="button" class="poll-options">
                                              {tweet.TweetType.TweetPoll.option3}
                                          </button>
                                      {/if}
                                      {#if tweet.TweetType.TweetPoll.option4}
                                          <button type="button" class="poll-options">
                                              {tweet.TweetType.TweetPoll.option4}
                                          </button>
                                      {/if}
                                  </div>
                              {/if}
                              <div class="tweet-actions">
                                  <button type="button" class="tweet-action reply">
                                      <div class="action-icon">
                                          <MessageCircle />
                                      </div>
                                      <span>{formatNumber(tweet.replyCount || 0)}</span>
                                  </button>
                                  <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(tweet.tweetId, tweets);}}>
                                      <div class="action-icon">
                                          <Recycle />
                                      </div>
                                      <span>{formatNumber(tweet.retweetCount || 0)}</span>
                                  </button>
                                  <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await like(tweet.tweetId, tweets);}}>
                                      <div class="action-icon">
                                          <Heart />
                                      </div>
                                      <span>{formatNumber(tweet.likeCount || 0)}</span>
                                  </button>
                                  <button type="button" class="tweet-action bookmark" onclick={async(e: MouseEvent) => {e.stopPropagation(); await bookmark(tweet.tweetId);}}>
                                      <div class="action-icon">
                                          <Bookmark />
                                      </div>
                                  </button>
                              </div>
                          </div>
                      </div>
                  {/if}
              </article>
          {/each}
          {#if isFetching}
              <TweetSkeleton />
          {/if}
      </div>
    </div>
  </div>
</main>