<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { Chat, User } from "../types/type";

  import Setting from "../assets/Settings.png";
  import NewMessage from "../assets/New_Message.png";
  import Search from "../assets/Search.png";
  import AYLogo from "../assets/Dark_Logo_RemoveBG.png";

  export let chats: Chat[] = [];
  export let selectedChat: Chat | null = null;
  export let isLoading: boolean = false;
  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;

  const dispatch = createEventDispatcher();

  let searchQuery = "";
  let searchResults: Chat[] = [];
  let isSearching = false;

  function handleSearch() {
    if (!searchQuery.trim()) {
      isSearching = false;
      return;
    }

    isSearching = true;
    const query = searchQuery.toLowerCase();

    searchResults = chats.filter(chat => {
      if (chat.name.toLowerCase().includes(query)) return true;

      if (chat.participants && chat.participants.some(p =>
        p.user && (
          p.user.name.toLowerCase().includes(query) ||
          p.user.username.toLowerCase().includes(query)
        )
      )) return true;

      if (chat.last_message && chat.last_message.text.toLowerCase().includes(query)) return true;

      return false;
    });
  }

  function clearSearch() {
    searchQuery = "";
    isSearching = false;
  }

  function selectChat(chat: Chat) {
    dispatch("selectChat", { chat });
  }

  function openNewChat() {
    dispatch("openNewChat");
  }

  function formatDate(dateString: string): string {
    if (!dateString) return "";

    const date = new Date(dateString);
    const now = new Date();
    const diff = now.getTime() - date.getTime();
    const oneDay = 24 * 60 * 60 * 1000;

    if (diff < oneDay) {
      return date.toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
    } else if (diff < 7 * oneDay) {
      return date.toLocaleDateString([], { weekday: "short" });
    } else {
      return date.toLocaleDateString([], { month: "short", day: "numeric" });
    }
  }

  function getChatDisplayName(chat: Chat): string {
    if (chat.is_group) return chat.name;

    if (chat.participants) {
      const currentUser = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
      const otherParticipant = chat.participants.find(p => p.user_id !== currentUser?.id);
      if (otherParticipant && otherParticipant.user) {
        return otherParticipant.user.name;
      }
    }

    return chat.name;
  }

  function getChatAvatar(chat: Chat): string {
    if (chat.is_group) {
      return AYLogo;
    }

    if (chat.participants) {
      const currentUser = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
      const otherParticipant = chat.participants.find(p => p.user_id !== currentUser?.id);
      if (otherParticipant && otherParticipant.user) {
        return otherParticipant.user.profile_picture || AYLogo;
      }
    }

    return AYLogo;
  }

  function isUserVerified(chat: Chat): boolean {
    if (chat.is_group) return false;

    if (chat.participants) {
      const currentUser = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
      const otherParticipant = chat.participants.find(p => p.user_id !== currentUser?.id);
      if (otherParticipant && otherParticipant.user) {
        return otherParticipant.user.is_verified || false;
      }
    }

    return false;
  }

  function getUserHandle(chat: Chat): string {
    if (chat.is_group) return "";

    if (chat.participants) {
      const currentUser = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
      const otherParticipant = chat.participants.find(p => p.user_id !== currentUser?.id);
      if (otherParticipant && otherParticipant.user) {
        return otherParticipant.user.username;
      }
    }

    return "";
  }
</script>

<div class="messages-list-container" class:hidden={isMobile && selectedChat}>
  <div class="messages-header">
    <h1>Messages</h1>
    <div class="header-actions">
      <button class="settings-button">
        <img class="icon-img {isDarkMode ? "dark-theme" : ""}" src={Setting || "/placeholder.svg"} alt="Settings" />
      </button>
      <button class="new-message-button" on:click={openNewChat}>
        <img class="icon-img {isDarkMode ? "dark-theme" : ""}" src={NewMessage || "/placeholder.svg"} alt="New Message" />
      </button>
    </div>
  </div>

  <div class="search-container">
    <div class="search-wrapper">
      <img class="search-icon {isDarkMode ? "dark-theme" : ""}" src={Search || "/placeholder.svg"} alt="Search" />
      <input
        type="text"
        placeholder="Search Direct Messages"
        bind:value={searchQuery}
        on:input={handleSearch}
        class="search-input"
      />
      {#if searchQuery}
        <button class="clear-search" on:click={clearSearch}>×</button>
      {/if}
    </div>
  </div>

  <div class="threads-list">
    {#if isLoading}
      <div class="loading">
        <div class="loading-spinner"></div>
        <p>Loading messages...</p>
      </div>
    {:else if chats.length === 0}
      <div class="empty-state">
        <h2>Welcome to your inbox!</h2>
        <p>Drop a line, share posts and more with private conversations between you and others on X.</p>
        <button class="write-message-button" on:click={openNewChat}>
          Write a message
        </button>
      </div>
    {:else}
      {#each isSearching ? searchResults : chats as chat}
        <div
          class="thread-item {selectedChat?.id === chat.id ? "active" : ""}"
          on:click={() => selectChat(chat)}
        >
          <div class="thread-avatar">
            <img src={getChatAvatar(chat) || AYLogo} alt={getChatDisplayName(chat)} />
            {#if chat.is_group}
              <div class="group-indicator">
                <svg xmlns="http://www.w3.org/2000/svg" width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                  <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"></path>
                  <circle cx="9" cy="7" r="4"></circle>
                  <path d="M23 21v-2a4 4 0 0 0-3-3.87"></path>
                  <path d="M16 3.13a4 4 0 0 1 0 7.75"></path>
                </svg>
              </div>
            {/if}
          </div>
          <div class="thread-content">
            <div class="thread-header">
              <div class="thread-name">
                {getChatDisplayName(chat)}
                {#if !chat.is_group && isUserVerified(chat)}
                  <span class="verified-badge">✓</span>
                {/if}
              </div>
              <div class="thread-time">
                {chat.last_message ? formatDate(chat.last_message.sent_at) : formatDate(chat.created_at)}
              </div>
            </div>
            {#if !chat.is_group}
              <div class="thread-handle">@{getUserHandle(chat)}</div>
            {/if}
            <div class="thread-preview">
              {#if chat.last_message}
                {#if chat.last_message.unsent_at}
                  <i>This message was unsent</i>
                {:else if chat.last_message.media_url}
                  {chat.last_message.text || "Sent an image"}
                {:else}
                  {chat.last_message.text}
                {/if}
              {:else}
                Start a new conversation
              {/if}
            </div>
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
  .messages-list-container {
    width: 388px;
    border-right: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    background-color: #000;
  }

  .messages-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  h1, h2 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .header-actions {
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

  .settings-button, .new-message-button {
    background: none;
    border: none;
    cursor: pointer;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--text-primary);
  }

  .settings-button:hover, .new-message-button:hover {
    background-color: var(--hover-color);
  }

  .search-container {
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .search-wrapper {
    display: flex;
    align-items: center;
    background-color: #202327;
    border-radius: 9999px;
    padding: 10px 16px;
    position: relative;
  }

  .search-icon {
    width: 16px;
    height: 16px;
    color: var(--text-secondary);
    margin-right: 8px;
  }

  .search-input {
    flex: 1;
    border: none;
    background: none;
    font-size: 15px;
    color: var(--text-primary);
    outline: none;
  }

  .search-input::placeholder {
    color: #71767b;
  }

  .clear-search {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 18px;
    cursor: pointer;
    padding: 0;
    width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .threads-list {
    flex: 1;
    overflow-y: auto;
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 0;
    color: var(--text-secondary);
  }

  .loading-spinner {
    width: 30px;
    height: 30px;
    border: 3px solid var(--border-color);
    border-top-color: var(--primary-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 20px;
    text-align: center;
  }

  .empty-state h2 {
    font-size: 24px;
    margin-bottom: 8px;
    color: var(--text-primary);
  }

  .empty-state p {
    font-size: 15px;
    color: var(--text-secondary);
    margin-bottom: 24px;
  }

  .write-message-button {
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

  .write-message-button:hover {
    background-color: #1a8cd8;
  }

  .thread-item {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    transition: background-color 0.2s;
    cursor: pointer;
  }

  .thread-item:hover {
    background-color: rgba(255, 255, 255, 0.03);
  }

  .thread-item.active {
    background-color: rgba(255, 255, 255, 0.05);
  }

  .thread-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
    position: relative;
  }

  .thread-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .group-indicator {
    position: absolute;
    bottom: -2px;
    right: -2px;
    background-color: #1d9bf0;
    color: white;
    border-radius: 50%;
    width: 16px;
    height: 16px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .thread-content {
    flex: 1;
    min-width: 0;
  }

  .thread-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 2px;
  }

  .thread-name {
    font-weight: 700;
    font-size: 15px;
    display: flex;
    align-items: center;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 70%;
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
    flex-shrink: 0;
  }

  .thread-time {
    color: #71767b;
    font-size: 13px;
  }

  .thread-handle {
    color: #71767b;
    font-size: 14px;
    margin-bottom: 2px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .thread-preview {
    color: #71767b;
    font-size: 14px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .hidden {
    display: none;
  }

  @media (max-width: 1024px) {
    .messages-list-container {
      width: 320px;
    }
  }

  @media (max-width: 768px) {
    .messages-list-container {
      width: 100%;
      height: auto;
      max-height: 40vh;
    }
  }

    /* Tablet Responsive */
    @media (max-width: 1024px) {
    .messages-list-container {
      width: 320px;
    }

    .messages-header {
      padding: 10px 14px;
    }

    h1 {
      font-size: 18px;
    }

    .search-container {
      padding: 10px 14px;
    }

    .thread-item {
      padding: 10px 14px;
    }

    .thread-avatar {
      width: 36px;
      height: 36px;
      margin-right: 10px;
    }

    .thread-name {
      font-size: 14px;
      max-width: 65%;
    }

    .thread-time {
      font-size: 12px;
    }

    .thread-handle, .thread-preview {
      font-size: 13px;
    }
  }

  /* Mobile Responsive */
  @media (max-width: 768px) {
    .messages-list-container {
      width: 100%;
      height: 100vh;
      border-right: none;
    }

    .messages-header {
      padding: 12px 16px;
      border-bottom: 1px solid var(--border-color);
      position: sticky;
      top: 0;
      background-color: #000;
      z-index: 10;
    }

    h1 {
      font-size: 20px;
    }

    .search-container {
      padding: 12px 16px;
      top: 61px;
      position: sticky;
      background-color: #000;
      z-index: 9;
    }

    .empty-state {
      padding: 40px 20px;
    }

    .empty-state h2 {
      font-size: 20px;
    }

    .empty-state p {
      font-size: 14px;
      line-height: 1.4;
    }
  }

  @media (max-width: 480px) {
    .messages-header {
      padding: 10px 12px;
    }

    .header-actions {
      gap: 4px;
    }

    .settings-button, .new-message-button {
      width: 30px;
      height: 30px;
    }

    .icon-img {
      width: 18px;
      height: 18px;
    }

    .search-container {
      padding: 8px 12px;
      top: 51px;
    }

    .search-wrapper {
      padding: 8px 12px;
    }

    .thread-item {
      padding: 8px 12px;
    }

    .thread-avatar {
      width: 32px;
      height: 32px;
      margin-right: 8px;
    }

    .thread-name {
      font-size: 13px;
      max-width: 60%;
    }

    .thread-time {
      font-size: 11px;
    }

    .thread-handle, .thread-preview {
      font-size: 12px;
    }

    .empty-state {
      padding: 30px 16px;
    }

    .empty-state h2 {
      font-size: 18px;
    }

    .empty-state p {
      font-size: 13px;
      margin-bottom: 20px;
    }

    .write-message-button {
      padding: 8px 16px;
      font-size: 14px;
    }
  }
</style>