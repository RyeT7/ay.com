<script lang="ts">
    import { Search } from "lucide-svelte";
    import type { Community, CommunityCategory } from "../../../lib/interface";
    import { ArrowLeft } from "@lucide/svelte";
    import { debounce, fetchCommunities, requestJoin } from "../../../lib/action";
    import { getAccessToken } from "../../../lib/Middleware";
    import { onMount } from "svelte";
    import { navigate } from "svelte-routing";

    let communities: Community[] = $state([]);
    let activeTab: string = $state("joined");
    let page: number = $state(1);
    let limit: number = $state(25);
    let searchQuery: string = $state("");
    let allCategories: CommunityCategory[] = $state([]);
    let selectedCategory: string = $state("");

    const {back} = $props();

    const getCommunities = async (
        byUser: boolean,
        userFilterType: string
    ) => {
        let byCategories: boolean = false;
        let categories: string[] = [];
        if(selectedCategory){
            byCategories = true;
            categories = [selectedCategory];
        }

        let byTitle: boolean = false;
        let title: string = "";
        if(searchQuery.trim()) {
            byTitle = true;
            title = searchQuery;
        }

        const data = await fetchCommunities(
            byUser,
            byCategories,
            categories,
            byTitle,
            title,
            userFilterType,
            page,
            limit,
            true,
        );

        communities = data;
    };

    const search = debounce(async () => {
        if (!searchQuery.trim()) {
            return;
        }

        page = 1;

        if(activeTab === "joined") {
            await getCommunities(
                true,
                "accepted",
            );
        } else if(activeTab === "pending") {
            await getCommunities(
                true,
                "pending",
            );
        } else if(activeTab === "") {
            await getCommunities(
                false,
                "",
            );
        }
    }, 300);

    const nextPage = async () => {
        page = page + 1;

        if(activeTab === "joined") {
            await getCommunities(
                true,
                "accepted"
            );
        } else if(activeTab === "pending") {
            await getCommunities(
                true,
                "pending"
            );
        } else if(activeTab === "") {
            await getCommunities(
                false,
                "any"
            );
        }
    };

    const prevPage = async () => {
        page = page - 1;

        if(activeTab === "joined") {
            await getCommunities(
                true,
                "accepted"
            );
        } else if(activeTab === "pending") {
            await getCommunities(
                true,
                "pending"
            );
        } else if(activeTab === "") {
            await getCommunities(
                false,
                "any"
            );
        }
    };

    const refreshCommunities = async () => {
        page = 1;

        if(activeTab === "joined") {
            await getCommunities(
                true,
                "accepted"
            );
        } else if(activeTab === "pending") {
            await getCommunities(
                true,
                "pending"
            );
        } else if(activeTab === "") {
            await getCommunities(
                false,
                "any"
            );
        }
    };

    const getCategories = async () => {
        const token = await getAccessToken();
        const resp = await fetch("http://localhost:7900/api/community/get-community-categories", {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
        });

        if(resp.ok){
            const data = await resp.json();
            allCategories = data.data.categories;
        }
    };

    const redirectToCommunity = (community: Community) => {
        navigate(`/community/${community.communityId}`);
    };

    $effect(() => {
        (async () => {
            await refreshCommunities();
        })();
    });

    onMount(async () => {
        if(activeTab === "joined") {
            await getCommunities(
                true,
                "accepted"
            );
        } else if(activeTab === "pending") {
            await getCommunities(
                true,
                "pending"
            );
        } else if(activeTab === "") {
            await getCommunities(
                false,
                "any"
            );
        }
        await getCategories();
    });

    const redirectToCreateCommunity = () => {
        navigate("/create-community");
    };
</script>

<main class="communities-page">
    <header class="header">
        <div class="header-content">
          <header class="main-header">
            <div class="header-content">
                <button type="button" class="tweet-back" onclick={() => back()}>
                    <ArrowLeft />
                    <h1>Communities</h1>
                </button>
            </div>
        </header>
    </header>
    <div class="community-header">
        <div class="chatroom-search">
            <Search />
            <input type="text" placeholder="Search for communities" class="chatroom-search-bar" bind:value={searchQuery} oninput={() => {
                search();
            }}>
        </div>
        <div class="community-select">
            <select class="category-select" bind:value={selectedCategory}>
                <option value="">Filter by Category</option>
                {#each allCategories as category (category)}
                    <option value={category.categoryName}>{category.categoryName}</option>
                {/each}
            </select>
            <select class="limit-select" bind:value={limit}>
                <option value={25}>25</option>
                <option value={30}>30</option>
                <option value={35}>35</option>
            </select>
        </div>
        <button type="button" class="create-community-btn" onclick={(e: MouseEvent) => {
            e.stopPropagation();
            redirectToCreateCommunity();
        }}>
            Create Community
        </button>
    </div>

    <div class="community-tabs">
        <ul class="community-tabs-list">
            <li>
            <button
                type="button"
                class="community-tab-btn {activeTab === "joined" ? "active" : ""}"
                onclick={async () => {
                    activeTab = "joined";
                    await refreshCommunities();
                }}
            >
                Joined
            </button>
            </li>
            <li>
            <button
                type="button"
                class="community-tab-btn {activeTab === "pending" ? "active" : ""}"
                onclick={async () => {
                    activeTab = "pending";
                    await refreshCommunities();
                }}
            >
                Pending
            </button>
            </li>
            <li>
            <button
                type="button"
                class="community-tab-btn {activeTab === "" ? "active" : ""}"
                onclick={async () => {
                    activeTab = "";
                    await refreshCommunities();
                }}
            >
                Discover
            </button>
            </li>
        </ul>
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
        {#if communities.length === 0}
            <div class="no-community-container">
                <h3 class="no-community-text">
                    {#if activeTab === "joined"}
                        No communities joined yet
                    {:else if activeTab === "pending"}
                        No pending requests
                    {:else}
                        No communities found
                    {/if}
                </h3>
            </div>
        {/if}
    </div>

    <div class="page-btn-container">
        <button type="button" class="page-btn" disabled={page === 1} onclick={async (e: MouseEvent) => {
            e.stopPropagation();
            await prevPage();
        }}>Previous</button>
        <button type="button" class="page-btn" onclick={async (e: MouseEvent) => {
            e.stopPropagation();
            await nextPage();
        }}>Next</button>
    </div>
</main>