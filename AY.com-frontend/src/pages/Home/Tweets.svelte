<script lang="ts">
    import { onMount } from "svelte";
    import type { Tweet } from "../../lib/interface";
    import TweetSkeleton from "./TweetSkeleton.svelte";
    import { fetchTweetsWithConditions } from "../../lib/action";
    import TweetComponent from "./TweetComponent.svelte";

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
        const data = await fetchTweetsWithConditions(
            false,
            false,
            "",
            [],
            "",
            "",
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
        tweets = [...tweets, ...data.tweets];
        isFetching = false;
        cursor = data.next_cursor;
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
        {#each tweets as tweet (tweet)}
            <TweetComponent {redirectToTweet} {tweet} />
        {/each}
        {#if isFetching}
            <TweetSkeleton />
        {/if}
    </div>
</main>