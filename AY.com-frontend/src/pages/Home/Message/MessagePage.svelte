<script lang="ts">
  import Chatroom from "./Chatroom.svelte";
  import Chatrooms from "./Chatrooms.svelte";

  const {chatroomId} = $props();
</script>

<main class="message-page-container">
    <Chatrooms />
    <Chatroom {chatroomId} />
</main>