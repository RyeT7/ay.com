<script lang="ts">
    import { onMount } from "svelte";
    import { getAccessToken } from "../../../lib/Middleware";
    import type { ChatroomHistory, Message } from "../../../lib/interface";
    import { typecastTimestampbbToDate } from "../../../lib/action";
    import { Send } from "lucide-svelte";

    const {chatroomId} = $props();

    let history: ChatroomHistory | null = $state(null);
    let messages: Message[] = $state([]);
    let message: string = $state("");
    let websocket: WebSocket | null = $state(null);

    const fetchChatroom = async () => {
        if(!chatroomId){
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

        if(response.ok){
            const data = await response.json();
            history = data.data;
            messages = [...messages, ...data.data.messages.filter((n: Message) => !messages.some((o) => o.messageId === n.messageId))];
        }
    };    const sendMessage = async () => {
        if(!chatroomId || !history || !message.trim()) {
            return;
        }

        const messageToSend = message.trim();
        message = ""; // Clear the input immediately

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
    };    const sendMessageWebsocket = async () => {
        if(!websocket){
            return;
        }

        await sendMessage();
    };    const handleKeydown = (e: KeyboardEvent) => {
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

    let endMessage: HTMLElement | null = $state(null);
    const scrollToBottom = () => {
        endMessage?.scrollIntoView({
            behavior: "instant",
        });
    };

    onMount(async() => {
        await fetchChatroom();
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
        </div>
        <div class="messages-container">
            {#each messages as message (message)}
                <div class="message" class:is-sender={message.isSender}>
                    {#if !message.isSender}
                        <div class="message-sender-picture">
                            <img src={message.senderPicture} alt="">
                        </div>
                    {/if}
                    <div class="message-container">
                        <div class="message-text">{message.message}</div>
                        <div class="message-time">{typecastTimestampbbToDate(message.createdAt)}</div>
                    </div>
                </div>
            {/each}
            <div bind:this={endMessage} class="messages-end"></div>
        </div>        <div class="message-input-container">
            <div class="message-input-wrapper">                <textarea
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
    </main>
{:else}
    <main class="no-chatroom-selected">
        <h1>No Chatroom Selected</h1>
    </main>
{/if}