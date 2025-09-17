<script lang="ts">
  export let onClose: () => void;
  export let onSelect: (emoji: string) => void;

  const emojiCategories = [
    {
      name: "Smileys & People",
      emojis: ["😀", "😃", "😄", "😁", "😆", "😅", "😂", "🤣", "😊", "😇", "🙂", "🙃", "😉", "😌", "😍", "🥰", "😘", "😗", "😙", "😚", "😋", "😛", "😝", "😜", "🤪", "🤨", "🧐", "🤓", "😎", "🤩", "🥳", "😏", "😒", "😞", "😔", "😟", "😕", "🙁", "☹️", "😣", "😖", "😫", "😩", "🥺", "😢", "😭", "😤", "😠", "😡", "🤬", "🤯", "😳", "🥵", "🥶", "😱", "😨", "😰", "😥", "😓", "🤗", "🤔", "🤭", "🤫", "🤥", "😶", "😐", "😑", "😬", "🙄", "😯", "😦", "😧", "😮", "😲", "🥱", "😴", "🤤", "😪", "😵", "🤐", "🥴", "🤢", "🤮", "🤧", "😷", "🤒", "🤕", "🤑", "🤠", "👍"]
    }
  ];
</script>

<div class="emoji-picker" on:click|stopPropagation>
  <div class="emoji-picker-header">
    <button class="close-button" on:click={onClose}>✕</button>
  </div>
  {#each emojiCategories as category}
    <div class="emoji-category">
      <h4>{category.name}</h4>
      <div class="emoji-grid">
        {#each category.emojis as emoji}
          <button class="emoji-button" on:click={() => onSelect(emoji)}>
            {emoji}
          </button>
        {/each}
      </div>
    </div>
  {/each}
</div>

<style>
  .emoji-picker {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 90%;
    max-width: 400px;
    max-height: 80vh;
    overflow-y: auto;
    padding: 16px;
  }

  .emoji-picker-header {
    display: flex;
    align-items: center;
    margin-bottom: 16px;
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 18px;
    cursor: pointer;
  }

  .emoji-category h4 {
    margin-bottom: 8px;
    color: var(--text-secondary);
  }

  .emoji-grid {
    display: grid;
    grid-template-columns: repeat(8, 1fr);
    gap: 4px;
    margin-bottom: 16px;
  }

  .emoji-button {
    background: none;
    border: none;
    font-size: 24px;
    padding: 8px;
    cursor: pointer;
    border-radius: 8px;
  }

  .emoji-button:hover {
    background-color: var(--hover-color);
  }
</style>