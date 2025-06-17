<script lang="ts">
    import { Check, Image, Mail, Verified, X } from "@lucide/svelte";
    import { Search } from "lucide-svelte";
    import type { Chatroom, UserProfile } from "../../../lib/interface";
    import { formatTime } from "../../../lib/action";
    import { onMount } from "svelte";
    import { getAccessToken } from "../../../lib/Middleware";    let chatrooms: Chatroom[] = $state([]);
    let users: UserProfile[] = $state([]);
    let selectedUsers: UserProfile[] = $state([]);
    let showNewChatroomModal: boolean = $state(false);    let showContextMenu: boolean = $state(false);
    let contextMenuChatroom: Chatroom | null = $state(null);    let contextMenuX: number = $state(0);
    let contextMenuY: number = $state(0);
    let contextMenuElement: HTMLDivElement | undefined = $state();

    $effect(() => {
        if (contextMenuElement && showContextMenu) {
            contextMenuElement.style.left = contextMenuX + "px";
            contextMenuElement.style.top = contextMenuY + "px";
        }
    });

    let groupName: string = $state("");
    let groupPictureURL: string | null = $state(null);
    let groupPictureBytes: number[] | null = $state(null);
    let groupPictureType: string | null = $state(null);

    const handleImage = async (e: Event) => {
        if(e.target === null) {
            groupPictureBytes = null;
            return;
        }

        const target = e.target as HTMLInputElement;
        const targetFile = target.files?.[0];

        if (!targetFile) {
            groupPictureURL = null;
            groupPictureBytes = null;
            groupPictureType = null;
            return;
        }

        groupPictureURL = URL.createObjectURL(targetFile as Blob);

        const arrayFile = await targetFile.arrayBuffer() as ArrayBuffer;

        groupPictureBytes = Array.from(new Uint8Array(arrayFile));
        groupPictureType = targetFile.type as string || "application/octet-stream";
    };

    let modalStep: number = $state(0);

    const closeModal = () => {
        selectedUsers = [];
        groupName = "";
        groupPictureURL = null;
        groupPictureBytes = null;
        groupPictureType = null;
        modalStep = 0;
        showNewChatroomModal = false;
    };

    const fetchChatrooms = async () => {
        const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/chat/get-chatrooms", {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include"
        });

        if(res.ok) {
            const data = await res.json();
            chatrooms = data.data.chatrooms;
        }
    };

    const fetchUsers = async () => {
        const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/user/get-user-profiles", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
            body: JSON.stringify({
                bySearch: false,
                query: "",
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
            users = data.data.userProfiles;
        }
    };

    const toggleSelectedUser = (user: UserProfile) => {
        if (selectedUsers.includes(user)) {
            selectedUsers = selectedUsers.filter(u => u !== user);
        } else {
            selectedUsers = [...selectedUsers, user];
        }
    };

    const createChatroom = async () => {
        if(selectedUsers.length < 1) {
            return;
        }

        const token = await getAccessToken();

        if(selectedUsers.length == 1) {
            await fetch("http://localhost:7900/api/chat/create-chatroom/private", {
                method: "POST",
                headers: {
                    "Content-type": "application/json",
                    "Authorization": `Bearer ${token}`
                },
                credentials: "include",
                body: JSON.stringify({
                    withUser: selectedUsers[0].username,
                }),
            });
        } else {
            await fetch("http://localhost:7900/api/chat/create-chatroom/group", {
                method: "POST",
                headers: {
                    "Content-type": "application/json",
                    "Authorization": `Bearer ${token}`
                },
                credentials: "include",
                body: JSON.stringify({
                    withUsers: selectedUsers.map((u) => u.username),
                    name: groupName,
                    picture: {
                        media: groupPictureBytes,
                        mediaType: groupPictureType,
                    },
                }),
            });
        }
    };
    const openChatroom = async (chatroom: Chatroom) => {
        window.location.href = `/messages/${chatroom.chatroomId}`;
    };

    const deleteChatHistory = async (chatroom: Chatroom) => {
        const token = await getAccessToken();
        const res = await fetch("http://localhost:7900/api/chat/delete-history", {
            method: "DELETE",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
            body: JSON.stringify({
                chatroomId: chatroom.chatroomId,
            }),
        });

        if (res.ok) {
            chatrooms = chatrooms.filter(c => c.chatroomId !== chatroom.chatroomId);
            showContextMenu = false;
            contextMenuChatroom = null;
        }
    };
    const showChatroomContextMenu = (e: MouseEvent, chatroom: Chatroom) => {
        e.preventDefault();
        e.stopPropagation();
        contextMenuX = e.clientX;
        contextMenuY = e.clientY;
        contextMenuChatroom = chatroom;
        showContextMenu = true;
    };

    const closeContextMenu = () => {
        showContextMenu = false;
        contextMenuChatroom = null;
    };

    onMount(async() => {
        await fetchChatrooms();
        await fetchUsers();
    });
</script>

<aside class="chatrooms-container">
    <div class="chatrooms-header">
        <div class="chatrooms-title">
            <h1>Messages</h1>
            <Mail onclick={() => {showNewChatroomModal = true; modalStep = 1;}} />
        </div>
        <div class="chatroom-search">
            <Search />
            <input type="text" placeholder="Search for Direct Messages" class="chatroom-search-bar">
        </div>
    </div>
    {#each chatrooms as chatroom (chatroom)}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div
            class="chatroom"
            role="button"
            tabindex="0"
            aria-label={`${chatroom}`}
            onclick={(e: MouseEvent) => {
                e.stopPropagation();
                openChatroom(chatroom);
            }}
            oncontextmenu={(e: MouseEvent) => {
                showChatroomContextMenu(e, chatroom);
            }}
        >
            <img src={chatroom.chatroomPicture} alt="" class="chatroom-info-picture" />
            <div class="chatroom-info">
                <div class="chatroom-info-header">
                    <span class="chatroom-info-name">{chatroom.chatroomName}</span>
                    <span class="chatroom-info-username">{chatroom.chatroomHandler}</span>
                    <span class="chatroom-last-message-time">{formatTime(chatroom.lastMessageTime)}</span>
                </div>
                {#if chatroom.lastMessage}
                    <div class="chat-room-last-message">
                        {chatroom.lastMessage}
                    </div>
                {/if}
            </div>
        </div>
    {/each}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    {#if showNewChatroomModal}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <div class="chatroom-modal-background" onclick={() => {showNewChatroomModal = false; modalStep = 0;}}>
            <div class="chatroom-modal" onclick={(e: MouseEvent) => e.stopPropagation()}>
                {#if modalStep === 1}
                    <div class="chatroom-modal-header">
                        <h2>New Message</h2>
                        <button
                            type="button"
                            class="chatroom-modal-button {selectedUsers.length > 0 ? "active" : ""}"
                            onclick={async () => {
                                if(selectedUsers.length == 1){
                                    await createChatroom();
                                    closeModal();
                                } else {
                                    modalStep = 2;
                                }
                            }}
                        >
                            Next
                        </button>
                    </div>
                    <div class="chatroom-search">
                        <Search />
                        <input type="text" placeholder="Search People" class="chatroom-search-bar">
                    </div>
                    {#if selectedUsers.length > 0}
                        <div class="chatroom-modal-selected-users">
                            <div class="chatroom-modal-selected-users-list">
                                {#each selectedUsers as user (user)}
                                    {#if user}
                                    <div class="chatroom-modal-selected-user-chip">
                                        <img src={user.profilePicture} alt="" class="chatroom-modal-selected-user-picture" />
                                        <span class="chatroom-modal-selected-user-name">{user.name}</span>
                                        <button
                                            type="button"
                                            class="chatroom-modal-remove-user-btn"
                                            onclick={() => {toggleSelectedUser(user);}}
                                            aria-label="Remove"
                                        >
                                            <X />
                                        </button>
                                    </div>
                                    {/if}
                                {/each}
                            </div>
                        </div>
                    {/if}
                    <div class="chatroom-modal-users-list">
                        {#each users as user (user)}
                            <div
                                class="chatroom-modal-user-item {selectedUsers.includes(user) ? "selected" : ""}"
                                onclick={() => {toggleSelectedUser(user);}}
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
                                {#if selectedUsers.includes(user)}
                                    <Check />
                                {/if}
                            </div>
                        {/each}
                    </div>
                {:else if modalStep === 2}
                    <div class="chatroom-modal-header">
                        <h2>Create Group</h2>
                        <button
                            type="button"
                            class="chatroom-modal-button {selectedUsers.length >= 2 && groupPictureURL !== null && groupName.trim() !== "" ? "active" : ""}"
                            disabled={!(selectedUsers.length >= 2 && groupPictureURL !== null && groupName.trim() !== "")}
                            onclick={async () => {
                                await createChatroom();
                                closeModal();
                            }}>
                            Create
                        </button>
                    </div>
                    <div class="group-details">
                        <div class="group-image-container">
                            {#if groupPictureURL}
                                <img src={groupPictureURL} alt="" class="group-image-preview" />
                            {:else}
                                <div class="group-image-placeholder">
                                    <Image />
                                </div>
                            {/if}
                            <label for="group-image-input" class="group-image-upload-btn">
                                {groupPictureURL ? "Change photo" : "Add photo"}
                            </label>
                            <input
                                type="file"
                                id="group-image-input"
                                accept="image/*"
                                onchange={handleImage}
                                class="file-input"
                            />
                        </div>

                        <div class="group-name-container">
                            <input
                                type="text"
                                bind:value={groupName}
                                placeholder="Group name (required)"
                                class="group-name-input"
                            />
                        </div>

                        <div class="group-members">
                            <h3 class="group-members-title">Group members</h3>
                            <div class="group-members-list">
                                {#each selectedUsers as user (user)}
                                    <div class="group-member-item">
                                        <div class="chatroom-modal-user-picture-container">
                                            <img src={user.profilePicture} alt="" class="chatroom-modal-user-picture" />
                                        </div>                        <div class="chatroom-modal-user-info">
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
                        </div>
                    </div>
                {/if}
            </div>
        </div>
    {/if}
    {#if showContextMenu && contextMenuChatroom}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div class="context-menu-overlay" onclick={closeContextMenu}>            <div
                class="context-menu"
                onclick={(e: MouseEvent) => e.stopPropagation()}
                bind:this={contextMenuElement}
            >
                <button
                    type="button"
                    class="context-menu-item delete"
                    onclick={() => deleteChatHistory(contextMenuChatroom!)}
                >
                    Delete chat history
                </button>
            </div>
        </div>
    {/if}
</aside>

<style>
    .context-menu-overlay {
        position: fixed;
        top: 0;
        left: 0;
        width: 100vw;
        height: 100vh;
        z-index: 9999;
        background: transparent;
    }

    .context-menu {
        position: fixed;
        background: var(--primary-color);
        border: 1px solid var(--tertiary-color);
        border-radius: 8px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        z-index: 10000;
        min-width: 160px;
    }

    .context-menu-item {
        display: block;
        width: 100%;
        padding: 12px 16px;
        border: none;
        background: transparent;
        color: var(--contrast-color);
        text-align: left;
        cursor: pointer;
        font-size: 14px;
        border-radius: 8px;
    }

    .context-menu-item:hover {
        background: var(--secondary-color);
    }

    .context-menu-item.delete {
        color: #f91880;
    }

    .context-menu-item.delete:hover {
        background: rgba(249, 24, 128, 0.1);
    }
</style>