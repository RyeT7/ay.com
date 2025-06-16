<script lang="ts">
    import { ArrowLeft, Verified } from "lucide-svelte";
    import type { Community, Member, Tweet } from "../../../lib/interface";
    import TweetComponent from "../TweetComponent.svelte";
    import TweetSkeleton from "../TweetSkeleton.svelte";
    import { getAccessToken } from "../../../lib/Middleware";
    import { debounce, fetchTweetsWithConditions, formatNumber, requestJoin, typecastTimestampbbToDate } from "../../../lib/action";
    import { onMount } from "svelte";
  	import { Search } from "@lucide/svelte";

    const {back, communityId, getTweetById, communityUrl} = $props();

    let modalOpen: boolean = $state(false);
	let modalPage: number = $state(1);
	let modalLimit: number = $state(25);
	let modalSearchQuery: string = $state("");
	let modalMember: string = $state("members");
	let members: Member[] = $state([]);

	let moderators: Member[] = $state([]);
	let owner: Member | null = $state(null);

	let pending: Member[] = $state([]);

	let page: number = $state(1);
	let limit: number = $state(25);

	const closeModal = () => {
		modalOpen = false;
		modalPage = 1;
		modalLimit = 25;
		modalSearchQuery = "";
		modalMember = "members";
		members = [];
	};

	const fetchMembers = async () => {
		const token = await getAccessToken();

		if(modalMember === "members"){
			const resp = await fetch("http://localhost:7900/api/community/get-community-members", {
				method: "POST",
				headers: {
					"Content-type": "application/json",
					"Authorization": `Bearer ${token}`
				},
				credentials: "include",
				body: JSON.stringify({
					communityId: communityId,
					bySearch: !!modalSearchQuery.trim(),
					query: modalSearchQuery,
					limit: modalLimit,
					page: modalPage,
				}),
			});

			if(resp.ok) {
				const data = await resp.json();
				members = data.data;
			}
		} else if(modalMember === "moderators") {
			const resp = await fetch("http://localhost:7900/api/community/get-community-moderator", {
				method: "POST",
				headers: {
					"Content-type": "application/json",
					"Authorization": `Bearer ${token}`
				},
				credentials: "include",
				body: JSON.stringify({
					communityId: communityId,
					bySearch: !!modalSearchQuery.trim(),
					query: modalSearchQuery,
					limit: modalLimit,
					page: modalPage,
				}),
			});

			if(resp.ok) {
				const data = await resp.json();
				members = data.data;
			}
		}
	};

	const fetchModerators = async () => {
		const token = await getAccessToken();
		const resp = await fetch("http://localhost:7900/api/community/get-community-moderator", {
			method: "POST",
			headers: {
				"Content-type": "application/json",
				"Authorization": `Bearer ${token}`
			},
			credentials: "include",
			body: JSON.stringify({
				communityId: communityId,
				bySearch: false,
				query: "",
				limit: limit,
				page: page,
			}),
		});

		if(resp.ok) {
			const data = await resp.json();
			moderators = data.data.filter((m: Member) => m.role === "moderator");
			owner = data.data.find((m: Member) => m.role === "owner");
		}
	};

	const fetchPending = async () => {
		const token = await getAccessToken();
		const resp = await fetch("http://localhost:7900/api/community/get-community-pending", {
			method: "POST",
			headers: {
				"Content-type": "application/json",
				"Authorization": `Bearer ${token}`
			},
			credentials: "include",
			body: JSON.stringify({
				communityId: communityId,
				bySearch: false,
				query: "",
				limit: limit,
				page: page,
			}),
		});

		if(resp.ok) {
			const data = await resp.json();
			pending = data.data;
		}
	};

	const search = debounce(async () => {
		await fetchMembers();
    }, 300);

	$effect(() => {
		(async () => {
			await fetchMembers();
		})();
	});

	const redirectToProfile = (username: string) => {
        window.location.href = `/profile/${username}`;
    };

    let currCommunity: Community | null = $state(null);
	let activeTab: string = $state("top");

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
        let orderDescBy: string = "";
        const orderAscBy: string = "";
		let media_only: boolean = false;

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
				orderDescBy = "likes_count";
                break;
        }

        const data = await fetchTweetsWithConditions(
            false,
            false,
            "",
            [],
            communityId,
            "",
            cursor,
            media_only,
			orderDescBy,
			orderAscBy,
			false,
        );
        if(!data.tweets || data.tweets.length <= 0) {
            hasMoreTweets = false;
            return;
        }
        tweets = [...tweets, ...data.tweets.filter((n: Tweet) => !tweets.some((o) => o.tweetId === n.tweetId))];
        isFetching = false;
        cursor = data.next_cursor;
    };

	const setActiveTab = (tab: string) => {
        if(tab === activeTab) {
            return;
        }

        if(tab === "top") {
            window.location.href = `/community/${communityId}`;
        } else {
            window.location.href = `/community/${communityId}/${tab}`;
        }
    };

	const fetchCommunity = async () => {
		const token = await getAccessToken();
		const resp = await fetch("http://localhost:7900/api/community/get-community-by-id", {
			method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
			body: JSON.stringify({
				communityId: communityId
			}),
		});

		if(resp.ok) {
			const data = await resp.json();
			currCommunity = data.data.community;
		}
	};

	const redirectToTweet = (tweetId: string) => {
        getTweetById(tweetId);
        return;
    };

	const updatePendingUser = async (username: string, accepted: boolean) => {
		const token = await getAccessToken();
		await fetch("http://localhost:7900/api/community/update-join", {
			method: "PATCH",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
			body: JSON.stringify({
				communityId: communityId,
				username: username,
				accepted: accepted,
			}),
		});
	};

	let mainContainer: HTMLElement;

    onMount(async () => {
        if (!communityId || communityId.trim() === "") {
            back();
            return;
        }

        if(communityUrl && communityUrl.trim() !== "") {
            const urlParts = communityUrl.split("/")[3];

			await fetchCommunity();

            switch (urlParts) {
                case "top":
                    activeTab = "top";
                    break;
                case "latest":
                    activeTab = "latest";
                    break;
                case "media":
                    activeTab = "media";
                    break;
				case "about":
                    activeTab = "about";
					await fetchModerators();
                    break;
				case "manage-members":
					if(!currCommunity?.isOwner && !currCommunity?.isModerator){
						history.back();
					}
                    activeTab = "manage-members";
					await fetchPending();
                    break;
                default:
                    activeTab = "top";
					break;
            }
        }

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
                <h1>{currCommunity?.communityName}</h1>
            </button>
        </div>
    </header>
  </header>

  <div class="profile-main-content">
    <div class="profile-section">
      <div class="cover-photo">
        <img src={currCommunity?.banner || "/placeholder.svg"} alt="Cover" />
      </div>
      <div class="profile-info">
        <div class="profile-header">
          <div class="profile-profile-picture">
            <img src={currCommunity?.icon} alt="" />
          </div>
          <button
            type="button"
            class="follow-button"
            class:following={currCommunity?.joined || currCommunity?.pending}
            onclick={async (e: MouseEvent) => {
              e.stopPropagation();
			  if(currCommunity){
				  await requestJoin(currCommunity.communityId);
			  }
            }}
          >
            {currCommunity?.joined ? "Joined" : currCommunity?.pending ? "Pending" : "Request to Join"}
          </button>
        </div>
        <div class="profile-details">
          <div class="profile-name-section">
            <h2 class="profile-user-name">{currCommunity?.communityName}</h2>
          </div>
          <p class="bio">{currCommunity?.description}</p>
          <div class="follow-stats">
            <!-- svelte-ignore a11y_no_static_element_interactions -->
            <div class="stat">
              <!-- svelte-ignore a11y_click_events_have_key_events -->
              <span class="stat-number" onclick={(e: MouseEvent) => {
				e.stopPropagation();
				modalOpen = true;
			  }}>{formatNumber(currCommunity?.memberCount || 0)}</span>
              <span class="stat-label">Members</span>
            </div>
          </div>
        </div>
      </div>
      <nav class="profile-nav">
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === "top"}
          onclick={() => setActiveTab("top")}
        >
          Top
        </button>
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === "latest"}
          onclick={() => setActiveTab("latest")}
        >
          Latest
        </button>
		<button
          type="button"
          class="nav-tab"
          class:active={activeTab === "about"}
          onclick={() => setActiveTab("about")}
        >
          About
        </button>
        <button
          type="button"
          class="nav-tab"
          class:active={activeTab === "media"}
          onclick={() => setActiveTab("media")}
        >
          Media
        </button>
		{#if currCommunity?.isModerator || currCommunity?.isOwner}
			<button
          type="button"
          class="nav-tab"
          class:active={activeTab === "manage-members"}
          onclick={() => setActiveTab("manage-members")}
        >
          Manage Members
        </button>
		{/if}
      </nav>
    </div>

    <div class="content-area">
      <div class="feed">
        {#if activeTab === "top" || activeTab === "latest"}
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
		{:else if activeTab === "about" && currCommunity}
		  <!-- svelte-ignore a11y_no_static_element_interactions -->
		  <div>
			<h2>Creator</h2>
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<div
				class="chatroom-modal-user-item"
				onclick={() => redirectToProfile(owner?.userProfile.username as string)}
			>
				<div class="chatroom-modal-user-picture-container">
					<img src={owner?.userProfile.profilePicture} alt="" class="chatroom-modal-user-picture" />
				</div>
				<div class="chatroom-modal-user-info">
					<div class="chatroom-modal-user-name">
						{owner?.userProfile.name}
						{#if owner?.userProfile.isVerified}
							<Verified fill="#1d9bf0" />
						{/if}
					</div>
					<div class="chatroom-modal-user-username">@{owner?.userProfile.username}</div>
				</div>
			</div>
		  </div>
		  <div>
			<h2>Creation Date</h2>
			<p>{typecastTimestampbbToDate(currCommunity.createdAt)}</p>
		  </div>
		  <div>
			<h2>Rules</h2>
			{#each currCommunity.rules as rule, idx (idx)}
				<p>{idx + 1}. {rule}</p>
			{/each}
		  </div>
		  <div>
			<h2>Moderators</h2>
			<select class="limit-select" bind:value={limit}>
				<option value={25}>25</option>
				<option value={30}>30</option>
				<option value={35}>35</option>
			</select>
			<div class="chatroom-modal-users-list">				{#each moderators as user (user)}
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<div
						class="chatroom-modal-user-item"
						onclick={() => redirectToProfile(user.userProfile.username as string)}
					>
						<div class="chatroom-modal-user-picture-container">
							<img src={user.userProfile.profilePicture} alt="" class="chatroom-modal-user-picture" />
						</div>
						<div class="chatroom-modal-user-info">
							<div class="chatroom-modal-user-name">
								{user.userProfile.name}
								{#if user.userProfile.isVerified}
									<Verified fill="#1d9bf0" />
								{/if}
							</div>
							<div class="chatroom-modal-user-username">@{user.userProfile.username}</div>
						</div>
					</div>
				{/each}
			</div>
			<div class="page-btn-container">
				<button type="button" class="page-btn" disabled={page === 1} onclick={async (e: MouseEvent) => {
					e.stopPropagation();
					page--;
					await fetchMembers();
				}}>Previous</button>
				<button type="button" class="page-btn" onclick={async (e: MouseEvent) => {
					e.stopPropagation();
					page++;
					await fetchMembers();
				}}>Next</button>
			</div>
		  </div>
		{:else if activeTab === "manage-members"}
		  <select class="limit-select" bind:value={limit}>
				<option value={25}>25</option>
				<option value={30}>30</option>
				<option value={35}>35</option>
			</select>
			<div class="chatroom-modal-users-list">				{#each pending as user (user)}
					<!-- svelte-ignore a11y_no_static_element_interactions -->
					<!-- svelte-ignore a11y_click_events_have_key_events -->
					<div
						class="chatroom-modal-user-item"
						onclick={() => redirectToProfile(user.userProfile.username as string)}
					>
						<div class="chatroom-modal-user-picture-container">
							<img src={user.userProfile.profilePicture} alt="" class="chatroom-modal-user-picture" />
						</div>
						<div class="chatroom-modal-user-info">
							<div class="chatroom-modal-user-name">
								{user.userProfile.name}
								{#if user.userProfile.isVerified}
									<Verified fill="#1d9bf0" />
								{/if}
							</div>
							<div class="chatroom-modal-user-username">@{user.userProfile.username}</div>
						</div>
						<button type="button" onclick={async (e: MouseEvent) => {
							e.stopPropagation();
							await updatePendingUser(user.userProfile.username, true);
						}}>Accept</button>
						<button type="button" onclick={async (e: MouseEvent) => {
							e.stopPropagation();
							await updatePendingUser(user.userProfile.username, false);
						}}>Decline</button>
					</div>
				{/each}
			</div>
			<div class="page-btn-container">
				<button type="button" class="page-btn" disabled={page === 1} onclick={async (e: MouseEvent) => {
					e.stopPropagation();
					page--;
					await fetchMembers();
				}}>Previous</button>
				<button type="button" class="page-btn" onclick={async (e: MouseEvent) => {
					e.stopPropagation();
					page++;
					await fetchMembers();
				}}>Next</button>
			</div>
        {/if}
      </div>
    </div>

	{#if modalOpen}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="chatroom-modal-background" onclick={() => {closeModal();}}>
            <div class="chatroom-modal" onclick={(e: MouseEvent) => e.stopPropagation()}>
				<nav class="profile-nav">
					<button
					type="button"
					class="nav-tab"
					class:active={modalMember === "members"}
					onclick={async () => {
						modalMember = "members";
						await fetchMembers();
					}}
					>
						Members
					</button>
					<button
					type="button"
					class="nav-tab"
					class:active={modalMember === "moderators"}
					onclick={async () => {
						modalMember = "moderators";
						await fetchMembers();
					}}
					>
						Moderators
					</button>
				</nav>
				<div class="chatroom-search">
					<Search />
					<input type="text" placeholder="Search People" class="chatroom-search-bar" bind:value={modalSearchQuery} oninput={async () => {
						await search();
					}}>
				</div>
				<select class="limit-select" bind:value={modalLimit}>
					<option value={25}>25</option>
					<option value={30}>30</option>
					<option value={35}>35</option>
				</select>
				<div class="chatroom-modal-users-list">					{#each members as user (user)}
						<div
							class="chatroom-modal-user-item"
							onclick={() => redirectToProfile(user.userProfile.username as string)}
						>
							<div class="chatroom-modal-user-picture-container">
								<img src={user.userProfile.profilePicture} alt="" class="chatroom-modal-user-picture" />
							</div>
							<div class="chatroom-modal-user-info">
								<div class="chatroom-modal-user-name">
									{user.userProfile.name}
									{#if user.userProfile.isVerified}
										<Verified fill="#1d9bf0" />
									{/if}
								</div>
								<div class="chatroom-modal-user-username">@{user.userProfile.username}</div>
							</div>
						</div>
					{/each}
				</div>
				<div class="page-btn-container">
					<button type="button" class="page-btn" disabled={modalPage === 1} onclick={async (e: MouseEvent) => {
						e.stopPropagation();
						modalPage--;
						await fetchMembers();
					}}>Previous</button>
					<button type="button" class="page-btn" onclick={async (e: MouseEvent) => {
						e.stopPropagation();
						modalPage++;
						await fetchMembers();
					}}>Next</button>
				</div>
            </div>
        </div>
    {/if}
</main>