<script lang="ts">
    import { ArrowLeft } from "@lucide/svelte";
    import type { Tweet } from "../../lib/interface";
    import { onMount } from "svelte";
    import TweetSkeleton from "./TweetSkeleton.svelte";
    import { fetchTweetsWithConditions } from "../../lib/action";
    import TweetComponent from "./TweetComponent.svelte";
  import { Search } from "lucide-svelte";

    const {back, getTweetById} = $props();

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

    let searchQuery: string = $state("");

    const fetchTweets = async () => {
        const data = await fetchTweetsWithConditions(
            true,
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
            searchQuery.trim() !== "",
            searchQuery,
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

    onMount(async() => {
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
            <button type="button" class="tweet-back" onclick={() => back()}>
                <ArrowLeft />
                <h1>Bookmarks</h1>
            </button>
        </div>
    </header>
    <div class="explore-search">
        <Search />
        <input type="text" placeholder="Search Tweet" class="chatroom-search-bar" bind:value={searchQuery} />
        <button type="button" class="dropdown-btn" onclick={async () => {
			tweets = [];
            isFetching = false;
            hasMoreTweets = true;
            cursor = {seconds: 0, nanos: 0};
            await fetchTweets();
		}}>
			<Search />
		</button>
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