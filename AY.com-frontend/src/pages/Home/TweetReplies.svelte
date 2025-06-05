<script lang="ts">
    import { ArrowLeft, Bookmark, Heart, MessageCircle, Recycle, Verified } from "@lucide/svelte";
    import type { Tweet } from "../../lib/interface";
    import { onMount } from "svelte";
    import TweetSkeleton from "./TweetSkeleton.svelte";
    import { getAccessToken } from "../../lib/Middleware";

    const {back, getReply} = $props();

    let tweet: Tweet | null = $state(null);
    let replies: Tweet[] = $state([]);
    let cursor: {
        seconds: number,
        nanos: number,
    } = $state({
        seconds: 0,
        nanos: 0,
    });
    let hasMoreTweets: boolean = $state(true);
    let isFetching: boolean = $state(false);

    const fetchReplies = async () => {
        const token = await getAccessToken();
        const response = await fetch("http://localhost:7900/api/tweet/get-tweets", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                filter_by_like: false,
                filter_by_bookmark: false,
                filter_by_user: false,
                category: [],
                community: "",
                replies_to: tweet?.tweetId,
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
            replies = [...replies, ...data.tweets];
            isFetching = false;
            cursor = data.next_cursor;
        }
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

    const getTweetById = async () => {
        const tweetId: string = window.location.pathname.split("/")[2];

        const response = await fetch("http://localhost:7900/api/tweet/view-tweet", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
            },
            body: JSON.stringify({
                "tweet_id": tweetId,
            }),
        });

        if(response.ok) {
            const data = await response.json();
            tweet = data.tweet;
        }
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

    const formatNumber = (num: number) => {
        if (num >= 1000000) {
            return (num / 1000000).toFixed(1) + "M";
        } else if (num >= 1000) {
            return (num / 1000).toFixed(1) + "K";
        }
        return num.toString();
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
            await response.json();
        }
    };

    const redirectToTweet = (tweetId: string) => {
        getReply(tweetId);
        return;
    };

    let mainContainer: HTMLElement;

    onMount(async() => {
        await getTweetById();
        await fetchReplies();

        if(mainContainer){
            mainContainer.addEventListener("scroll", async () => {
                if (mainContainer.scrollTop + mainContainer.clientHeight >= mainContainer.scrollHeight && hasMoreTweets && !isFetching) {
                    isFetching = true;
                    await fetchReplies();
                } else {
                    isFetching = false;
                }
            });
        }
    });

    const like = async (tweetId: string) => {
        if(!tweet) return;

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
            tweet.likeCount = count || 0;
        }
    };

    const likeReply = async (tweetId: string) => {
        if(!tweet) return;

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
            replies.map(tweet => {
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
            <button type="button" class="tweet-back" onclick={() => back()}>
                <ArrowLeft />
                <h1>Back</h1>
            </button>
        </div>
    </header>
    <div class="tweets-container">
        {#if tweet}
            <article class="tweet">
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
                        <div class="tweet-actions">
                            <button type="button" class="tweet-action reply">
                                <div class="action-icon">
                                    <MessageCircle />
                                </div>
                                <span>{formatNumber(tweet.replyCount || 0)}</span>
                            </button>
                            <button type="button" class="tweet-action repost" onclick={async() => await retweet(tweet?.tweetId as string)}>
                                <div class="action-icon">
                                    <Recycle />
                                </div>
                                <span>{formatNumber(tweet.retweetCount || 0)}</span>
                            </button>
                            <button type="button" class="tweet-action like" onclick={async() => await like(tweet?.tweetId as string)}>
                                <div class="action-icon">
                                    <Heart />
                                </div>
                                <span>{formatNumber(tweet.likeCount || 0)}</span>
                            </button>
                            <button type="button" class="tweet-action bookmark" onclick={async() => await bookmark(tweet?.tweetId as string)}>
                                <div class="action-icon">
                                    <Bookmark />
                                </div>
                            </button>
                        </div>
                    </div>
                </div>
            </article>
            {#each replies as reply (reply)}
                <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
                <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <article class="tweet" onclick={(e: MouseEvent) => {
                    e.preventDefault();
                    if(reply.TweetType.Retweet){
                        redirectToTweet(reply.TweetType.Retweet.repostedTweetId);
                    } else {
                        redirectToTweet(reply.tweetId);
                    }
                }} role="main" tabindex="0">
                    <div class="tweet-content">
                        <img src={reply.userProfilePicture} alt={reply.username} class="tweet-avatar" />
                        <div class="tweet-body">
                            <div class="tweet-header">
                                <span class="tweet-author">{reply.usernickname}</span>
                                    {#if reply.isVerified}
                                        <Verified fill="#1d9bf0" />
                                    {/if}
                                <span class="tweet-meta">@{reply.username} · {formatTime(reply.createdAt)}</span>
                            </div>
                            {#if reply.repliedTo}
                                <div class="tweet-reply"><pre>Replied to </pre> <pre class="tag">@{reply.repliedTo.username}</pre></div>
                            {/if}
                            <p class="tweet-text">{reply.TweetType.TweetMessage?.content}</p>
                            {#if reply.TweetType.TweetMessage && reply.TweetType.TweetMessage.media && reply.TweetType.TweetMessage.media.length > 0}
                                <div class="media-item-container" class:media-item-1={reply.TweetType.TweetMessage.media.length === 1} class:media-item-2={reply.TweetType.TweetMessage.media.length === 2} class:media-item-3={reply.TweetType.TweetMessage.media.length === 3} class:media-item-4={reply.TweetType.TweetMessage.media.length === 4}>
                                    {#each reply.TweetType.TweetMessage.media as media, index (index)}
                                        <div class="media-item"  class:media-item-just-one={reply.TweetType.TweetMessage.media.length === 1} class:media-item-3-first={reply.TweetType.TweetMessage.media.length === 3 && index === 0} class:media-number-2={reply.TweetType.TweetMessage.media.length === 2}>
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
                                    <span>{formatNumber(reply.replyCount || 0)}</span>
                                </button>
                                <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(reply.tweetId);}}>
                                    <div class="action-icon">
                                        <Recycle />
                                    </div>
                                    <span>{formatNumber(reply.retweetCount || 0)}</span>
                                </button>
                                <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await likeReply(reply.tweetId);}}>
                                    <div class="action-icon">
                                        <Heart />
                                    </div>
                                    <span>{formatNumber(reply.likeCount || 0)}</span>
                                </button>
                                <button type="button" class="tweet-action bookmark" onclick={async(e: MouseEvent) => {e.stopPropagation(); await bookmark(reply.tweetId);}}>
                                    <div class="action-icon">
                                        <Bookmark />
                                    </div>
                                </button>
                            </div>
                        </div>
                    </div>
                </article>
            {/each}
            {#if isFetching}
                <TweetSkeleton />
            {/if}
        {:else}
            <TweetSkeleton />
        {/if}
    </div>
</main>