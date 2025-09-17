<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import axios from "axios";
  import type { Chat, User } from "../../types/type";

  import Close from "../../assets/Close.png";

  export let chat: Chat | null = null;
  export let currentUser: User | null = null;
  export let isDarkMode: boolean = false;

  const dispatch = createEventDispatcher();

  let friends: User[] = [];
  const selectedUsers: string[] = [];
  let searchQuery = "";
  let filteredFriends: User[] = [];
  const participants = chat?.participants || [];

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

  function addParticipant(userId: string) {
    dispatch("addParticipant", { userId });
    close();
  }

  function removeParticipant(userId: string) {
    dispatch("removeParticipant", { userId });
    close();
  }

  function close() {
    dispatch("close");
  }
</script>

<div class="modal-overlay">
  <div class="modal-container">
    <div class="modal-header">
      <h2>{chat?.is_group ? "Group participants" : "Chat info"}</h2>
      <button class="close-modal" on:click={close}>
        <img class="icon-img {isDarkMode ? "dark-theme" : ""}" src={Close || "/placeholder.svg"} alt="Close" />
      </button>
    </div>

    <div class="participants-list">
      <h3>Participants</h3>
      {#each participants as participant}
        <div class="participant-item">
          <div class="user-avatar">
            <img src={participant.user?.profile_picture || "/placeholder.svg"} alt={participant.user?.name} />
          </div>
          <div class="user-info">
            <div class="user-name">
              {participant.user?.name}
              {#if participant.user?.is_verified}
                <span class="verified-badge">✓</span>
              {/if}
            </div>
            <div class="user-handle">@{participant.user?.username}</div>
          </div>
          {#if chat?.is_group && participant.user_id !== currentUser?.id}
            <button class="remove-participant-button" on:click={() => removeParticipant(participant.user_id)}>
              Remove
            </button>
          {/if}
        </div>
      {/each}
    </div>

    {#if chat?.is_group}
      <div class="add-participant-section">
        <h3>Add participants</h3>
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

        <div class="users-list">
          {#each filteredFriends.filter(u => {
            // Filter out current user and users already in the chat
            if (u.id === currentUser?.id) return false;
            if (participants.some(p => p.user_id === u.id)) return false;
            return true;
          }) as user}
            <div class="user-item" on:click={() => addParticipant(user.id)}>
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
              <button class="add-user-button">Add</button>
            </div>
          {/each}
        </div>
      </div>
    {/if}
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

  h2, h3 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  h3 {
    font-size: 16px;
    margin-bottom: 12px;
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

  .participants-list, .add-participant-section {
    padding: 16px;
    border-bottom: 1px solid #2f3336;
  }

  .participant-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid #2f3336;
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

  .search-users {
    margin-bottom: 16px;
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

  .users-list {
    max-height: 300px;
    overflow-y: auto;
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

  .add-user-button, .remove-participant-button {
    background-color: #1d9bf0;
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 6px 12px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    margin-left: 8px;
  }

  .remove-participant-button {
    background-color: #e0245e;
  }

  .add-user-button:hover {
    background-color: #1a8cd8;
  }

  .remove-participant-button:hover {
    background-color: #c9184a;
  }
</style>