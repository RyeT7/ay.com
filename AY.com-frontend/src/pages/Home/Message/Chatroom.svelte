<script lang="ts">
    import { onMount } from "svelte";
    import { getAccessToken } from "../../../lib/Middleware";
    import type { ChatroomHistory, Message, UserProfile } from "../../../lib/interface";
    import { typecastTimestampbbToDate } from "../../../lib/action";
    import { Send, UserPlus, UserMinus, MoreVertical, Trash2, Search, X } from "lucide-svelte";

    const {chatroomId} = $props();

    let history: ChatroomHistory | null = $state(null);
    let messages: Message[] = $state([]);
    let message: string = $state("");
    let websocket: WebSocket | null = $state(null);
    let showGroupOptions: boolean = $state(false);
    let showAddMemberModal: boolean = $state(false);
    let showRemoveMemberModal: boolean = $state(false);
    let availableUsers: UserProfile[] = $state([]);
    let chatroomMembers: UserProfile[] = $state([]);
    let selectedUsersToAdd: Set<string> = $state(new Set());
    let selectedUsersToRemove: Set<string> = $state(new Set());
    let searchQuery: string = $state("");
    let showSearchInput: boolean = $state(false);
    let filteredMessages: Message[] = $state([]);
    let searchInputRef: HTMLInputElement | null = $state(null);

    const fetchChatroom = async () => {
        if (!chatroomId) {
            return;
        }

        const token = await getAccessToken();
        const response = await fetch(`http://localhost:7900/api/chat/get-chatroom-history/${chatroomId}`, {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
        });

        if (response.ok) {
            const data = await response.json();
            history = data.data;
            messages = [...messages, ...data.data.messages.filter((n: Message) => !messages.some((o) => o.messageId === n.messageId))];
        }
    };

    const sendMessage = async () => {
        if(!chatroomId || !history || !message.trim()) {
            return;
        }
        const messageToSend = message.trim();
        message = "";

        const token = await getAccessToken();
        const response = await fetch("http://localhost:7900/api/chat/send-message", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
            body: JSON.stringify({
                chatroomId: history.chatroomId,
                message: messageToSend,
            }),
        });

        if(response.ok) {
            websocket?.send("Ping!");
            await fetchChatroom();
            scrollToBottom();
        }
    };

    const initiateWebsocket = async () => {
        websocket = new WebSocket(`ws://localhost:7993/ws/${chatroomId}`);
        websocket.addEventListener("message", async () => {
            await fetchChatroom();
            scrollToBottom();
        });
    };

    const sendMessageWebsocket = async () => {
        if(!websocket){
            return;
        }

        await sendMessage();
    };

    const handleKeydown = (e: KeyboardEvent) => {
        if (e.key === "Enter" && !e.shiftKey) {
            e.preventDefault();
            if (message.trim().length > 0) {
                sendMessageWebsocket();
            }
        }
    };

    const handleInput = (e: Event) => {
        const target = e.target as HTMLTextAreaElement;
        target.style.height = "auto";
        target.style.height = `${Math.min(target.scrollHeight, 120)}px`;
    };

    const canUnsendMessage = (messageCreatedAt: { seconds: number, nanos: number }): boolean => {
        const messageDate = new Date(messageCreatedAt.seconds * 1000 + messageCreatedAt.nanos / 1000000);
        const now = new Date();
        const timeDiff = now.getTime() - messageDate.getTime();
        return timeDiff <= 60000;
    };

    const unsendMessage = async (messageId: string) => {
        const token = await getAccessToken();
        const response = await fetch("http://localhost:7900/api/chat/unsend-message", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
            body: JSON.stringify({
                messageId: messageId,
            }),
        });

        if (response.ok) {
            messages = messages.filter(msg => msg.messageId !== messageId);
            websocket?.send("Ping!");
        }
    };
    const fetchUsers = async () => {
        if (!chatroomId) return;

        const token = await getAccessToken();

        const membersResponse = await fetch(`http://localhost:7900/api/chat/get-chatroom-members/${chatroomId}`, {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
        });

        if (membersResponse.ok) {
            const membersData = await membersResponse.json();
            chatroomMembers = membersData.data.members;
        }

        const availableResponse = await fetch(`http://localhost:7900/api/chat/get-available-users/${chatroomId}`, {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`
            },
            credentials: "include",
        });

        if (availableResponse.ok) {
            const availableData = await availableResponse.json();
            availableUsers = availableData.data.availableUsers;
        }
    };

    const addMembersToGroup = async () => {
        if (selectedUsersToAdd.size === 0 || !history) return;

        const usernames = Array.from(selectedUsersToAdd);
        const token = await getAccessToken();

        const response = await fetch("http://localhost:7900/api/chat/add-member", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
            body: JSON.stringify({
                chatroomId: history.chatroomId,
                usernames: usernames,
            }),
        });
        if (response.ok) {
            selectedUsersToAdd = new Set();
            showAddMemberModal = false;
            await fetchUsers();
        }
    };

    const removeMembersFromGroup = async () => {
        if (selectedUsersToRemove.size === 0 || !history) return;

        const usernames = Array.from(selectedUsersToRemove);
        const token = await getAccessToken();

        const response = await fetch("http://localhost:7900/api/chat/remove-member", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
            body: JSON.stringify({
                chatroomId: history.chatroomId,
                usernames: usernames,
            }),
        });
        if (response.ok) {
            selectedUsersToRemove = new Set();
            showRemoveMemberModal = false;
            await fetchUsers();
        }
    };
    const toggleUserSelection = (username: string, isAdding: boolean) => {
        if (isAdding) {
            if (selectedUsersToAdd.has(username)) {
                selectedUsersToAdd.delete(username);
            } else {
                selectedUsersToAdd.add(username);
            }
            selectedUsersToAdd = new Set(selectedUsersToAdd);
        } else {
            if (selectedUsersToRemove.has(username)) {
                selectedUsersToRemove.delete(username);
            } else {
                selectedUsersToRemove.add(username);
            }
            selectedUsersToRemove = new Set(selectedUsersToRemove);
        }
    };

    const filterMessages = () => {
        if (!searchQuery.trim()) {
            filteredMessages = messages;
            return;
        }
        const query = searchQuery.toLowerCase();
        filteredMessages = messages.filter(msg =>
            msg.message.toLowerCase().includes(query)
        );
    };

    const toggleSearch = () => {
        showSearchInput = !showSearchInput;
        if (!showSearchInput) {
            searchQuery = "";
            filteredMessages = messages;
        } else {
            setTimeout(() => {
                searchInputRef?.focus();
            }, 100);
        }
    };

    const clearSearch = () => {
        searchQuery = "";
        filteredMessages = messages;
    };

    $effect(() => {
        filterMessages();
    });

    let endMessage: HTMLElement | null = $state(null);
    const scrollToBottom = () => {
        endMessage?.scrollIntoView({
            behavior: "instant",
        });
    };
    onMount(async() => {
        await fetchChatroom();
        await fetchUsers();
        filteredMessages = messages;
        scrollToBottom();

        initiateWebsocket();
    });
</script>

{#if chatroomId && history}
    <main class="chatroom-container">
        <div class="chatroom-header">
            <div class="chatroom-picture">
                <img src={history.chatroomPicture} alt="">
            </div>
            <h2 class="chatroom-name">{history.chatroomName}</h2>
            <div class="search-container">
                {#if showSearchInput}
                    <div class="search-input-wrapper">
                        <input
                            type="text"
                            class="search-input"
                            placeholder="Search messages..."
                            bind:value={searchQuery}
                            bind:this={searchInputRef}
                            onkeydown={(e) => e.key === "Escape" && toggleSearch()}
                        />
                        {#if searchQuery}
                            <button type="button" class="clear-search-btn" onclick={clearSearch}>
                                <X size={16} />
                            </button>
                        {/if}
                    </div>
                {/if}
                <button type="button" class="search-toggle" onclick={toggleSearch}>
                    <Search size={20} />
                </button>
            </div>
            {#if history.type === "group"}
                <div class="group-options">
                    <button
                        type="button"
                        class="options-btn"
                        onclick={() => showGroupOptions = !showGroupOptions}
                    >
                        <MoreVertical size={20} />
                    </button>
                    {#if showGroupOptions}
                        <div class="options-dropdown">
                            <button type="button" onclick={() => { showAddMemberModal = true; showGroupOptions = false; }}>
                                <UserPlus size={16} /> Add Members
                            </button>
                            <button type="button" onclick={() => { showRemoveMemberModal = true; showGroupOptions = false; }}>
                                <UserMinus size={16} /> Remove Members
                            </button>
                        </div>
                    {/if}
                </div>
            {/if}
        </div>
        <div class="messages-container">
            {#if searchQuery && filteredMessages.length === 0}
                <div class="no-search-results">
                    <p>No messages found matching "{searchQuery}"</p>
                </div>
            {:else}
                {#each (searchQuery ? filteredMessages : messages) as message (message)}
                    <div class="message" class:is-sender={message.isSender}>
                        {#if !message.isSender}
                            <div class="message-sender-picture">
                                <img src={message.senderPicture} alt="">
                            </div>
                        {/if}
                        <div class="message-container">
                            <div class="message-content">
                                <div class="message-text">{message.message}</div>
                                {#if message.isSender && canUnsendMessage(message.createdAt)}
                                    <button
                                        type="button"
                                        class="unsend-btn"
                                        onclick={() => unsendMessage(message.messageId)}
                                        title="Unsend message"
                                    >
                                        <Trash2 size={14} />
                                    </button>
                                {/if}
                            </div>
                            <div class="message-time">{typecastTimestampbbToDate(message.createdAt)}</div>
                        </div>
                    </div>
                {/each}
            {/if}
            <div bind:this={endMessage} class="messages-end"></div>
        </div>
        <div class="message-input-container">
            <div class="message-input-wrapper">
                <textarea
                    class="message-text-area"
                    placeholder="Write a message"
                    rows="1"
                    bind:value={message}
                    onkeydown={handleKeydown}
                    oninput={handleInput}
                ></textarea>
                <button type="button" class="message-send-btn" disabled={message.trim().length <= 0} onclick={async (e: MouseEvent) => {
                    e.stopPropagation();
                    await sendMessageWebsocket();
                }}><Send /></button>
            </div>
        </div>
    </main>    {#if showAddMemberModal}
        <div
            class="modal-overlay"
            role="button"
            tabindex="0"
            onclick={() => showAddMemberModal = false}
            onkeydown={(e) => e.key === "Escape" && (showAddMemberModal = false)}
        >
            <div
                class="modal user-selection-modal"
                role="dialog"
                tabindex="0"
                onclick={(e) => e.stopPropagation()}                onkeydown={(e) => e.stopPropagation()}
            >
                <h3>Add Members to Group</h3>
                <p>Select users to add to the group:</p>
                <div class="user-list">
                    {#each availableUsers as user (user.username)}
                        <div class="user-item">
                            <div class="user-info">
                                <img src={user.profilePicture} alt={user.name} class="user-avatar" />
                                <div class="user-details">
                                    <div class="user-name">{user.name}</div>
                                    <div class="user-username">@{user.username}</div>
                                </div>
                            </div>
                            <button
                                type="button"
                                class="user-action-btn"
                                class:selected={selectedUsersToAdd.has(user.username)}
                                onclick={() => toggleUserSelection(user.username, true)}
                            >
                                {selectedUsersToAdd.has(user.username) ? "Remove" : "Add"}
                            </button>
                        </div>
                    {/each}
                </div>
                <div class="modal-buttons">
                    <button type="button" onclick={() => showAddMemberModal = false}>Cancel</button>
                    <button type="button" onclick={addMembersToGroup} disabled={selectedUsersToAdd.size === 0}>
                        Add Selected ({selectedUsersToAdd.size})
                    </button>
                </div>
            </div>
        </div>
    {/if}    {#if showRemoveMemberModal}
        <div
            class="modal-overlay"
            role="button"
            tabindex="0"
            onclick={() => showRemoveMemberModal = false}
            onkeydown={(e) => e.key === "Escape" && (showRemoveMemberModal = false)}
        >
            <div
                class="modal user-selection-modal"
                role="dialog"
                tabindex="0"
                onclick={(e) => e.stopPropagation()}
                onkeydown={(e) => e.stopPropagation()}
            >
                <h3>Remove Members from Group</h3>
                <p>Select members to remove from the group:</p>
                <div class="user-list">
                    {#each chatroomMembers as user (user.username)}
                        <div class="user-item">
                            <div class="user-info">
                                <img src={user.profilePicture} alt={user.name} class="user-avatar" />
                                <div class="user-details">
                                    <div class="user-name">{user.name}</div>
                                    <div class="user-username">@{user.username}</div>
                                </div>
                            </div>
                            <button
                                type="button"
                                class="user-action-btn remove-btn"
                                class:selected={selectedUsersToRemove.has(user.username)}
                                onclick={() => toggleUserSelection(user.username, false)}
                            >
                                {selectedUsersToRemove.has(user.username) ? "Cancel" : "Remove"}
                            </button>
                        </div>
                    {/each}
                </div>
                <div class="modal-buttons">
                    <button type="button" onclick={() => showRemoveMemberModal = false}>Cancel</button>
                    <button type="button" onclick={removeMembersFromGroup} disabled={selectedUsersToRemove.size === 0} class="remove-confirm-btn">
                        Remove Selected ({selectedUsersToRemove.size})
                    </button>
                </div>
            </div>
        </div>
    {/if}
{:else}
    <main class="no-chatroom-selected">
        <h1>No Chatroom Selected</h1>
    </main>
{/if}

<style>
    .group-options {
        position: relative;
        margin-left: auto;
    }

    .options-btn {
        background: none;
        border: none;
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;
        transition: background-color 0.2s;
        color: var(--contrast-color);
    }

    .options-btn:hover {
        background-color: var(--secondary-color);
    }

    .options-dropdown {
        position: absolute;
        top: 100%;
        right: 0;
        background: var(--primary-color);
        border: 1px solid var(--tertiary-color);
        border-radius: 8px;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
        z-index: 10;
        min-width: 150px;
    }

    .options-dropdown button {
        display: flex;
        align-items: center;
        gap: 8px;
        width: 100%;
        padding: 12px;
        border: none;
        background: none;
        cursor: pointer;
        text-align: left;
        transition: background-color 0.2s;
        color: var(--contrast-color);
    }

    .options-dropdown button:hover {
        background-color: var(--secondary-color);
    }

    .options-dropdown button:first-child {
        border-radius: 8px 8px 0 0;
    }

    .options-dropdown button:last-child {
        border-radius: 0 0 8px 8px;
    }

    .message-content {
        display: flex;
        align-items: center;
        gap: 8px;
        flex-wrap: wrap;
    }

    .message-text {
        flex: 1;
    }

    .unsend-btn {
        background: none;
        border: none;
        cursor: pointer;
        padding: 4px;
        border-radius: 4px;
        color: var(--tertiary-color);
        transition: all 0.2s;
        opacity: 0.7;
    }

    .unsend-btn:hover {
        background-color: rgba(239, 68, 68, 0.1);
        color: var(--red);
        opacity: 1;
    }

    .modal-overlay {
        position: fixed;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(0, 0, 0, 0.5);
        display: flex;
        align-items: center;
        justify-content: center;
        z-index: 1000;
    }

    .modal {
        background: var(--primary-color);
        padding: 24px;
        border-radius: 12px;
        box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
        max-width: 400px;
        width: 90%;
        border: 1px solid var(--tertiary-color);
    }

    .modal h3 {
        margin: 0 0 12px 0;
        font-size: 18px;
        font-weight: 600;
        color: var(--contrast-color);
    }    .modal p {
        margin: 0 0 12px 0;
        color: var(--tertiary-color);
        font-size: 14px;
    }

    .modal-buttons {
        display: flex;
        gap: 12px;
        justify-content: flex-end;
    }

    .modal-buttons button {
        padding: 8px 16px;
        border: 1px solid var(--tertiary-color);
        border-radius: 6px;
        cursor: pointer;
        font-size: 14px;
        transition: all 0.2s;
    }

    .modal-buttons button:first-child {
        background: var(--primary-color);
        color: var(--tertiary-color);
    }

    .modal-buttons button:first-child:hover {
        background: var(--secondary-color);
    }

    .modal-buttons button:last-child {
        background: var(--blue);
        color: var(--primary-color);
        border-color: var(--blue);
    }

    .modal-buttons button:last-child:hover {
        background: var(--blue-hover);
    }

    .modal-buttons button:disabled {
        opacity: 0.5;
        cursor: not-allowed;
    }

    .chatroom-header {
        display: flex;
        align-items: center;
        gap: 12px;
        padding: 16px;
        border-bottom: 1px solid var(--secondary-color);
        position: relative;
    }

    .chatroom-name {
        flex: 1;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }

    .user-selection-modal {
        max-width: 500px;
        max-height: 80vh;
        overflow: hidden;
        display: flex;
        flex-direction: column;
    }

    .user-list {
        max-height: 400px;
        overflow-y: auto;
        border: 1px solid var(--tertiary-color);
        border-radius: 8px;
        margin-bottom: 16px;
    }

    .user-item {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 12px;
        border-bottom: 1px solid var(--secondary-color);
        transition: background-color 0.2s;
    }

    .user-item:last-child {
        border-bottom: none;
    }

    .user-item:hover {
        background-color: var(--secondary-color);
    }

    .user-info {
        display: flex;
        align-items: center;
        gap: 12px;
        flex: 1;
    }

    .user-avatar {
        width: 40px;
        height: 40px;
        border-radius: 50%;
        object-fit: cover;
    }

    .user-details {
        display: flex;
        flex-direction: column;
        gap: 2px;
    }

    .user-name {
        font-weight: 600;
        color: var(--contrast-color);
        font-size: 14px;
    }

    .user-username {
        color: var(--tertiary-color);
        font-size: 12px;
    }

    .user-action-btn {
        padding: 6px 12px;
        border: 1px solid var(--blue);
        border-radius: 6px;
        background: var(--primary-color);
        color: var(--blue);
        font-size: 12px;
        font-weight: 500;
        cursor: pointer;
        transition: all 0.2s;
        min-width: 60px;
    }

    .user-action-btn:hover {
        background: var(--blue);
        color: var(--primary-color);
    }

    .user-action-btn.selected {
        background: var(--blue);
        color: var(--primary-color);
    }

    .user-action-btn.remove-btn {
        border-color: var(--red);
        color: var(--red);
    }

    .user-action-btn.remove-btn:hover,
    .user-action-btn.remove-btn.selected {
        background: var(--red);
        color: var(--primary-color);
    }

    .remove-confirm-btn {
        background: var(--red) !important;
        border-color: var(--red) !important;
        color: var(--primary-color) !important;
    }    .remove-confirm-btn:hover {
        background: #cc0000 !important;
    }

    /* Search functionality styles */
    .search-container {
        display: flex;
        align-items: center;
        gap: 8px;
        margin-left: auto;
        margin-right: 12px;
    }

    .search-toggle {
        background: none;
        border: none;
        cursor: pointer;
        padding: 8px;
        border-radius: 50%;
        transition: background-color 0.2s;
        color: var(--contrast-color);
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .search-toggle:hover {
        background-color: var(--secondary-color);
    }

    .search-input-wrapper {
        position: relative;
        display: flex;
        align-items: center;
    }

    .search-input {
        padding: 8px 12px;
        border: 1px solid var(--tertiary-color);
        border-radius: 20px;
        background: var(--primary-color);
        color: var(--contrast-color);
        font-size: 14px;
        width: 200px;
        outline: none;
        transition: border-color 0.2s;
    }

    .search-input:focus {
        border-color: var(--blue);
    }

    .search-input::placeholder {
        color: var(--tertiary-color);
    }

    .clear-search-btn {
        position: absolute;
        right: 8px;
        background: none;
        border: none;
        cursor: pointer;
        padding: 4px;
        border-radius: 50%;
        color: var(--tertiary-color);
        transition: all 0.2s;
        display: flex;
        align-items: center;
        justify-content: center;
    }

    .clear-search-btn:hover {
        background-color: var(--secondary-color);
        color: var(--contrast-color);
    }

    .no-search-results {
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 40px 20px;
        color: var(--tertiary-color);
        font-style: italic;
    }

    .no-search-results p {
        margin: 0;
        text-align: center;
    }
</style>