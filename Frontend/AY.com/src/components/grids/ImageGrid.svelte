<script lang="ts">
  export let images: string[] = [];
  export let isDarkMode: boolean = false;
  export let onImageClick: (index: number) => void;
</script>

{#if images.length > 0}
  <div class="image-grid image-count-{images.length}">
    {#each images as image, index}
      <div
        class="grid-item"
        on:click={(e) => {e.stopPropagation(); onImageClick(index);}}
        on:keydown={(e) => {e.key === "Enter" && e.stopPropagation(); onImageClick(index);}}
        tabindex="0"
        role="button"
        aria-label="View image"
      >
        {#if image.endsWith('.mp4')}
          <video src={image} controls>
            Your browser does not support the video tag.
          </video>
        {:else}
          <img src={image || "/placeholder.svg"} alt="Post Media" />
        {/if}
      </div>
    {/each}
  </div>
{/if}

<style>
  .image-grid {
    display: grid;
    gap: 2px;
    border-radius: 16px;
    overflow: hidden;
    margin-bottom: 12px;
    width: 100%;
  }

  .grid-item {
    position: relative;
    overflow: hidden;
    cursor: pointer;
    width: 100%;
    height: 100%;
  }

  .grid-item img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: transform 0.3s ease;
  }

  .grid-item:hover img {
    transform: scale(1.03);
  }

  .image-count-1 {
    grid-template-columns: 1fr;
    max-height: 510px;
  }

  .image-count-2 {
    grid-template-columns: 1fr 1fr;
    max-height: 280px;
  }

  .image-count-3 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr 1fr;
    max-height: 380px;
  }

  .image-count-3 .grid-item:first-child {
    grid-row: span 2;
    height: 100%;
  }

  .image-count-4 {
    grid-template-columns: 1fr 1fr;
    grid-template-rows: 1fr 1fr;
    max-height: 360px;
  }
</style>