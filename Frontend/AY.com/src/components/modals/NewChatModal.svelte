<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import axios from "axios";
  import type { User } from "../../types/type";

  import Close from "../../assets/Close.png";

  export let currentUser: User | null = null;
  export let isDarkMode: boolean = false;

  const dispatch = createEventDispatcher();

  let friends: User[] = [];
  let selectedUsers: string[] = [];
  let searchQuery = "";
  let filteredFriends: User[] = [];
  let groupNameInput = "";
  let showGroupNameInput = false;

  onMount(async () => {
    await fetchFriends();
  });

  async function fetchFriends() {
    try {
      if (!currentUser) return;

      const response = await axios.get(`http://localhost:8080/get-friends/${currentUser.id}`);

      if (response.data.success) {
        friends = response.data.friends || [];
        filteredFriends = [...friends];
      }
    } catch (error) {
      console.error("Error fetching friends:", error);
      friends = [];
      filteredFriends = [];
    }
  }

  function filterFriends() {
    if (!searchQuery.trim()) {
      filteredFriends = [...friends];
      return;
    }

    const query = searchQuery.toLowerCase();
    filteredFriends = friends.filter(friend =>
      friend.name.toLowerCase().includes(query) ||
      friend.username.toLowerCase().includes(query)
    );
  }

  function toggleUserSelection(userId: string) {
    const index = selectedUsers.indexOf(userId);
    if (index === -1) {
      selectedUsers = [...selectedUsers, userId];
      // If more than 1 user is selected (excluding current user), show group name input
      if (selectedUsers.length > 1) {
        showGroupNameInput = true;
      }
    } else {
      selectedUsers = selectedUsers.filter(id => id !== userId);
      // If only 1 or 0 users are selected, hide group name input
      if (selectedUsers.length <= 1) {
        showGroupNameInput = false;
      }
    }
  }

  function createChat() {
    if (selectedUsers.length === 0) return;

    // Make sure current user is included
    if (currentUser && !selectedUsers.includes(currentUser.id)) {
      selectedUsers.push(currentUser.id);
    }

    const isGroup = selectedUsers.length > 2; // More than 2 users (including current user)
    const name = isGroup ? groupNameInput : "";

    dispatch("createChat", {
      users: selectedUsers,
      name: name,
      isGroup: isGroup
    });
  }

  function close() {
    dispatch("close");
  }
</script>

<div class="modal-overlay">
  <div class="modal-container">
    <div class="modal-header">
      <h2>New message</h2>
      <button class="close-modal" on:click={close}>
        <img class="icon-img {isDarkMode ? "dark-theme" : ""}" src={Close || "/placeholder.svg"} alt="Close" />
      </button>
    </div>

    {#if showGroupNameInput}
      <div class="group-name-input">
        <input
          type="text"
          placeholder="Group name"
          bind:value={groupNameInput}
          class="input-field"
        />
      </div>
    {/if}

    <div class="search-users">
      <div class="search-wrapper">
        <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="search-icon">
          <circle cx="11" cy="11" r="8" />
          <path d="m21 21-4.3-4.3" />
        </svg>
        <input
          type="text"
          placeholder="Search people"
          class="search-input"
          bind:value={searchQuery}
          on:input={filterFriends}
        />
      </div>
    </div>

    {#if selectedUsers.length > 0}
      <div class="selected-users">
        <div class="selected-count">
          {selectedUsers.length} {selectedUsers.length === 1 ? "user" : "users"} selected
        </div>
        <div class="selected-list">
          {#each selectedUsers as userId}
            {@const user = friends.find(u => u.id === userId)}
            {#if user}
              <div class="selected-user">
                <img src={user.profile_picture || "/placeholder.svg"} alt={user.name} />
                <span>{user.name}</span>
                <button class="remove-user" on:click={() => toggleUserSelection(userId)}>×</button>
              </div>
            {/if}
          {/each}
        </div>
      </div>
    {/if}

    <div class="users-list">
      {#each filteredFriends.filter(u => u.id !== currentUser?.id) as user}
        <div
          class="user-item {selectedUsers.includes(user.id) ? "selected" : ""}"
          on:click={() => toggleUserSelection(user.id)}
        >
          <div class="user-avatar">
            <img src={user.profile_picture || "/placeholder.svg"} alt={user.name} />
          </div>
          <div class="user-info">
            <div class="user-name">
              {user.name}
              {#if user.is_verified}
                <span class="verified-badge">✓</span>
              {/if}
            </div>
            <div class="user-handle">@{user.username}</div>
          </div>
          {#if selectedUsers.includes(user.id)}
            <div class="check-mark">✓</div>
          {/if}
        </div>
      {/each}
    </div>

    <div class="modal-footer">
      <button
        class="start-chat-button"
        on:click={createChat}
        disabled={selectedUsers.length === 0 || (showGroupNameInput && !groupNameInput.trim())}
      >
        Start chat
      </button>
    </div>
  </div>
</div>

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
  }

  .modal-container {
    background-color: #000;
    border-radius: 16px;
    width: 90%;
    max-width: 600px;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    border-bottom: 1px solid #2f3336;
  }

  h2 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .icon-img {
    width: 20px;
    height: 20px;
    color: var(--text-primary);
  }

  .dark-theme {
    filter: invert(1);
  }

  .close-modal {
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

  .close-modal:hover {
    background-color: rgba(255, 255, 255, 0.1);
  }

  .group-name-input {
    padding: 16px;
    border-bottom: 1px solid #2f3336;
  }

  .input-field {
    width: 100%;
    padding: 12px;
    border-radius: 8px;
    border: 1px solid #2f3336;
    background-color: #202327;
    color: var(--text-primary);
    font-size: 15px;
  }

  .input-field:focus {
    width: 100%;
    outline: none;
    border-color: #1d9bf0;
  }

  .search-users {
    padding: 16px;
    border-bottom: 1px solid #2f3336;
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
    color: #71767b;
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

  .selected-users {
    padding: 0 16px;
    border-bottom: 1px solid #2f3336;
  }

  .selected-count {
    padding: 8px 0;
    color: #71767b;
    font-size: 14px;
  }

  .selected-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    padding-bottom: 16px;
  }

  .selected-user {
    display: flex;
    align-items: center;
    background-color: #202327;
    border-radius: 9999px;
    padding: 4px 8px 4px 4px;
  }

  .selected-user img {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    margin-right: 4px;
  }

  .remove-user {
    background: none;
    border: none;
    color: #71767b;
    font-size: 16px;
    cursor: pointer;
    margin-left: 4px;
  }

  .users-list {
    flex: 1;
    overflow-y: auto;
    padding: 0 16px;
    max-height: 300px;
  }

  .user-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid #2f3336;
    cursor: pointer;
  }

  .user-item:hover {
    background-color: rgba(255, 255, 255, 0.03);
  }

  .user-item.selected {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .user-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-info {
    flex: 1;
  }

  .user-name {
    font-weight: 700;
    font-size: 15px;
    display: flex;
    align-items: center;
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

  .user-handle {
    color: #71767b;
    font-size: 14px;
  }

  .check-mark {
    width: 24px;
    height: 24px;
    border-radius: 50%;
    background-color: #1d9bf0;
    color: white;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-left: 8px;
  }

  .modal-footer {
    display: flex;
    justify-content: flex-end;
    align-items: center;
    padding: 16px;
    border-top: 1px solid #2f3336;
  }

  .start-chat-button {
    background-color: #1d9bf0;
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
  }

  .start-chat-button:disabled {
    background-color: #202327;
    color: #71767b;
    cursor: not-allowed;
  }

  .start-chat-button:not(:disabled):hover {
    background-color: #1a8cd8;
  }
</style>