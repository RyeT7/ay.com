<script lang="ts">
    import { Bookmark, Heart, MessageCircle, Recycle, Verified } from "@lucide/svelte";
    import { onMount } from "svelte";
    import type { Tweet } from "../../lib/interface";
    import TweetSkeleton from "./TweetSkeleton.svelte";
    import { getAccessToken } from "../../lib/Middleware";

    let {showModal, user, getTweetById} = $props();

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

    const fetchTweets = async () => {
        const token = await getAccessToken();
        const response = await fetch("http://localhost:7900/api/tweet/get-tweets", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                filter_by_bookmark: false,
                filter_by_like: false,
                filter_by_user: false,
                category: [],
                community: "",
                replies_to: "",
                cursor: typecastTimestampbbToDate(cursor),
                limit: 10,
            }),
        });

        if(response.ok) {
            const data = await response.json();
            if(!data.tweets || data.tweets.length <= 0) {
                hasMoreTweets = false;
                return;
            }
            tweets = [...tweets, ...data.tweets];
            isFetching = false;
            cursor = data.next_cursor;
        }
    };

    const retweet = async (tweetId: string) => {
        const token = await getAccessToken();

        const response = await fetch("http://localhost:7900/api/tweet/retweet", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                "tweet_id": tweetId,
            }),
        });

        if(response.ok) {
            const data = await response.json();
            const repostedTweet = data.data.ogtweet;
            tweets.map(tweet => {
                if(tweet.tweetId === repostedTweet.tweetId) {
                    tweet.retweetCount = repostedTweet.retweetCount || 0;
                }
            });
        }
    };

    const formatNumber = (num: number) => {
        if (num >= 1000000) {
            return (num / 1000000).toFixed(1) + "M";
        } else if (num >= 1000) {
            return (num / 1000).toFixed(1) + "K";
        }
        return num.toString();
    };

    const typecastTimestampbbToDate = (timestamp: {
        seconds: number,
        nanos: number,
    }) => {
        if(timestamp.seconds === 0 && timestamp.nanos === 0) {
            return "";
        }

        const date = new Date(timestamp.seconds * 1000 + timestamp.nanos / 1000000);
        return date;
    };

    const formatTime = (timestamp : {
        seconds: number,
        nanos: number,
    }) => {
        const date = new Date(timestamp.seconds * 1000 + timestamp.nanos / 1000000);
        const now = new Date();
        const seconds = Math.floor((now.getTime() - date.getTime()) / 1000);

        const intervals = {
            "year": 31536000,
            "month": 2592000,
            "week": 604800,
            "day": 86400,
            "hour": 3600,
            "minute": 60
        };

        if(seconds < 60) {
            return `${seconds}s ago`;
        } else if(seconds < intervals.hour) {
            const minutes = Math.floor(seconds / intervals.minute);
            return `${minutes}m ago`;
        } else if(seconds < intervals.day) {
            const hours = Math.floor(seconds / intervals.hour);
            return `${hours}h ago`;
        } else if(seconds < intervals.week) {
            const days = Math.floor(seconds / intervals.day);
            return `${days}d ago`;
        } else if(seconds < intervals.month) {
            const weeks = Math.floor(seconds / intervals.week);
            return `${weeks}w ago`;
        } else if(seconds < intervals.year) {
            const months = Math.floor(seconds / intervals.month);
            return `${months}mo ago`;
        } else {
            const years = Math.floor(seconds / intervals.year);
            return `${years}y ago`;
        }
    };

    const redirectToTweet = (tweetId: string) => {
        getTweetById(tweetId);
        return;
    };

    let mainContainer: HTMLElement;

    onMount(async () => {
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

    const like = async (tweetId: string) => {
        const token = await getAccessToken();

        const response = await fetch("http://localhost:7900/api/tweet/like-tweet", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                "tweet_id": tweetId,
            }),
        });

        if(response.ok) {
            const data = await response.json();
            const count = data.data.likeCount;
            tweets.map(tweet => {
                if(tweet.tweetId === tweetId) {
                    tweet.likeCount = count || 0;
                }
            });
        }
    };

    const bookmark = async (tweetId: string) => {
        const token = await getAccessToken();

        await fetch("http://localhost:7900/api/tweet/bookmark-tweet", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                "tweet_id": tweetId,
            }),
        });
    };
</script>

<main class="main-content" bind:this={mainContainer}>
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
        <img src={user.profilePicture} alt="" />
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div class="compose-input-area">
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="tweet-textarea" onclick={() => showModal()}>What's Happening?</div>
            <div class="compose-actions">
                <button type="button" class="post-tweet-button" disabled onclick={() => showModal()}>Post</button>
            </div>
        </div>
    </div>

    <div class="tweets-container">
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        {#each tweets as tweet (tweet)}
            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
            <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
            <article class="tweet" onclick={(e: MouseEvent) => {
                e.preventDefault();
                if(tweet.TweetType.Retweet){
                    redirectToTweet(tweet.TweetType.Retweet.repostedTweetId);
                } else {
                    redirectToTweet(tweet.tweetId);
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
                                <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(tweet.TweetType.Retweet?.repostedTweetId as string);}}>
                                    <div class="action-icon">
                                        <Recycle />
                                    </div>
                                    <span>{formatNumber(tweet.TweetType.Retweet.repostedTweetReposts || 0)}</span>
                                </button>
                                <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await like(tweet.TweetType.Retweet?.repostedTweetId as string);}}>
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
                                <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(tweet.tweetId);}}>
                                    <div class="action-icon">
                                        <Recycle />
                                    </div>
                                    <span>{formatNumber(tweet.retweetCount || 0)}</span>
                                </button>
                                <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await like(tweet.tweetId);}}>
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
</main>