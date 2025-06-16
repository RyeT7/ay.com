<script lang="ts">
    import { ArrowLeft } from "@lucide/svelte";
    import type { Tweet } from "../../lib/interface";
    import { onMount } from "svelte";
    import TweetSkeleton from "./TweetSkeleton.svelte";
  import { fetchTweetsWithConditions } from "../../lib/action";
  import TweetComponent from "./TweetComponent.svelte";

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
        const data = await fetchTweetsWithConditions(
            false,
            false,
            "",
            [],
            "",
            tweet?.tweetId || "",
            cursor,
            false,
            "",
            "",
            false,
        );
        if(!data.tweets || data.tweets.length <= 0) {
            hasMoreTweets = false;
            return;
        }
        replies = [...replies, ...data.tweets];
        isFetching = false;
        cursor = data.next_cursor;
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
            <TweetComponent redirectToTweet={() => {}} {tweet} />
            {#each replies as reply (reply)}
                <TweetComponent {redirectToTweet} tweet={reply} />
            {/each}
            {#if isFetching}
                <TweetSkeleton />
            {/if}
        {:else}
            <TweetSkeleton />
        {/if}
    </div>
</main>