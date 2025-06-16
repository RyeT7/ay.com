<script lang="ts">
    import { ChartBar, Image, Trash, X } from "@lucide/svelte";
    import { getAccessToken } from "../../lib/Middleware";
    import type { Community } from "../../lib/interface";
    import { fetchCommunities } from "../../lib/action";
    import { onMount } from "svelte";
    let {closeModal, user, repliesTo} = $props();

    let content: string = $state("");
    let medias: {
        mediaURL: string,
        mediaBytes: number[],
        mediaType: string,
    }[] = $state([]);
    let selectedCategories: string[] = $state([]);
    let pollOptions: string[] = $state([]);
    let showPoll: boolean = $state(false);
    let selectedCommunity: string = $state("");
    let showMedia: boolean = $state(true);

    let userCommunities: Community[] = $state([]);

    const extractHashtags = (text: string) => {
        const matches = text.match(/#\w+/g);
        if (!matches){
            return [];
        };
        return [...new Set(matches)];
    };

    const getCommunities = async () => {
        const data = await fetchCommunities(
            true,
            false,
            [],
            false,
            "",
            "accepted",
            0,
            0,
            false,
        );

        userCommunities = data;
    };

    const availableCategories = [
        "Technology", "Design", "Marketing", "Business", "Health", "Fitness", "Food", "Travel", "Gaming", "Music", "Art", "Science", "Education", "Politics"
    ];

    const createMessageTweet = async () => {
        const token = await getAccessToken();
        await fetch("http://localhost:7900/api/tweet/create-tweet", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                "replied_to": repliesTo || "",
                "category": [],
                "community": selectedCommunity,
                "message": {
                    "content": content,
                    "tweet_media": medias.map((media) => ({
                            "media": media.mediaBytes,
                            "media_type": media.mediaType,
                    })),
                },
                "hashtags": extractHashtags(content),
            }),
            credentials: "include",
        });
    };

    const createPollTweet = async () => {
        const token = await getAccessToken();
        await fetch("http://localhost:7900/api/tweet/create-tweet", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            body: JSON.stringify({
                "replied_to": repliesTo || "",
                "category": [],
                "community": "",
                "poll": {
                    "content": content,
                    "participants": "",
                    "option1": pollOptions[0],
                    "option2": pollOptions[1],
                    "option3": pollOptions[2] || "",
                    "option4": pollOptions[3] || "",
                },
                "hashtags": extractHashtags(content),
            }),
            credentials: "include",
        });
    };

    const toggleCategory = (category: string) => {
        if (selectedCategories.includes(category)) {
            selectedCategories = selectedCategories.filter((c: string) => c !== category);
        } else {
            if (selectedCategories.length < 3) {
            selectedCategories = [...selectedCategories, category];
            }
        }
    };

    const addPollOption = () => {
        if (pollOptions.length < 4) {
            pollOptions = [...pollOptions, ""];
        }
    };

    const removePollOption = (index: number) => {
        if (pollOptions.length > 2) {
            pollOptions = pollOptions.filter((_, i: number) => i !== index);
        }
    };

    const handleFileSelect = (e: Event) => {
        if(e.target === null) {
            return;
        }

        const files = e.target as HTMLInputElement;
        const targetFiles = files.files;
        if (!targetFiles || targetFiles.length === 0) {
            return;
        };
        const remainingSlots = 4 - medias.length;
        if (remainingSlots <= 0) {
            return;
        };

        const filesToAdd = Array.from(targetFiles).slice(0, remainingSlots);

        const handleImage = async (file: File) => {
            const arrayFile = await file.arrayBuffer() as ArrayBuffer;

            const imageBytes = Array.from(new Uint8Array(arrayFile));

            return imageBytes;
        };

        filesToAdd.forEach(file => {
            const reader = new FileReader();
            reader.onload = async (e) => {
                medias = [...medias, {
                    mediaURL: e.target?.result as string,
                    mediaBytes: await handleImage(file),
                    mediaType: file.type as string || "application/octet-stream",
                }];
            };
            reader.readAsDataURL(file);
        });

    };

    const removeMediaFile = (index: number) => {
        medias = medias.filter((_, i: number) => i !== index);
    };

    const togglePoll = () => {
        if(!showPoll) {
            medias = [];
            showMedia = false;
            showPoll = true;
        } else {
            showMedia = true;
            showPoll = false;
        }
    };

    const postTweet = async () => {
        if(!showPoll) {
            await createMessageTweet();
        } else {
            await createPollTweet();
        }

        closeModal();
    };

    onMount(async () => {
        await getCommunities();
    });
</script>

<div class="thread-modal">
    <div class="modal-container">
        <div class="modal-header">
            <button type="button" class="modal-close-btn" onclick={() => closeModal()}><X /></button>
            <h2>Create Post</h2>
        </div>

        <div class="modal-body">
            <div class="tweet-modal-compose-container">
                <img src={user.profilePicture} alt="" class="avatar">
                <div class="tweet-modal-compose">
                    <!-- svelte-ignore a11y_autofocus -->
                    <textarea bind:value={content} autofocus placeholder="What's Happening?"></textarea>

                    {#if medias.length > 0}
                        <div class="tweet-modal-media-previews">
                            {#each medias as media, index (media)}
                                <div class="tweet-modal-media-preview">
                                    {#if media.mediaType?.startsWith("image")}
                                        <img src={media.mediaURL} alt="Media preview">
                                    {:else if media.mediaType?.startsWith("video")}
                                        <video src={media.mediaURL} controls><track kind="captions"></video>
                                    {/if}
                                    <button type="button" class="remove-media-preview" onclick={() => removeMediaFile(index)}><X /></button>
                                </div>
                            {/each}
                        </div>
                    {/if}

                    {#if showPoll === true}
                        <div class="tweet-modal-poll-container">
                            <h3>Create a poll</h3>
                            {#each pollOptions as option, index (index)}
                                <div class="tweet-modal-poll-option" aria-label={option}>
                                    <input type="text" placeholder={`Option ${index + 1}`} class="tweet-modal-poll-input" bind:value={pollOptions[index]} />
                                    {#if index > 1 && pollOptions.length > 2}
                                        <button type="button" class="remove-option" onclick={() => removePollOption(index)}>
                                            <Trash />
                                        </button>
                                    {/if}
                                </div>
                            {/each}

                            {#if pollOptions.length < 4}
                                <button type="button" class="tweet-modal-add-option-btn" onclick={() => addPollOption()}>
                                    Add option
                                </button>
                            {/if}
                        </div>
                    {/if}

                    <div class="tweet-modal-categories-section">
                        <h3>Categories (select up to 3)</h3>
                        <div class="tweet-modal-categories-container">
                            {#each availableCategories as category (category)}
                                <button type="button" class:selected={selectedCategories.includes(category)} onclick={() => toggleCategory(category)}
                                >
                                    {category}
                                </button>
                            {/each}
                        </div>
                    </div>

                    <div class="tweet-modal-community-section">
                        <h3>Post to community</h3>
                        <select bind:value={selectedCommunity} class="tweet-modal-community-select">
                            <option value="" selected disabled>Post to your profile</option>
                            {#each userCommunities as community (community)}
                                <option value={community.communityId}>{community.communityName}</option>
                            {/each}
                        </select>
                    </div>
                </div>
            </div>
        </div>

        <div class="modal-footer">
            <div class="modal-tools">
                {#if showMedia}
                    <label class="tweet-modal-btn">
                        <input type="file" accept="image/jpg,image/jpeg,image/png,video/mp4" multiple onchange={handleFileSelect} class="file-input" />
                        <Image />
                        <span>Media</span>
                    </label>
                {/if}

                <button type="button" class="tweet-modal-btn" onclick={() => togglePoll()}>
                    <ChartBar />
                    <span>Poll</span>
                </button>
            </div>

            <button type="button" class="tweet-modal-post-btn" disabled={!content.trim()} onclick={() => postTweet()}>
                Post
            </button>
        </div>
    </div>
</div>