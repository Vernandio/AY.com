<script lang="ts">
  import type { User } from "../../types/type";

  export let isOpen: boolean = false;
  export let user: User | null = null;
  export let isDarkMode: boolean = false;
  export let onClose: () => void;
</script>

{#if isOpen && user}
  <div class="modal-overlay" on:click={onClose}>
    <div class="modal-content" on:click|stopPropagation>
      <button class="close-button" on:click={onClose}>✕</button>
      <div class="image-container">
        <img
          src={user.profile_picture || "/placeholder.svg?height=400&width=400"}
          alt={`${user.name}'s profile picture`}
          class="profile-image"
        />
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.85);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
    backdrop-filter: blur(5px);
  }

  .modal-content {
    position: relative;
    width: 80vw;
    max-width: 600px;
    height: 80vh;
    border-radius: 10px;
    overflow: hidden;
    background-color: transparent;
  }

  .close-button {
    position: absolute;
    top: 12px;
    left: 12px;
    background-color: rgba(0, 0, 0, 0.6);
    color: white;
    border: none;
    border-radius: 50%;
    width: 36px;
    height: 36px;
    font-size: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    z-index: 10;
  }

  .close-button:hover {
    background-color: rgba(0, 0, 0, 0.8);
  }

  .image-container {
    display: flex;
    justify-content: center;
    align-items: center;
    height: 100%;
  }

  .profile-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 50%;
  }

  @media (max-width: 768px) {
    .modal-content {
      width: 90vw;
      height: 90vh;
    }
  }
</style>
