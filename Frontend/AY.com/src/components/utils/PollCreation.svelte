<script lang="ts">
  export let pollOptions: string[];
  export let pollDays: number;
  export let pollHours: number;
  export let pollMinutes: number;
  export let onAddOption: () => void;
  export let onRemoveOption: (index: number) => void;
  export let onRemovePoll: () => void;
</script>

<div class="poll-modal">
  <div class="poll-header">
    <h3>Ask a question</h3>
  </div>
  <div class="poll-options">
    {#each pollOptions as option, index}
      <div class="poll-option-input">
        <input
          type="text"
          placeholder={`Choice ${index + 1}`}
          bind:value={pollOptions[index]}
          maxlength="25"
        />
        <span class="character-count">{option.length} / 25</span>
        {#if pollOptions.length > 2}
          <button
            class="remove-option-btn"
            on:click={() => onRemoveOption(index)}
            aria-label="Remove option"
          >
            ✕
          </button>
        {/if}
      </div>
    {/each}
    {#if pollOptions.length < 4}
      <button class="add-option" on:click={onAddOption}>+</button>
    {/if}
  </div>
  <div class="poll-duration">
    <h4>Poll length</h4>
    <div class="duration-selectors">
      <div class="duration-selector">
        <select bind:value={pollDays}>
          {#each Array(8) as _, i}
            <option value={i}>{i}</option>
          {/each}
        </select>
        <span>Days</span>
      </div>
      <div class="duration-selector">
        <select bind:value={pollHours}>
          {#each Array(24) as _, i}
            <option value={i}>{i}</option>
          {/each}
        </select>
        <span>Hours</span>
      </div>
      <div class="duration-selector">
        <select bind:value={pollMinutes}>
          {#each Array(60) as _, i}
            <option value={i}>{i}</option>
          {/each}
        </select>
        <span>Minutes</span>
      </div>
    </div>
  </div>
  <button class="remove-poll" on:click={onRemovePoll}>Remove poll</button>
</div>

<style>
  .poll-modal {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 100%;
    padding: 16px;
    margin-bottom: 16px;
    border: 1px solid var(--border-color);
  }

  .poll-header h3 {
    margin-bottom: 16px;
    color: var(--text-primary);
  }

  .poll-options {
    margin-bottom: 16px;
  }

  .poll-option-input {
    position: relative;
    margin-bottom: 12px;
  }

  .poll-option-input input {
    width: 100%;
    padding: 10px 12px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: none;
    color: var(--text-primary);
    padding-right: 70px;
  }

  .character-count {
    position: absolute;
    right: 40px;
    top: 52%;
    transform: translateY(-50%);
    color: var(--text-secondary);
    font-size: 12px;
  }

  .remove-option-btn {
    position: absolute;
    right: 8px;
    top: 50%;
    transform: translateY(-50%);
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 16px;
    cursor: pointer;
    width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
  }

  .remove-option-btn:hover {
    background-color: rgba(244, 33, 46, 0.1);
    color: #f4212e;
  }

  .add-option {
    width: 100%;
    padding: 10px;
    background: none;
    border: 1px dashed var(--border-color);
    border-radius: 4px;
    color: var(--primary-color);
    cursor: pointer;
    font-size: 18px;
  }

  .poll-duration h4 {
    margin-bottom: 12px;
    color: var(--text-primary);
  }

  .duration-selectors {
    display: flex;
    gap: 12px;
    margin-bottom: 16px;
  }

  .duration-selector {
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .duration-selector select {
    padding: 10px;
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 4px;
    color: var(--text-primary);
    margin-bottom: 4px;
  }

  .duration-selector span {
    color: var(--text-secondary);
    font-size: 12px;
  }

  .remove-poll {
    color: #f4212e;
    background: none;
    border: none;
    padding: 8px 0;
    cursor: pointer;
    font-weight: 500;
  }

  @media (max-width: 768px) {
    .duration-selectors {
      flex-direction: column;
    }
  }
</style>