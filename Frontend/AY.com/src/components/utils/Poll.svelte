<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import type { Thread } from "../../types/type";

  export let thread: Thread;
  export let userId: string | null = null;

  const dispatch = createEventDispatcher();

  function calculateTimeLeft(expireAt: string): string {
    if (!expireAt) return "";

    const now = new Date();
    const expireTime = new Date(expireAt);
    const utcOffset = 7 * 60;
    const diffInSeconds = Math.floor((expireTime.getTime() - (now.getTime() + (utcOffset * 60 * 1000))) / 1000);

    if (diffInSeconds <= 0) {
      return "Final results";
    }

    const days = Math.floor(diffInSeconds / 86400);
    const hours = Math.floor((diffInSeconds % 86400) / 3600);
    const minutes = Math.floor((diffInSeconds % 3600) / 60);

    if (days > 0) {
      return `${days} day${days > 1 ? "s" : ""} left`;
    } else if (hours > 0) {
      return `${hours} hour${hours > 1 ? "s" : ""} left`;
    } else if (minutes > 0) {
      return `${minutes} minute${minutes > 1 ? "s" : ""} left`;
    } else {
      return `${diffInSeconds} second${diffInSeconds > 1 ? "s" : ""} left`;
    }
  }

  function getTotalVotes(pollResults: any[]): number {
    return pollResults.reduce((total, result) => total + (result.vote_count || 0), 0);
  }

  function handleVote(optionIndex: number) {
    if (!thread.isVoted && calculateTimeLeft(thread.poll.poll_expire_at) !== "Final results") {
      const option = thread.poll.poll_options[optionIndex];
      dispatch("vote", { pollId: thread.poll.id, userId, option, optionIndex });
    }
  }

  let isPollExpired = false;
  let isDisabled = false;

  $: isPollExpired = calculateTimeLeft(thread.poll.poll_expire_at) === "Final results";
  $: isDisabled = thread.isVoted || isPollExpired;
</script>

<div class="poll-container">
  {#if thread.isVoted}
    <div class="poll-meta">
      <span class="poll-time-left">You voted for:&nbsp;</span>
      <span class="poll-time-left">{thread.poll_result[0]?.option}</span>
    </div>
  {/if}

  {#each thread.poll.poll_options as option, index}
    <button
      class="poll-option {isDisabled ? "voted" : ""}"
      on:click={(e) => {
        handleVote(index);
        e.stopPropagation();
      }}
    >
      <div class="poll-option-bar" style="width: {thread.poll_result[index]?.percentage || 0}%"></div>
      <div class="poll-option-content">
        <span class="poll-option-text">{option}</span>
        <span class="poll-option-percentage">{thread.poll_result[index]?.percentage || 0}%</span>
      </div>
    </button>
  {/each}

  <div class="poll-meta">
    <span class="poll-votes">{getTotalVotes(thread.poll_result)} vote{getTotalVotes(thread.poll_result) !== 1 ? "s" : ""}</span>
    <span class="poll-time-left">· {calculateTimeLeft(thread.poll.poll_expire_at)}</span>
  </div>
</div>

<style>
  .poll-container {
    margin-bottom: 12px;
    width: 100%;
  }

  .poll-option {
    position: relative;
    display: block;
    width: 100%;
    text-align: left;
    padding: 10px 12px;
    margin-bottom: 8px;
    border: 1px solid var(--border-color);
    border-radius: 4px;
    background: none;
    color: var(--text-primary);
    cursor: pointer;
    overflow: hidden;
  }

  .poll-option:hover:not(.voted) {
    background-color: var(--hover-color);
  }

  .poll-option-bar {
    position: absolute;
    top: 0;
    left: 0;
    height: 100%;
    background-color: rgba(29, 155, 240, 0.1);
    z-index: 0;
    transition: width 0.3s ease;
  }

  .poll-option-content {
    position: relative;
    display: flex;
    justify-content: space-between;
    z-index: 1;
  }

  .poll-option-text {
    font-weight: 400;
  }

  .poll-option-percentage {
    font-weight: 700;
  }

  .poll-meta {
    display: flex;
    color: var(--text-secondary);
    font-size: 13px;
    margin-top: 4px;
  }

  .poll-votes {
    margin-right: 4px;
  }

  .poll-time-left {
    color: var(--text-secondary);
  }

  .voted {
    cursor: not-allowed;
  }
</style>
