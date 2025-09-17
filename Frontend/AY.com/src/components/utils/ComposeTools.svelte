<script lang="ts">
  import Image from "../../assets/Image_Icon.png";
  import GIF from "../../assets/GIF.png";
  import Poll from "../../assets/Polling.png";
  import Emoji from "../../assets/Emoji.png";
  import Schedule from "../../assets/Schedule.png";

  export let isDarkMode: boolean;

  export let onImageClick: () => void;
  export let onPollClick: () => void;
  export let onEmojiClick: () => void;
  export let onScheduleClick: () => void;
</script>

<div class="compose-tools">
    <button class="tool-base" on:click={onImageClick}>
        <img class="tool-button {isDarkMode && "dark-theme"}" src={Image || "/placeholder.svg"} alt="Add image" style="width: 20px; height: 20px; margin-top: 2px;" />
    </button>
    <button class="tool-base" on:click={onPollClick}>
      <img class="tool-button {isDarkMode && "dark-theme"}" src={Poll || "/placeholder.svg"} alt="Add poll" style="width: 27px; height: 27px; margin-top: 1px;" />
    </button>
    <button class="tool-base" on:click={onEmojiClick}>
        <img class="tool-button {isDarkMode && "dark-theme"}" src={Emoji || "/placeholder.svg"} alt="Add emoji" style="width: 22px; height: 22px; margin-top: 3px;" />
    </button>
    <button class="tool-base" on:click={onScheduleClick}>
        <img class="tool-button {isDarkMode && "dark-theme"}" src={Schedule || "/placeholder.svg"} alt="Schedule post" style="width: 24.5px; height: 24.5px; margin-top: 2.5px;" />
    </button>
</div>

<style>
  .compose-tools {
    display: flex;
    gap: 8px;
  }

  .tool-button {
    background-color: transparent;
    border: 2px solid transparent;
    transition: all 0.3s ease;
    cursor: pointer;
  }

  .tool-button:hover {
    transition: all 0.3s ease;
    transform: scale(1.2);
  }

  .tool-base {
    background-color: transparent;
    border: none;
    padding: 8px;
    border-radius: 50%;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;
  }

  .tool-base:hover {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .dark-theme {
    filter: invert(1);
  }
</style>