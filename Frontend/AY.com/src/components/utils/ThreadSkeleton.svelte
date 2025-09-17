<script lang="ts">
  export let count: number = 3;
  export let isDarkMode: boolean = false;
</script>

<div class="thread-skeleton-container">
  {#each Array(count) as _, i}
    <div class="thread-skeleton">
      <div class="skeleton-avatar"></div>
      <div class="skeleton-content">
        <div class="skeleton-header">
          <div class="skeleton-name"></div>
          <div class="skeleton-handle"></div>
          <div class="skeleton-time"></div>
        </div>
        <div class="skeleton-text"></div>
        <div class="skeleton-text short"></div>
        {#if Math.random() > 0.5}
          <div class="skeleton-media"></div>
        {/if}
        <div class="skeleton-actions">
          <div class="skeleton-action"></div>
          <div class="skeleton-action"></div>
          <div class="skeleton-action"></div>
          <div class="skeleton-action"></div>
        </div>
      </div>
    </div>
  {/each}
</div>

<style>
  .thread-skeleton-container {
    width: 100%;
  }
  .thread-skeleton {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    animation: pulse 1.5s infinite ease-in-out;
  }
  .skeleton-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background-color: var(--skeleton-color, #e1e8ed);
    margin-right: 12px;
    flex-shrink: 0;
  }
  .skeleton-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .skeleton-header {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .skeleton-name {
    width: 120px;
    height: 16px;
    background-color: var(--skeleton-color, #e1e8ed);
    border-radius: 4px;
  }
  .skeleton-handle {
    width: 80px;
    height: 14px;
    background-color: var(--skeleton-color, #e1e8ed);
    border-radius: 4px;
    opacity: 0.7;
  }
  .skeleton-time {
    width: 60px;
    height: 14px;
    background-color: var(--skeleton-color, #e1e8ed);
    border-radius: 4px;
    opacity: 0.7;
    margin-left: auto;
  }
  .skeleton-text {
    width: 100%;
    height: 14px;
    background-color: var(--skeleton-color, #e1e8ed);
    border-radius: 4px;
  }
  .skeleton-text.short {
    width: 70%;
  }
  .skeleton-media {
    width: 100%;
    height: 200px;
    background-color: var(--skeleton-color, #e1e8ed);
    border-radius: 16px;
    margin: 8px 0;
  }
  .skeleton-actions {
    display: flex;
    justify-content: space-between;
    margin-top: 8px;
    max-width: 80%;
  }
  .skeleton-action {
    width: 32px;
    height: 16px;
    background-color: var(--skeleton-color, #e1e8ed);
    border-radius: 4px;
    opacity: 0.7;
  }
  @keyframes pulse {
    0% {
      opacity: 0.6;
    }
    50% {
      opacity: 1;
    }
    100% {
      opacity: 0.6;
    }
  }
  :global(.dark-mode) .thread-skeleton * {
    --skeleton-color: #2c3640;
  }
</style>
