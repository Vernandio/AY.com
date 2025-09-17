<script lang="ts">
  export let images: Array<{url: string, description: string}>;
  export let onRemove: (index: number) => void;
  console.log(images);
</script>

<div class="image-preview-grid" class:single-image={images.length === 1}>
  {#each images as image, index}
    <div class="image-preview-container">
        {#if image.url.includes('data:video')}
          <video src={image.url} controls>
            Your browser does not support the video tag.
          </video>
        {:else}
          <img src={image.url || "/placeholder.svg"} alt="Selected" />
        {/if}
        <!-- <img src={image.url || "/placeholder.svg"} alt="Selected" /> -->
        <div class="image-preview-overlay">
            <button class="remove-image-btn" on:click={() => onRemove(index)}>✕</button>
        </div>
    </div>
  {/each}
</div>

<style>
  .image-preview-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    grid-gap: 8px;
    margin-bottom: 12px;
    border-radius: 16px;
    overflow: hidden;
  }

  .image-preview-grid.single-image {
    grid-template-columns: 1fr;
  }

  .image-preview-container {
    position: relative;
    padding-bottom: 100%;
    height: 0;
    overflow: hidden;
    border-radius: 8px;
  }

  .image-preview-container img {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .image-preview-overlay {
    position: absolute;
    top: 8px;
    right: 8px;
    display: flex;
    gap: 8px;
  }

  .remove-image-btn {
    background-color: rgba(0, 0, 0, 0.7);
    color: white;
    border: none;
    border-radius: 9999px;
    width: 28px;
    height: 28px;
    padding: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }
</style>