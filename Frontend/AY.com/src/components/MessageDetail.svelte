<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import axios from "axios";
  import type { Chat, User, Message } from "../types/type";

  import Info from "../assets/Info.png";
  import ImageIcon from "../assets/Image_Icon.png";
  import SendIcon from "../assets/Send.png";
  import Back from "../assets/Back.png";

  export let chat: Chat | null = null;
  export let currentUser: User | null = null;
  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;
  export let isTablet: boolean = false;

  const dispatch = createEventDispatcher();

  let messages: Message[] = [];
  let messageText = "";
  let selectedMedia: File | null = null;
  let mediaPreviewUrl = "";
  let isLoading = false;
  let messageTextarea: HTMLTextAreaElement;

  $: if (chat) {
    fetchMessages(chat.id);
  }

  async function fetchMessages(chatId: string) {
    try {
      isLoading = true;
      const response = await axios.get(`http://localhost:8080/get-message/${chatId}`);

      if (response.data.success) {
        let fetchedMessages = response.data.messages || [];

        fetchedMessages = await Promise.all(fetchedMessages.map(async (message: Message) => {
          try {
            const userResponse = await axios.get(`http://localhost:8080/get-user/${message.sender_id}`);
            return {
              ...message,
              sender: userResponse.data.user
            };
          } catch (error) {
            console.error("Error fetching message sender:", error);
            return message;
          }
        }));

        fetchedMessages.sort((a: Message, b: Message) =>
          new Date(a.sent_at).getTime() - new Date(b.sent_at).getTime()
        );

        messages = fetchedMessages;

        setTimeout(() => {
          const messagesContainer = document.querySelector(".messages");
          if (messagesContainer) {
            messagesContainer.scrollTop = messagesContainer.scrollHeight;
          }
        }, 100);
      }
    } catch (error) {
      console.error("Error fetching messages:", error);
    } finally {
      isLoading = false;
    }
  }

  async function sendMessage() {
    if (!chat || !currentUser || (!messageText.trim() && !selectedMedia)) return;

    try {
      const formData = new FormData();
      formData.append("chat_id", chat.id);
      formData.append("sender_id", currentUser.id);
      formData.append("text", messageText);

      if (selectedMedia) {
        formData.append("media", selectedMedia);
      }

      const response = await axios.post("http://localhost:8080/send-message", formData, {
        headers: {
          "Content-Type": "multipart/form-data"
        }
      });

      if (response.data.success) {
        messages = [];
        fetchMessages(chat.id);
      }
    } catch (error) {
      console.error("Error sending message:", error);
    }

    dispatch("sendMessage");

    messageText = "";
    if (messageTextarea) {
      messageTextarea.value = "";
      messageTextarea.style.height = "auto";
    }
    removeSelectedMedia();
  }

  async function unsendMessage(messageId: string) {
    try {
      const response = await axios.patch(`http://localhost:8080/unsend-message/${messageId}`);

      if (response.data.success && chat) {
        await fetchMessages(chat.id);
      }
    } catch (error) {
      console.error("Error unsending message:", error);
    }
    dispatch("sendMessage");
  }

  function formatTime(dateString: string): string {
    if (!dateString) return "";

    const date = new Date(dateString);
    return date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit", hour12: true }).toUpperCase();
  }

  function autoResizeTextarea() {
    if (!messageTextarea) return;

    messageTextarea.style.height = "auto";
    messageTextarea.style.height = Math.min(messageTextarea.scrollHeight, 150) + "px";
  }

  function handleMediaUpload(event: Event) {
    const target = event.target as HTMLInputElement;
    if (!target.files || target.files.length === 0) return;

    const file = target.files[0];
    if (!file.type.startsWith("image/") && !file.type.startsWith("video/")) {
      alert("Please select an image or video file.");
      return;
    }

    if (file.size > 5 * 1024 * 1024) {
      alert("File size should not exceed 5MB.");
      return;
    }

    selectedMedia = file;
    mediaPreviewUrl = URL.createObjectURL(file);
  }

  function removeSelectedMedia() {
    selectedMedia = null;
    mediaPreviewUrl = "";
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key === "Enter" && !event.shiftKey) {
      event.preventDefault();
      sendMessage();
    }
  }

  function openParticipantModal() {
    dispatch("openParticipantModal");
  }

  function goBack() {
    dispatch("selectChat", { chat: null });
  }

  function getChatDisplayName(): string {
    if (!chat) return "";

    if (chat.is_group) return chat.name;

    if (chat.participants) {
      const otherParticipant = chat.participants.find(p => p.user_id !== currentUser?.id);
      if (otherParticipant && otherParticipant.user) {
        return otherParticipant.user.name;
      }
    }

    return chat.name;
  }

  function isUserVerified(): boolean {
    if (!chat) return false;

    if (chat.is_group) return false;

    if (chat.participants) {
      const otherParticipant = chat.participants.find(p => p.user_id !== currentUser?.id);
      if (otherParticipant && otherParticipant.user) {
        return otherParticipant.user.is_verified || false;
      }
    }

    return false;
  }
</script>

{#if chat}
  <div class="message-detail-container">
    <div class="detail-header">
      {#if isMobile}
        <button class="back-button" on:click={goBack}>
          <img class="icon-img {isDarkMode ? "dark-theme" : ""}" src={Back || "/placeholder.svg"} alt="Back" />
        </button>
      {/if}
      <div class="detail-title">
        <h2>{getChatDisplayName()}</h2>
        {#if !chat.is_group && isUserVerified()}
          <span class="verified-badge">✓</span>
        {/if}
      </div>
      <div class="detail-actions">
        <button class="info-button" on:click={openParticipantModal}>
          <img class="icon-img {isDarkMode ? "dark-theme" : ""}" src={Info || "/placeholder.svg"} alt="Info" />
        </button>
      </div>
    </div>

    <div class="messages">
      {#if isLoading}
        <div class="loading">
          <div class="loading-spinner"></div>
          <p>Loading messages...</p>
        </div>
      {:else if messages.length === 0}
        <div class="empty-messages">
          <p>No messages yet. Start a conversation!</p>
        </div>
      {:else}
        <div class="messages-list">
          {#each messages as message}
            {@const isOwnMessage = message.sender_id === currentUser?.id}
            {@const canUnsend = isOwnMessage && !message.unsent_at && ((new Date().getTime() + (7*60*60*1000)) - new Date(message.sent_at).getTime() < 60000)}

            <div class="message-wrapper {isOwnMessage ? "own-message" : ""}">
              {#if !isOwnMessage}
                <div class="message-sender-info">
                  <div class="message-avatar">
                    <img src={message.sender?.profile_picture || "/placeholder.svg?height=30&width=30"} alt={message.sender?.name || "User"} />
                  </div>
                  <div class="message-sender-name">
                    {message.sender?.name || "User"}
                    {#if message.sender?.is_verified}
                      <span class="verified-badge-small">✓</span>
                    {/if}
                  </div>
                </div>
              {/if}

              <div class="message-bubble-container">
                <div class="message-bubble {isOwnMessage ? "own-bubble" : ""} {message.unsent_at ? (isOwnMessage ? "own-unsent" : "unsent") : ""}">
                  {#if message.unsent_at}
                    <i>This message was unsent</i>
                  {:else if message.media_url}
                    <div class="message-media">
                      {#if message.media_url.endsWith('.mp4')}
                        <video src={message.media_url} controls>
                          Your browser does not support the video tag.
                        </video>
                      {:else}
                        <img src={message.media_url || "/placeholder.svg"} alt="Selected" />
                      {/if}
                    </div>
                    {#if message.text}
                      <div class="message-text">{message.text}</div>
                    {/if}
                  {:else}
                    <div class="message-text">{message.text}</div>
                  {/if}
                </div>

                <div class="message-time">
                  {formatTime(message.sent_at)}
                  {#if canUnsend}
                    <button class="unsend-button" on:click={() => unsendMessage(message.id)}>
                      Unsend
                    </button>
                  {/if}
                </div>
              </div>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    <div class="message-input-container">
      <div class="message-input-wrapper">
        <textarea
          class="message-input"
          placeholder="Start a new message"
          bind:this={messageTextarea}
          bind:value={messageText}
          on:input={autoResizeTextarea}
          on:keydown={handleKeyDown}
        ></textarea>

        <div class="message-actions">
          <label for="media-upload" class="media-upload-label">
            <img class="icon-img {isDarkMode && "dark-theme"}" src={ImageIcon || "/placeholder.svg"} alt="Add image" />
            <input
              type="file"
              id="media-upload"
              accept="image/*,video/*"
              style="display: none;"
              on:change={handleMediaUpload}
            />
          </label>
          <button class="send-button" on:click={sendMessage} disabled={!messageText.trim() && !selectedMedia}>
            <img class="icon-img {isDarkMode && "dark-theme"}" src={SendIcon || "/placeholder.svg"} alt="Send" />
          </button>
        </div>
      </div>

      {#if selectedMedia}
        <div class="media-preview">
          {#if selectedMedia.type.includes('video')}
            <video src={mediaPreviewUrl} controls>
              Your browser does not support the video tag.
            </video>
          {:else}
            <img src={mediaPreviewUrl || "/placeholder.svg"} alt="Selected" />
          {/if}
          <button class="remove-media" on:click={removeSelectedMedia}>×</button>
        </div>
      {/if}
    </div>
  </div>
{:else}
  <div class="empty-detail">
    <div class="empty-detail-content">
      <h2>Select a message</h2>
      <p>Choose from your existing conversations, start a new one, or just keep swimming.</p>
      <button class="new-conversation-button" on:click={() => dispatch("openNewChat")}>
        New message
      </button>
    </div>
  </div>
{/if}

<style>
  .message-detail-container {
    flex: 1;
    display: flex;
    flex-direction: column;
    height: 100%;
    background-color: #000;
  }

  .detail-header {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .detail-title {
    display: flex;
    align-items: center;
    flex: 1;
  }

  h2 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .verified-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    background-color: #1d9bf0;
    color: white;
    border-radius: 50%;
    font-size: 10px;
    margin-left: 4px;
  }

  .verified-badge-small {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 12px;
    height: 12px;
    background-color: #1d9bf0;
    color: white;
    border-radius: 50%;
    font-size: 8px;
    margin-left: 2px;
  }

  .detail-actions {
    display: flex;
    gap: 8px;
  }

  .icon-img {
    width: 20px;
    height: 20px;
    color: var(--text-primary);
  }

  .dark-theme {
    filter: invert(1);
  }

  .back-button, .info-button {
    background: none;
    border: none;
    cursor: pointer;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .back-button:hover, .info-button:hover {
    background-color: rgba(255, 255, 255, 0.1);
  }

  .messages {
    flex: 1;
    overflow-y: auto;
    padding: 16px;
    display: flex;
    flex-direction: column;
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 0;
    color: #71767b;
  }

  .loading-spinner {
    width: 30px;
    height: 30px;
    border: 3px solid #2f3336;
    border-top-color: #1d9bf0;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .empty-messages {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 100%;
    color: #71767b;
  }

  .messages-list {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .message-wrapper {
    display: flex;
    flex-direction: column;
    max-width: 80%;
  }

  .message-wrapper.own-message {
    align-self: flex-end;
  }

  .message-sender-info {
    display: flex;
    align-items: center;
    margin-bottom: 4px;
  }

  .message-avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 8px;
  }

  .message-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .message-sender-name {
    font-size: 14px;
    font-weight: 500;
    display: flex;
    align-items: center;
  }

  .message-bubble-container {
    display: flex;
    flex-direction: column;
  }

  .message-bubble {
    background-color: #2f3336;
    border-radius: 18px;
    padding: 12px 16px;
    color: var(--text-primary);
    max-width: 100%;
    word-wrap: break-word;
    font-size: 15px;
  }

  .message-bubble.own-bubble {
    background-color: #1d9bf0;
    color: white;
  }

  .message-bubble.unsent {
    background-color: #2f3336;
    color: #71767b;
    font-style: italic;
  }

  .message-bubble.own-unsent {
    background-color: #1d9bf0;
    color: rgba(255, 255, 255, 0.7);
    font-style: italic;
  }

  .message-media {
    margin-bottom: 8px;
  }

  .message-media img {
    max-width: 100%;
    max-height: 300px;
    border-radius: 12px;
  }

  .message-text {
    font-size: 15px;
    line-height: 1.4;
  }

  .message-time {
    font-size: 12px;
    color: #71767b;
    margin-top: 4px;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .own-message .message-time {
    justify-content: flex-end;
  }

  .unsend-button {
    background: none;
    border: none;
    color: #1d9bf0;
    font-size: 12px;
    cursor: pointer;
    padding: 0;
  }

  .message-input-container {
    padding: 12px 16px;
    border-top: 1px solid var(--border-color);
  }

  .message-input-wrapper {
    display: flex;
    align-items: flex-end;
    background-color: #2f3336;
    border-radius: 20px;
    padding: 8px 12px;
  }

  .message-input {
    flex: 1;
    border: none;
    background: none;
    resize: none;
    font-size: 15px;
    color: var(--text-primary);
    padding: 8px 0;
    outline: none;
    font-family: inherit;
  }

  .message-input::placeholder {
    color: #71767b;
  }

  .message-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .media-upload-label {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    cursor: pointer;
  }

  .media-upload-label:hover {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .send-button {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background-color: #1d9bf0;
    color: white;
    border: none;
    cursor: pointer;
  }

  .send-button:disabled {
    background-color: #1d9bf0;
    opacity: 0.5;
    cursor: not-allowed;
  }

  .media-preview {
    margin-top: 8px;
    position: relative;
    display: inline-block;
  }

  .media-preview img {
    max-height: 100px;
    border-radius: 8px;
  }

  .remove-media {
    position: absolute;
    top: -8px;
    right: -8px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background-color: rgba(0, 0, 0, 0.6);
    color: white;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    font-size: 14px;
  }

  .empty-detail {
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 20px;
    background-color: #000;
  }

  .empty-detail-content {
    max-width: 400px;
  }

  .empty-detail h2 {
    font-size: 28px;
    margin-bottom: 12px;
    color: var(--text-primary);
  }

  .empty-detail p {
    font-size: 15px;
    color: #71767b;
    margin-bottom: 24px;
  }

  .new-conversation-button {
    background-color: #1d9bf0;
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 10px 20px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .new-conversation-button:hover {
    background-color: #1a8cd8;
  }

    /* Tablet Responsive */
    @media (max-width: 1024px) {
    .detail-header {
      padding: 10px 14px;
    }

    h2 {
      font-size: 18px;
    }

    .messages {
      padding: 12px;
    }

    .messages-list {
      gap: 20px;
    }

    .message-wrapper {
      max-width: 85%;
    }

    .message-bubble {
      padding: 10px 14px;
      font-size: 14px;
    }

    .message-input-container {
      padding: 10px 14px;
    }

    .message-input {
      font-size: 14px;
    }

    .empty-detail h2 {
      font-size: 24px;
    }

    .empty-detail p {
      font-size: 14px;
    }
  }

  /* Mobile Responsive */
  @media (max-width: 768px) {
    .message-detail-container {
      height: 100vh;
    }

    .detail-header {
      padding: 12px 16px;
      position: sticky;
      top: 0;
      background-color: #000;
      z-index: 10;
    }

    .back-button {
      margin-right: 8px;
    }

    .messages {
      padding: 12px 16px;
    }

    .messages-list {
      gap: 16px;
    }

    .message-wrapper {
      max-width: 90%;
    }

    .message-avatar {
      width: 28px;
      height: 28px;
      margin-right: 6px;
      flex-shrink: 0;
    }

    .message-sender-name {
      font-size: 13px;
    }

    .message-bubble {
      padding: 8px 12px;
      font-size: 14px;
      border-radius: 16px;
    }

    .message-media img, .message-media video {
      max-height: 200px;
    }

    .message-time {
      font-size: 11px;
    }

    .message-input-container {
      padding: 12px 16px;
      background-color: #000;
    }

    .message-input-wrapper {
      padding: 6px 10px;
    }

    .message-input {
      font-size: 14px;
      padding: 6px 0;
      max-height: 120px;
    }

    .media-upload-label, .send-button {
      width: 32px;
      height: 32px;
    }

    .icon-img {
      width: 18px;
      height: 18px;
    }

    .empty-detail {
      padding: 16px;
    }

    .empty-detail h2 {
      font-size: 22px;
    }

    .empty-detail p {
      font-size: 14px;
      margin-bottom: 20px;
      line-height: 1.4;
    }

    .new-conversation-button {
      padding: 8px 16px;
      font-size: 14px;
    }
  }

  @media (max-width: 480px) {
    .detail-header {
      padding: 8px 12px;
    }

    h2 {
      font-size: 16px;
    }

    .back-button, .info-button {
      width: 30px;
      height: 30px;
    }

    .icon-img {
      width: 16px;
      height: 16px;
    }

    .messages {
      padding: 8px 12px;
    }

    .messages-list {
      gap: 12px;
    }

    .message-wrapper {
      max-width: 95%;
    }

    .message-avatar {
      width: 24px;
      height: 24px;
      margin-right: 4px;
    }

    .message-sender-name {
      font-size: 12px;
    }

    .message-bubble {
      padding: 6px 10px;
      font-size: 13px;
      border-radius: 14px;
    }

    .message-media img, .message-media video {
      max-height: 150px;
    }

    .message-time {
      font-size: 10px;
    }

    .message-input-container {
      padding: 8px 12px;
    }

    .message-input-wrapper {
      padding: 4px 8px;
    }

    .message-input {
      font-size: 13px;
      padding: 4px 0;
    }

    .media-upload-label, .send-button {
      width: 28px;
      height: 28px;
    }

    .media-preview img, .media-preview video {
      max-height: 80px;
    }

    .empty-detail {
      padding: 12px;
    }

    .empty-detail h2 {
      font-size: 18px;
    }

    .empty-detail p {
      font-size: 13px;
      margin-bottom: 16px;
    }

    .new-conversation-button {
      padding: 6px 14px;
      font-size: 13px;
    }

    .loading {
      padding: 20px 0;
    }

    .empty-messages {
      padding: 16px;
      font-size: 14px;
      text-align: center;
    }
  }
</style>