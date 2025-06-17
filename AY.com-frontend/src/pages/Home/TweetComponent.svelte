<script lang="ts">
    import { Recycle, Verified, Trash2 } from "lucide-svelte";
    import { bookmark, formatNumber, formatTime, like, retweet, deleteTweet, fetchUser } from "../../lib/action";
    import { Bookmark, Heart, MessageCircle } from "@lucide/svelte";
  import type { Tweet, UserProfile } from "../../lib/interface";
    import { onMount } from "svelte";

    const {
        tweet,
        redirectToTweet,
    } : {
        tweet: Tweet,
        redirectToTweet: CallableFunction,
    } = $props();

    let userProfile: UserProfile | null = $state(null);

    onMount(async () => {
        userProfile = await fetchUser();
    });

    const redirectToProfile = (username: string) => {
        window.location.href = `/profile/${username}`;
    };

    const handleDeleteTweet = async (e: MouseEvent, tweetId: string) => {
        e.stopPropagation();
        await deleteTweet(tweetId);
    };

    const isCurrentUsersTweet = (username: string) => {
        return userProfile?.username === username;
    };
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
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
            <img src={tweet.TweetType.Retweet.repostedTweetProfilePicture} alt={tweet.TweetType.Retweet.repostedTweetUsername} class="tweet-avatar" onclick={(e: MouseEvent) => {e.stopPropagation(); redirectToProfile(tweet.TweetType.Retweet?.repostedTweetUsername as string);}} />
            <div class="tweet-body">
                <div class="tweet-header">
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <span class="tweet-author" onclick={(e: MouseEvent) => {e.stopPropagation(); redirectToProfile(tweet.TweetType.Retweet?.repostedTweetUsername as string);}}>{tweet.TweetType.Retweet.repostedTweetUsernickname}</span>
                        {#if tweet.TweetType.Retweet.repostedTweetIsVerified}
                            <Verified fill="#1d9bf0" />
                        {/if}
                    <span class="tweet-meta">@{tweet.TweetType.Retweet.repostedTweetUsername} · {formatTime(tweet.TweetType.Retweet.repostedTweetCreatedAt)}</span>
                </div>
                {#if tweet.repliedTo?.username}
                    <div class="tweet-reply"><pre>Replied to </pre> <pre class="tag">@{tweet.repliedTo.username}</pre></div>
                {/if}
                <p class="tweet-text">
                    {#each tweet.TweetType.Retweet.repostedTweetContent.split(/(\s+)/) as content, idx (idx)}
                        {#if content.startsWith("#")}
                            <b class="hashtag">{content}</b>
                        {:else}
                            {content}
                        {/if}
                    {/each}
                </p>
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
                    <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(tweet.TweetType.Retweet?.repostedTweetId as string, tweet);}}>
                        <div class="action-icon">
                            <Recycle />
                        </div>
                        <span>{formatNumber(tweet.TweetType.Retweet.repostedTweetReposts || 0)}</span>
                    </button>
                    <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await like(tweet.TweetType.Retweet?.repostedTweetId as string, tweet);}}>
                        <div class="action-icon">
                            <Heart />
                        </div>
                        <span>{formatNumber(tweet.TweetType.Retweet.repostedTweetLikes || 0)}</span>
                    </button>
                    <button type="button" class="tweet-action bookmark" onclick={async(e: MouseEvent) => {e.stopPropagation(); await bookmark(tweet.TweetType.Retweet?.repostedTweetId as string);}}>
                        <div class="action-icon">
                            <Bookmark />
                        </div>
                    </button>
                    {#if isCurrentUsersTweet(tweet.TweetType.Retweet?.repostedTweetUsername || "")}
                        <button type="button" class="tweet-action delete" onclick={(e: MouseEvent) => handleDeleteTweet(e, tweet.TweetType.Retweet?.repostedTweetId as string)}>
                            <div class="action-icon">
                                <Trash2 />
                            </div>
                        </button>
                    {/if}
                </div>
            </div>
        </div>
    {:else}
        <div class="tweet-content">
            <img src={tweet.userProfilePicture} alt={tweet.username} class="tweet-avatar" onclick={(e: MouseEvent) => {e.stopPropagation(); redirectToProfile(tweet.username as string);}} />
            <div class="tweet-body">
                <div class="tweet-header">
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <span class="tweet-author" onclick={(e: MouseEvent) => {e.stopPropagation(); redirectToProfile(tweet.username as string);}}>{tweet.usernickname}</span>
                        {#if tweet.isVerified}
                            <Verified fill="#1d9bf0" />
                        {/if}
                    <span class="tweet-meta">@{tweet.username} · {formatTime(tweet.createdAt)}</span>
                </div>
                {#if tweet.repliedTo?.username}
                    <div class="tweet-reply"><pre>Replied to </pre> <pre class="tag">@{tweet.repliedTo.username}</pre></div>
                {/if}
                {#if tweet.TweetType.TweetMessage}
                    <p class="tweet-text">
                        {#each tweet.TweetType.TweetMessage?.content.split(/(\s+)/) as content, idx (idx)}
                            {#if content.startsWith("#")}
                                <b class="hashtag">{content}</b>
                            {:else}
                                {content}
                            {/if}
                        {/each}
                    </p>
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
                    <button type="button" class="tweet-action repost" onclick={async(e: MouseEvent) => {e.stopPropagation(); await retweet(tweet.tweetId, tweet);}}>
                        <div class="action-icon">
                            <Recycle />
                        </div>
                        <span>{formatNumber(tweet.retweetCount || 0)}</span>
                    </button>
                    <button type="button" class="tweet-action like" onclick={async(e: MouseEvent) => {e.stopPropagation(); await like(tweet.tweetId, tweet);}}>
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
                    {#if isCurrentUsersTweet(tweet.username || "")}
                        <button type="button" class="tweet-action delete" onclick={(e: MouseEvent) => handleDeleteTweet(e, tweet.tweetId)}>
                            <div class="action-icon">
                                <Trash2 />
                            </div>
                        </button>
                    {/if}
                </div>
            </div>
        </div>
    {/if}
</article>