<script lang="ts">
    import { Check, Mail, X } from "@lucide/svelte";
    import { Search } from "lucide-svelte";
    import type { Chatroom, UserProfile } from "../../../lib/interface";
    import { formatTime } from "../../../lib/action";
    import { onMount } from "svelte";
    import { getAccessToken } from "../../../lib/Middleware";
    import { navigate } from "svelte-routing";

    let chatrooms: Chatroom[] = $state([]);
    let users: UserProfile[] = $state([]);
    let selectedUsers: UserProfile[] = $state([]);
    let showNewChatroomModal: boolean = $state(false);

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
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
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
        }
    };

    const openChatroom = async (chatroom: Chatroom) => {
        navigate(`/messages/${chatroom.chatroomId}`);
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
            <Mail onclick={() => {showNewChatroomModal = true;}} />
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
        <div class="chatroom-modal-background" onclick={() => {showNewChatroomModal = false;}}>
            <div class="chatroom-modal" onclick={(e: MouseEvent) => e.stopPropagation()}>
                <div class="chatroom-modal-header">
                    <h2>New Message</h2>
                    <button type="button" class="chatroom-modal-button {selectedUsers.length > 0 ? "active" : ""}" onclick={async () => await createChatroom()}>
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
                                <div class="chatroom-modal-user-name">{user.name}</div>
                                <div class="chatroom-modal-user-username">@{user.username}</div>
                            </div>
                            {#if selectedUsers.includes(user)}
                                <Check />
                            {/if}
                        </div>
                    {/each}
                </div>
            </div>
        </div>
    {/if}
</aside>