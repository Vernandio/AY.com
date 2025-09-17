<script lang="ts">
  export let textLength: number;
  export let maxChars: number = 200;

  $: charsRemaining = maxChars - textLength;
  $: charPercentage = (textLength / maxChars) * 100;
  $: isNearLimit = charsRemaining <= 20;
  $: isOverLimit = charsRemaining < 0;
</script>

{#if textLength > 0}
  <div class="character-counter" class:near-limit={isNearLimit} class:over-limit={isOverLimit}>
    <svg viewBox="0 0 36 36" class="circular-chart">
      <path
        class="circle-bg"
        d="M18 2.0845
          a 15.9155 15.9155 0 0 1 0 31.831
          a 15.9155 15.9155 0 0 1 0 -31.831"
      />
      <path
        class="circle"
        stroke-dasharray="{Math.min(charPercentage, 100)}, 100"
        d="M18 2.0845
          a 15.9155 15.9155 0 0 1 0 31.831
          a 15.9155 15.9155 0 0 1 0 -31.831"
      />
    </svg>
  </div>
{/if}

<style>
  .character-counter {
    width: 30px;
    height: 30px;
    position: relative;
  }

  .circular-chart {
    width: 100%;
    height: 100%;
  }

  .circle-bg {
    fill: none;
    stroke: #e6e6e6;
    stroke-width: 2.8;
  }

  .circle {
    fill: none;
    stroke: #1d9bf0;
    stroke-width: 2.8;
    stroke-linecap: round;
    transition: stroke-dasharray 0.3s ease;
  }

  .character-counter.near-limit .circle {
    stroke: #ffad1f;
  }

  .character-counter.over-limit .circle {
    stroke: #f4212e;
  }
</style>