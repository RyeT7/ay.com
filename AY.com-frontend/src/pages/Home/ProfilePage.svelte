<script lang="ts">
    import { ArrowLeft, Verified } from "lucide-svelte";
    import { onMount } from "svelte";
    import type { Tweet, UserProfile } from "../../lib/interface";
    import { getAccessToken } from "../../lib/Middleware";
    import { Calendar } from "@lucide/svelte";
    import TweetSkeleton from "./TweetSkeleton.svelte";
    import { fetchTweetsWithConditions, formatNumber, typecastTimestampbbToDate } from "../../lib/action";
    import TweetComponent from "./TweetComponent.svelte";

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
        let media_only: boolean = false;
        let replies_to: string = "";

        switch (activeTab) {
            case "posts":
                filter_by_user = username;
                break;
            case "replies":
                filter_by_user = username;
                replies_to = "any";
                break;
            case "media":
                filter_by_user = username;
                media_only = true;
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
            media_only,
            "",
            "",
            false,
        );
        if(!data.tweets || data.tweets.length <= 0) {
            hasMoreTweets = false;
            return;
        }
        tweets = [...tweets, ...data.tweets];
        isFetching = false;
        cursor = data.next_cursor;
    };

    const redirectToTweet = (tweetId: string) => {
        getTweetById(tweetId);
        return;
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

    const followUser = async () => {
        if (currUser?.isCurrentUser){
          return;
        }

        const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/user/follow-user", {
            method: "POST",
            headers: {
              "Content-type": "application/json",
              "Authorization": `Bearer ${token}`,
            },
            body: JSON.stringify({
              followingUsername: username,
            }),
        });

        if(res.ok && currUser){
            const data = await res.json();
            currUser.followersCount = data.data.followingFollowerCount || 0;
        }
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
            onclick={(e: MouseEvent) => {
              e.stopPropagation();
              followUser();
            }}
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
        {#if activeTab === "posts" || activeTab === "replies" || activeTab === "likes"}
          <div class="tweets-container">
            {#each tweets as tweet (tweet)}
              <TweetComponent {redirectToTweet} {tweet} />
            {/each}
            {#if isFetching}
                <TweetSkeleton />
            {/if}
          </div>
        {:else if activeTab === "media"}
          <div class="media-container">
            {#each tweets as tweet (tweet)}
              {#if tweet.TweetType.TweetMessage && tweet.TweetType.TweetMessage.media}
                {#each tweet.TweetType.TweetMessage.media as media, idx (idx)}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                <img src={media} alt="" class="media-grid-item" onclick={(e: MouseEvent) => {
                  e.stopPropagation();
                  redirectToTweet(tweet.tweetId);
                }}>
                {/each}
              {/if}
            {/each}
          </div>
        {/if}
      </div>
    </div>
</main>