<script lang="ts">
	import { ArrowLeft, Verified } from "lucide-svelte";
	import TweetComponent from "./TweetComponent.svelte";
	import { onMount } from "svelte";
	import { debounce, fetchCommunities, fetchTweetsWithConditions, formatNumber, getHashtag, requestJoin } from "../../lib/action";
	import type { Community, Hashtag, Tweet, UserProfile } from "../../lib/interface";
  	import TweetSkeleton from "./TweetSkeleton.svelte";
	import { AudioLines, Search } from "@lucide/svelte";
	import { getAccessToken } from "../../lib/Middleware";
  	import { startStreaming, stopStreaming } from "../../lib/audio";
  	import { navigate } from "svelte-routing";

  	const {back, getTweetById} = $props();

	let searchQuery: string = $state("");
	let recentSearches: string[] = $state([]);
	let isSearch: boolean = $state(false);
	let showRecentSearch: boolean = $state(false);
	let showRecommendedUser: boolean = $state(false);
	let userSearch: UserProfile[] = $state([]);

	let isSearching: boolean = $state(false);

	let hashtags: Hashtag[] = $state([]);

	let topUser: UserProfile[] = $state([]);
	let users: UserProfile[] = $state([]);

	let commPage: number = $state(1);
	let commLimit: number = $state(25);

	let userPage: number = $state(1);
 	let userLimit: number = $state(25);

	let communities: Community[] = $state([]);

    let activeTab: string = $state("");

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

	const onSearchFocus = () => {
		if(searchQuery.trim() !== "") {
			showRecentSearch = false;
			return;
		}

		showRecentSearch = true;
	};

	const onSearchInput =  () => {
		if(searchQuery.trim() === ""){
			showRecommendedUser = false;
			showRecentSearch = true;
			return;
		} else {
			showRecentSearch = false;
			showRecommendedUser = true;
		}

		debounceSearch();
	};

	const getTopUser = async () => {
		const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/user/get-user-profiles", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
            body: JSON.stringify({
                bySearch: true,
                query: searchQuery,
                byProvidedIds: false,
                hasLimit: true,
                limit: 3,
                orderDescBy: "followers_count",
                orderAscBy: "",
                byPage: false,
                page: 0,
                includeUser: false,
                includeNotAllowedUserIds: true,
            }),
        });

        if(res.ok) {
            const data = await res.json();
            topUser = data.data.userProfiles || [];
        } else {
			topUser = [];
		}
	};

	const getUsers = async () => {
		const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/user/get-user-profiles", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
            body: JSON.stringify({
                bySearch: true,
                query: searchQuery,
                byProvidedIds: false,
                hasLimit: true,
                limit: userLimit,
                orderDescBy: "",
                orderAscBy: "",
                byPage: true,
                page: userPage,
                includeUser: false,
                includeNotAllowedUserIds: true,
            }),
        });

        if(res.ok) {
            const data = await res.json();
            users = data.data.userProfiles || [];
        } else {
			users = [];
		}
	};

	const debounceSearch = debounce(async() => {
		const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/user/get-user-profiles", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
            body: JSON.stringify({
                bySearch: true,
                query: searchQuery,
                byProvidedIds: false,
                hasLimit: false,
                limit: 0,
                orderDescBy: "",
                orderAscBy: "",
                byPage: false,
                page: 0,
                includeUser: false,
                includeNotAllowedUserIds: true,
            }),
        });

        if(res.ok) {
            const data = await res.json();
            userSearch = data.data.userProfiles || [];
        } else {
			userSearch = [];
		}
	}, 500);

	const resetSearch = () => {
		tweets = [];
		topUser = [];
		users = [];
		communities = [];

		cursor = {
			seconds: 0,
			nanos: 0,
		};
		hasMoreTweets = false;
		isFetching = false;

		commPage = 1;
		commLimit = 25;
	};

	const search = async () => {
		if(!searchQuery.trim()) {
			return;
		}

		await setActiveTab("top");

		isSearch = true;
		showRecentSearch = false;
		showRecommendedUser = false;
		const newRecentSearches = [searchQuery, ...recentSearches.filter((s) => s !== searchQuery)].slice(0, 3);
		recentSearches = newRecentSearches;
		localStorage.setItem("recentSearches", JSON.stringify(newRecentSearches));
	};

	const getCommunities = async () => {
        let byTitle: boolean = false;
        let title: string = "";
        if(searchQuery.trim()) {
            byTitle = true;
            title = searchQuery;
        }

        const data = await fetchCommunities(
            false,
            false,
            [],
            byTitle,
            title,
            "",
            commPage,
            commLimit,
            true,
        );

        communities = data;
    };

	const redirectToCommunity = (community: Community) => {
        navigate(`/community/${community.communityId}`);
    };

    const setActiveTab = async (tab: string) => {
        if(tab === activeTab) {
            return;
        }
		isSearching = true;
		resetSearch();
		activeTab = tab;
		if(activeTab === "top" || activeTab === "latest" || activeTab === "media") {
			await fetchTweets();
		}
		if(activeTab === "top") {
			await getTopUser();
		}
		if(activeTab === "communities") {
			await getCommunities();
		}
		if(activeTab === "people") {
			await getUsers();
		}

		isSearching = false;
    };

    const fetchTweets = async () => {
        let media_only: boolean = false;
		let orderDescBy: string = "";

        switch (activeTab) {
            case "top":
				orderDescBy = "likes_count";
                break;
            case "latest":
                break;
            case "media":
                media_only = true;
                break;
            default:
                break;
        }

        const data = await fetchTweetsWithConditions(
            false,
            false,
            "",
            [],
            "",
            "",
            cursor,
            media_only,
            orderDescBy,
            "",
            false,
			true,
			searchQuery,
        );
        if(!data.tweets || data.tweets.length <= 0) {
            hasMoreTweets = false;
            return;
        }
        tweets = [...tweets, ...data.tweets.filter((n: Tweet) => !tweets.some((o) => o.tweetId === n.tweetId))];
        isFetching = false;
        cursor = data.next_cursor;
    };

    const redirectToTweet = (tweetId: string) => {
        getTweetById(tweetId);
        return;
    };

	const retrieveRecentSearches = () => {
		const saved = localStorage.getItem("recentSearches");
		if (saved) {
			recentSearches = JSON.parse(saved);
		}
	};

	const clearRecentSearches = () => {
		recentSearches = [];
    	localStorage.removeItem("recentSearches");
	};

	let mainContainer: HTMLElement;

	const redirectToProfile = (username: string) => {
        window.location.href = `/profile/${username}`;
    };

    onMount(async () => {
        // if(url && url.trim() !== "") {
        //     const urlParts = url.split("/")[3];

        //     switch (urlParts) {
        //         case "top":
        //             activeTab = "top";
        //             break;
        //         case "latest":
        //             activeTab = "latest";
        //             break;
        //         case "people":
        //             activeTab = "people";
        //             break;
        //         case "media":
        //             activeTab = "media";
        //             break;
		// 		case "communities":
        //             activeTab = "communities";
        //             break;
        //         default:
        //             activeTab = "top";
        //     }
        // }

		retrieveRecentSearches();
		hashtags = await getHashtag(10, "tweet_count");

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

	let isRecording: boolean = $state(false);

	const toggleRecording = () => {
		if (isRecording) {
			stopStreaming();
		} else {
			startStreaming((text: string) => {
				searchQuery = text;
			});
		}
		isRecording = !isRecording;
	};
</script>

<main class="main-content" bind:this={mainContainer}>
  <header class="header">
    <div class="header-content">
      <header class="main-header">
        <div class="header-content">
            <button type="button" class="tweet-back" onclick={() => back()}>
                <ArrowLeft />
                <h1>Explore</h1>
            </button>
        </div>
    </header>
  </header>

  <div class="search-container">
  	<div class="explore-search">
		<Search />
		<input
			type="text"
			placeholder="Search for Direct Messages"
			class="chatroom-search-bar"
			bind:value={searchQuery}
			onfocus={() => {
				onSearchFocus();
			}}
			oninput={() => {
				onSearchInput();
			}}
		/>
		<button type="button" class="dropdown-btn" onclick={() => {
			toggleRecording();
		}}>
			<AudioLines />
		</button>
		<button type="button" class="dropdown-btn" onclick={async () => {
			await search();
		}}>
			<Search />
		</button>
	</div>

	{#if showRecentSearch && recentSearches.length > 0}
		<div class="search-dropdown">
			<div class="search-dropdown-header">
				<span>Recent searches</span>
				<button type="button" class="dropdown-btn" onclick={() => {
					clearRecentSearches();
				}}>Clear all</button>
			</div>
			{#each recentSearches as search, idx (idx)}
				<div class="search-dropdown-item">{search}</div>
			{/each}
		</div>
	{:else if showRecommendedUser && userSearch.length > 0}
		<div class="search-dropdown">
			<div class="search-dropdown-header">
				<span>Related Users</span>
			</div>
			<!-- svelte-ignore a11y_no_static_element_interactions -->			{#each userSearch as user (user)}
				<!-- svelte-ignore a11y_click_events_have_key_events -->
				<div
					class="chatroom-modal-user-item"
					onclick={() => {
						redirectToProfile(user.username);
					}}
				>
					<div class="chatroom-modal-user-picture-container">
						<img src={user.profilePicture} alt="" class="chatroom-modal-user-picture" />
					</div>
					<div class="chatroom-modal-user-info">
						<div class="chatroom-modal-user-name">
							{user.name}
							{#if user.isVerified}
								<Verified fill="#1d9bf0" />
							{/if}
						</div>
						<div class="chatroom-modal-user-username">@{user.username}</div>
					</div>
				</div>
			{/each}
		</div>
	{/if}
  </div>

  {#if isSearch && searchQuery.trim() !== ""}
	<nav class="profile-nav">
		<button
		type="button"
		class="nav-tab"
		class:active={activeTab === "top"}
		onclick={async () => await setActiveTab("top")}
		>
			Top
		</button>
		<button
		type="button"
		class="nav-tab"
		class:active={activeTab === "latest"}
		onclick={async () => await setActiveTab("latest")}
		>
			Latest
		</button>
		<button
		type="button"
		class="nav-tab"
		class:active={activeTab === "people"}
		onclick={async () => await setActiveTab("people")}
		>
			People
		</button>
		<button
		type="button"
		class="nav-tab"
		class:active={activeTab === "media"}
		onclick={async () => await setActiveTab("media")}
		>
			Media
		</button>
		<button
		type="button"
		class="nav-tab"
		class:active={activeTab === "communities"}
		onclick={async () => await setActiveTab("communities")}
		>
			Communities
		</button>
	</nav>

	<div class="content-area">
		<div class="feed">
			{#if isSearching}
				<TweetSkeleton />
			{:else}
				{#if activeTab === "latest"}
				<div class="tweets-container">
					{#each tweets as tweet (tweet)}
					<TweetComponent {redirectToTweet} {tweet} />
					{/each}
					{#if isFetching}
						<TweetSkeleton />
					{/if}
				</div>
				{:else if activeTab === "top"}
				{#if topUser.length > 0}
					<div class="hashtag-header">
						<h3>Top Users</h3>
					</div>
					{#each topUser as user (user)}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							class="chatroom-modal-user-item"
							onclick={() => {
								redirectToProfile(user.username);
							}}
						>
							<div class="chatroom-modal-user-picture-container">
								<img src={user.profilePicture} alt="" class="chatroom-modal-user-picture" />
							</div>
							<div class="chatroom-modal-user-info">
								<div class="chatroom-modal-user-name">
									{user.name}
									{#if user.isVerified}
										<Verified fill="#1d9bf0" />
									{/if}
								</div>
								<div class="chatroom-modal-user-username">@{user.username}</div>
							</div>
						</div>
					{/each}
				{/if}
				{#if tweets.length > 0}
					<div class="hashtag-header">
						<h3>Top Tweets</h3>
					</div>
					<div class="tweets-container">
						{#each tweets as tweet (tweet)}
						<TweetComponent {redirectToTweet} {tweet} />
						{/each}
						{#if isFetching}
							<TweetSkeleton />
						{/if}
					</div>
				{/if}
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
				{:else if activeTab === "communities"}
				<div class="community-select">
					<select class="limit-select" bind:value={commLimit} onchange={async () => {
						await getCommunities();
					}}>
						<option value={25}>25</option>
						<option value={30}>30</option>
						<option value={35}>35</option>
					</select>
				</div>
				<div class="communities">
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					{#each communities as community (community)}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<div class="community-card" onclick={(e: MouseEvent) => {
							e.stopPropagation();
							redirectToCommunity(community);
						}}>
							<div class="community-card-content">
								<img
									src={community.icon}
									class="community-card-icon"
									alt=""
								/>
								<div class="community-card-body">
									<div class="community-card-header">
										<h3 class="community-card-name">{community.communityName}</h3>
										<div class="community-join-container">
											{#if community.joined}
												<span class="community-joined">
													Joined
												</span>
											{:else if community.pending}
												<span class="community-joined">
													Pending
												</span>
											{:else}
												<button type="button" class="community-join-btn" onclick={(e: MouseEvent) => {
													e.stopPropagation();
													requestJoin(community.communityId);
												}}>
													Request to Join
												</button>
											{/if}
										</div>
									</div>
									<p class="community-description">{community.description}</p>
									<div class="community-card-footer">
										<div class="community-category-container">
											{#each community.category as category (category)}
											<span class="community-category-item">{category}</span>
											{/each}
										</div>
									</div>
								</div>
							</div>
						</div>
					{/each}
				</div>
				<div class="page-btn-container">
					<button type="button" class="page-btn" disabled={commPage === 1} onclick={async (e: MouseEvent) => {
						e.stopPropagation();
						commPage--;
						await getCommunities();
					}}>Previous</button>
					<button type="button" class="page-btn" onclick={async (e: MouseEvent) => {
						e.stopPropagation();
						commPage++;
						await getCommunities();
					}}>Next</button>
				</div>
				{:else if activeTab === "people"}
				<div class="community-select">
					<select class="limit-select" bind:value={userLimit} onchange={async () => {
						await getUsers();
					}}>
						<option value={25}>25</option>
						<option value={30}>30</option>
						<option value={35}>35</option>
					</select>
				</div>
				<div class="communities">
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<!-- svelte-ignore a11y_click_events_have_key_events -->					{#each users as user (user)}
						<!-- svelte-ignore a11y_click_events_have_key_events -->
						<!-- svelte-ignore a11y_no_static_element_interactions -->
						<div
							class="chatroom-modal-user-item"
							onclick={() => {
								redirectToProfile(user.username);
							}}
						>
							<div class="chatroom-modal-user-picture-container">
								<img src={user.profilePicture} alt="" class="chatroom-modal-user-picture" />
							</div>
							<div class="chatroom-modal-user-info">
								<div class="chatroom-modal-user-name">
									{user.name}
									{#if user.isVerified}
										<Verified fill="#1d9bf0" />
									{/if}
								</div>
								<div 	class="chatroom-modal-user-username">@{user.username}</div>
							</div>
						</div>
					{/each}
				</div>
				<div class="page-btn-container">
					<button type="button" class="page-btn" disabled={userPage === 1} onclick={async (e: MouseEvent) => {
						e.stopPropagation();
						userPage--;
						await getUsers();
					}}>Previous</button>
					<button type="button" class="page-btn" onclick={async (e: MouseEvent) => {
						e.stopPropagation();
						userPage++;
						await getUsers();
					}}>Next</button>
				</div>
				{/if}
			{/if}
		</div>
	</div>
  {:else}
	<div class="explore-trending-section">
		<h2>Trending</h2>
		<div class="explore-hashtags">
			{#each hashtags as tag (tag)}
				<div class="hashtag-item">
					<div class="hashtag-header">
						<span class="hashtag">{tag.hashtag}</span>
					</div>
					<span class="hashtag-tweet-count">{formatNumber(tag.tweetCount)}</span>
				</div>
			{/each}
		</div>
	</div>
  {/if}
</main>