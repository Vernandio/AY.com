<script lang="ts">
  import { onMount } from "svelte";
  import type { Community, User } from "../../types/type";

  import Circular from "../utils/Circular.svelte";
  import EmojiComponent from "../utils/Emoji.svelte";
  import ImagePreview from "../utils/ImagePreview.svelte";
  import ComposeTools from "../utils/ComposeTools.svelte";
  import PollCreation from "../utils/PollCreation.svelte";

  import Schedule from "../../assets/Schedule.png";
  import Placeholder from "../../assets/Profile.png";
  import Globe from "../../assets/Globe_Blue.png";
  import Follow from "../../assets/Follow_Blue.png";
  import Verified from "../../assets/Verified.png";
  import ScheduleModal from "./ScheduleModal.svelte";
  import axios from "axios";

  export let isOpen: boolean = false;
  export let isDarkMode: boolean = false;
  export let onClose: () => void;
  export let onPostCreated: () => void;
  export let isMobile: boolean = false;

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;

  let newPostText = "";
  let showPollModal = false;
  let showEmojiPicker = false;
  let showGifModal = false;
  let showScheduleModal = false;
  let showReplyPermissionMenu = false;

  let imageFile: File[] | null = [];
  let selectedImages: Array<{url: string, description: string}> = [];
  let selectedGif: string | null = null;

  let pollOptions: string[] = ["", ""];
  let pollDays = 1;
  let pollHours = 0;
  let pollMinutes = 0;

  let scheduleDate = new Date();
  let scheduledPostTime: string | null = null;

  type ReplyPermission = "everyone" | "following" | "verified" | "mentioned";
  let replyPermission: ReplyPermission = "everyone";

  const replyPermissionOptions = [
    { value: "everyone", label: "Everyone", icon: Globe },
    { value: "following", label: "Accounts you follow", icon: Follow },
    { value: "verified", label: "Verified accounts", icon: Verified }
  ];

  function getReplyPermissionLabel(): string {
    switch(replyPermission) {
      case "everyone": return "Everyone can reply";
      case "following": return "Accounts you follow can reply";
      case "verified": return "Verified accounts can reply";
      case "mentioned": return "Only mentioned accounts can reply";
      default: return "Everyone can reply";
    }
  }

  const MAX_CHARS = 200;

  function autoResizeTextarea() {
    const textarea = document.querySelector(".modal-textarea");
    if (textarea) {
      textarea.style.height = "auto";
      textarea.style.height = textarea.scrollHeight + "px";
    }
  }

  $: if (newPostText !== undefined) {
    setTimeout(autoResizeTextarea, 0);
  }

  function openImagePicker() {
    const fileInput = document.createElement("input");
    fileInput.type = "file";
    fileInput.multiple = true;
    fileInput.accept = "image/*,video/*,.gif";
    fileInput.onchange = (e) => {
      const files = (e.target as HTMLInputElement).files;
      if (files) {
        for (let i = 0; i < files.length; i++) {
          const file = files[i];
          imageFile = [...imageFile!, file];
          const reader = new FileReader();
          reader.onload = (e) => {
            selectedImages = [...selectedImages, {
              url: e.target?.result as string,
              description: ""
            }];
          };
          reader.readAsDataURL(file);
        }
      }
    };
    fileInput.click();
  }

  function removeImage(index: number) {
    selectedImages = selectedImages.filter((_, i) => i !== index);
    imageFile = imageFile!.filter((_, i) => i !== index);
  }

  function selectGif(gifUrl: string) {
    selectedGif = gifUrl;
    showGifModal = false;
  }

  function openPollModal() {
    showPollModal = !showPollModal;
  }

  function addPollOption() {
    if (pollOptions.length < 4) {
      pollOptions = [...pollOptions, ""];
    }
  }

  function removePoll() {
    showPollModal = false;
    pollOptions = ["", ""];
  }

  function openEmojiPicker() {
    showEmojiPicker = true;
  }

  function closeEmojiPicker() {
    showEmojiPicker = false;
  }

  function selectEmoji(emoji: string) {
    if (newPostText.length + emoji.length <= MAX_CHARS) {
      newPostText += emoji;
    }
    showEmojiPicker = false;
  }

  function openScheduleModal() {
    showScheduleModal = true;
  }

  function closeScheduleModal() {
    showScheduleModal = false;
  }

  function handleScheduleConfirm(date: Date) {
    scheduleDate = date;

    const formattedDate = scheduleDate.toLocaleDateString("en-US", {
      weekday: "short",
      month: "short",
      day: "numeric",
      year: "numeric"
    });

    const formattedTime = scheduleDate.toLocaleTimeString("en-US", {
      hour: "numeric",
      minute: "2-digit",
      hour12: true
    });

    scheduledPostTime = `${formattedDate} ${formattedTime}`;
    showScheduleModal = false;
  }

  function clearSchedule() {
    scheduledPostTime = null;
    showScheduleModal = false;
  }

  function toggleReplyPermissionMenu() {
    showReplyPermissionMenu = !showReplyPermissionMenu;
  }

  function setReplyPermission(permission: ReplyPermission) {
    replyPermission = permission;
    showReplyPermissionMenu = false;
  }

  function getPollExpireAt(days: number, hours: number, minutes: number): string {
    const currentTime = new Date();

    currentTime.setDate(currentTime.getDate() + days);
    currentTime.setHours(currentTime.getHours() + hours);
    currentTime.setMinutes(currentTime.getMinutes() + minutes);

    const localOffset = currentTime.getTimezoneOffset();
    const adjustedTime = new Date(currentTime.getTime() - localOffset * 60000);
    const formattedDate = adjustedTime.toISOString().replace("Z", "+07:00");

    return formattedDate;
  }

  function convertToISODate(scheduledTimeString: string): string {
    const date = new Date(scheduledTimeString);
    const localDate = new Date(date.getTime() - date.getTimezoneOffset() * 60000);
    const formattedDate = localDate.toISOString().replace("Z", "+07:00");

    return formattedDate;
  }

  async function handleSubmit() {
    if (!newPostText.trim() && selectedImages.length === 0 && selectedGif === null && !showPollModal) return;

    const formData = new FormData();

    formData.append("user_id", user!.id);
    formData.append("content", newPostText);
    formData.append("is_advertisement", user ? "false" : "true");
    formData.append("reply_permission", replyPermission);

    if(showPollModal){
      formData.append("thread_type", "poll");
      formData.append("poll_options", JSON.stringify(pollOptions.filter(option => option.trim() !== "")));
      formData.append("poll_expire_at", getPollExpireAt(pollDays, pollHours, pollMinutes));
    }

    if (selectedCommunity) {
      formData.append("community_id", selectedCommunity.id);
    }

    console.log("Selected Category:", selectedCategory);
    if (selectedCategory) {
      formData.append("categories", JSON.stringify(selectedCategory));
    }

    if(scheduledPostTime){
      formData.append("scheduled_post_at", convertToISODate(scheduledPostTime));
    }

    if (imageFile && imageFile.length > 0) {
      imageFile.forEach(file => {
        formData.append("media_urls", file);
      });
    }

    try {
      await axios.post("http://localhost:8080/create-thread", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });

      reset();
      onPostCreated();
      onClose();
    }
    catch (error) {
      console.error("Error creating post:", error);
    }
  }

  function reset() {
    newPostText = "";
    selectedImages = [];
    selectedGif = null;
    showPollModal = false;
    pollOptions = ["", ""];
    pollDays = 1;
    pollHours = 0;
    pollMinutes = 0;
    scheduledPostTime = null;
    replyPermission = "everyone";
    imageFile = [];
  }

  function handleClose() {
    reset();
    onClose();
  }

  function handleOutsideClick(event: MouseEvent) {
    const modalContent = document.querySelector(".modal-content");
    if (modalContent && !modalContent.contains(event.target as Node)) {
      handleClose();
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      handleClose();
    }
  }

  onMount(() => {
    document.addEventListener("keydown", handleKeydown);
    return () => {
      document.removeEventListener("keydown", handleKeydown);
    };
  });

  let userCommunities: Community[] = [];
  let selectedCommunity: Community | null = null;
  let categories: string[] = [""];
  let selectedCategory: string[] = [""];

  onMount(async () => {
    try {
      const response = await axios.get("http://localhost:8080/get-thread-categories");
      const data = response.data;

      if (data.success && Array.isArray(data.categories)) {
        categories = data.categories
          .filter((cat: string) => typeof cat === "string" && cat.trim() !== "")
          .map((cat: string) => cat.trim());
      }
    } catch (error) {
      console.error("Error fetching categories:", error);
    }
  });

  async function fetchUserCommunities() {
    try {
      const response = await axios.get(`http://localhost:8080/get-user-communities/${user?.id}`);
      userCommunities = response.data.communities || [];
    } catch (error) {
      console.error("Error fetching user communities:", error);
      userCommunities = [];
    }
  }

  function addCategory() {
    if (selectedCategory.length < 5) {
      selectedCategory = [...selectedCategory, ""];
    }
  }

  function removeCategory(index: number) {
    selectedCategory = selectedCategory.filter((_, i) => i !== index);
  }
</script>

{#if isOpen}
<div class="modal-overlay" on:click={handleOutsideClick}>
  <div class="modal-content" on:click|stopPropagation>
    <div class="modal-header">
      <button class="close-button" on:click={handleClose}>✕</button>
    </div>

    <div class="modal-body">
      {#if scheduledPostTime}
        <div class="scheduled-time-banner">
          <img src={Schedule || "/placeholder.svg"} alt="Schedule" class="schedule-icon {isDarkMode && "dark-theme"}" />
          <span>{scheduledPostTime}</span>
        </div>
      {/if}

      <div class="compose-content">
        <div class="avatar">
          <img src={user?.profile_picture || Placeholder} alt="User avatar" />
        </div>
        <div class="compose-input">
          <textarea
            bind:value={newPostText}
            placeholder="What's happening?"
            class="modal-textarea"
            rows="3"
            maxlength={MAX_CHARS + 10}
            autofocus
          ></textarea>

          {#if userCommunities.length > 0}
            <div class="community-selector selector">
              <select bind:value={selectedCommunity}>
                <option value={null}>Select a community</option>
                {#each userCommunities as community}
                  <option value={community}>{community.name}</option>
                {/each}
              </select>
            </div>
          {/if}


          {#each selectedCategory as category, index}
            <div class="category-selector selector">
              <select bind:value={selectedCategory[index]} class="form-control">
                <option value="">Select a category</option>
                {#each categories as option}
                  <option value={option}>{option}</option>
                {/each}
              </select>

              {#if index > 0}
                <button class="remove-button" on:click={() => removeCategory(index)}>✕</button>
              {/if}
            </div>
          {/each}

          {#if selectedCategory.length < 5}
            <button class="add-button" on:click={addCategory}>
              + Add Category
            </button>
          {/if}

          {#if selectedImages.length > 0}
            <ImagePreview
              images={selectedImages}
              onRemove={removeImage}
            />
          {/if}

          {#if selectedGif}
            <div class="selected-gif-container">
              <img src={selectedGif || "/placeholder.svg"} alt="Selected GIF" />
              <button class="remove-gif" on:click={() => selectedGif = null}>✕</button>
            </div>
          {/if}

          <button class="reply-permission-btn" on:click={toggleReplyPermissionMenu}>
            <img class="permission-icon" src={replyPermissionOptions.find(opt => opt.value === replyPermission)?.icon || "/placeholder.svg"} alt="Permission" />
            {getReplyPermissionLabel()}
          </button>

          {#if showReplyPermissionMenu}
            <div class="reply-permission-menu">
              <div class="reply-menu-header">
                <h3>Who can reply?</h3>
                <p>Choose who can reply to this post. Anyone mentioned can always reply.</p>
              </div>
              {#each replyPermissionOptions as option}
                <button
                  class="reply-option"
                  class:selected={replyPermission === option.value}
                  on:click={() => setReplyPermission(option.value as ReplyPermission)}
                >
                  <img class="reply-option-icon" src={option.icon || "/placeholder.svg"} alt={option.label} />
                  <span>{option.label}</span>
                  {#if replyPermission === option.value}
                    <span class="check-icon">✓</span>
                  {/if}
                </button>
              {/each}
            </div>
          {/if}
        </div>
      </div>
    </div>

    {#if showPollModal}
      <PollCreation
        {pollOptions}
        {pollDays}
        {pollHours}
        {pollMinutes}
        onRemovePoll={removePoll}
        onAddOption={addPollOption}
        onRemoveOption={(index) => {
          pollOptions = pollOptions.filter((_, i) => i !== index);
        }}
      />
    {/if}

    <div class="modal-footer">
      <ComposeTools
        {isDarkMode}
        onImageClick={openImagePicker}
        onPollClick={openPollModal}
        onScheduleClick={openScheduleModal}
        onEmojiClick={openEmojiPicker}
      />

      <div class="post-button-container">
        <Circular
          textLength={newPostText.length}
        />

        <button
          class="post-button"
          disabled={!newPostText.trim() && selectedImages.length === 0 && selectedGif === null && !showPollModal}
          on:click={handleSubmit}
        >
          {scheduledPostTime ? "Schedule" : "Post"}
        </button>
      </div>
    </div>
  </div>
</div>
{/if}

{#if showEmojiPicker}
  <div class="modal-overlay secondary-modal">
    <EmojiComponent
      onClose={closeEmojiPicker}
      onSelect={emoji => {
        newPostText += emoji;
        autoResizeTextarea();
      }}
    />
  </div>
{/if}


{#if showScheduleModal}
  <ScheduleModal
    {isDarkMode}
    {isMobile}
    initialDate={scheduleDate}
    on:close={closeScheduleModal}
    on:confirm={e => handleScheduleConfirm(e.detail)}
    on:clear={clearSchedule}
  />
{/if}

<style>
.remove-button {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 16px;
  padding: 0 0 0 8px;
  margin-left: 8px;
}

.remove-button:hover {
  color: #ff4d4d;
}

.add-button {
  background: none;
  border: none;
  color: var(--primary-color);
  cursor: pointer;
  font-size: 14px;
  padding: 8px 0;
  margin-top: 8px;
}

.add-button:hover {
  text-decoration: underline;
}

.selector {
  margin-top: 10px;
  flex: 1;
}

.selector select {
  width: 100%;
  padding: 8px 12px;
  border-radius: 16px;
  border: 1px solid var(--border-color);
  background-color: black;
  color: white;
  font-size: 14px;
  cursor: pointer;
}

.selector select:focus {
  outline: none;
  border-color: var(--primary-color);
}

.community-selector select {
  border-color: var(--primary-color);
  background-color: black
}

.scheduled-time-banner {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    color: var(--text-primary);
    font-size: 14px;
  }

  .schedule-icon {
    width: 16px;
    height: 16px;
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.7);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
  }

  .secondary-modal {
    z-index: 1100;
  }

  .modal-content {
    background-color: var(--bg-primary);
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
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 18px;
    cursor: pointer;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
  }

  .close-button:hover {
    background-color: var(--hover-color);
  }

  .modal-body {
    padding: 16px;
    overflow-y: auto;
    flex: 1;
  }

  .modal-footer {
    padding: 12px 16px;
    border-top: 1px solid var(--border-color);
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .dark-theme {
    filter: invert(1);
  }

  .scheduled-time-banner {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 12px;
    color: var(--text-primary);
    font-size: 14px;
  }

  .schedule-icon {
    width: 16px;
    height: 16px;
  }

  .compose-content {
    display: flex;
  }

  .avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
    flex-shrink: 0;
  }

  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .compose-input {
    flex: 1;
  }

  .modal-textarea {
    width: 100%;
    border: none;
    background: none;
    color: var(--text-primary);
    font-size: 20px;
    resize: none;
    outline: none;
    padding: 12px 0;
    overflow: hidden;
    min-height: 120px;
  }

  .selected-gif-container {
    position: relative;
    margin-bottom: 12px;
    border-radius: 16px;
    overflow: hidden;
  }

  .selected-gif-container img {
    width: 100%;
    max-height: 300px;
    object-fit: cover;
  }

  .remove-gif {
    position: absolute;
    top: 8px;
    right: 8px;
    background-color: rgba(0, 0, 0, 0.7);
    color: white;
    border: none;
    border-radius: 50%;
    width: 28px;
    height: 28px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
  }

  .reply-permission-btn {
    display: flex;
    align-items: center;
    gap: 8px;
    background: none;
    border: none;
    color: var(--primary-color);
    padding: 8px 0;
    cursor: pointer;
    font-size: 14px;
    margin-bottom: 12px;
  }

  .permission-icon {
    width: 20px;
    height: 20px;
  }

  .reply-permission-menu {
    position: absolute;
    background-color: var(--bg-primary);
    border-radius: 16px;
    box-shadow: 0 0 10px rgba(0, 0, 0, 0.2);
    width: 300px;
    z-index: 100;
    margin-top: -8px;
    border: 1px solid var(--border-color);
  }

  .reply-menu-header {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .reply-menu-header h3 {
    margin: 0 0 8px 0;
    font-size: 18px;
  }

  .reply-menu-header p {
    margin: 0;
    color: var(--text-secondary);
    font-size: 14px;
  }

  .reply-option {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 16px;
    background: none;
    border: none;
    text-align: left;
    color: var(--text-primary);
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .reply-option:hover {
    background-color: var(--hover-color);
  }

  .reply-option.selected {
    background-color: rgba(29, 155, 240, 0.1);
  }

  .reply-option-icon {
    width: 30px;
    height: 30px;
    margin-right: 12px;
  }

  .check-icon {
    margin-left: auto;
    color: var(--primary-color);
  }

  .post-button-container {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .post-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .post-button:hover:not(:disabled) {
    background-color: #1a8cd8;
  }

  .post-button:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .gif-modal {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 90%;
    max-width: 600px;
    max-height: 80vh;
    overflow-y: auto;
  }

  .gif-modal-header {
    display: flex;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .gif-search {
    flex: 1;
  }

  .gif-search input {
    width: 100%;
    padding: 8px 12px;
    border-radius: 20px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-secondary);
    color: var(--text-primary);
  }

  .gif-categories {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    padding: 16px;
  }

  .gif-category {
    height: 150px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: bold;
    cursor: pointer;
  }

  .gif-category.agree {
    background-color: #1d9bf0;
    grid-column: span 2;
  }

  .gif-category.disagree {
    background-color: #00ba7c;
  }

  .gif-category.funny {
    background-color: #ff7a00;
  }

  @media (max-width: 768px) {
    .modal-content {
      width: 100%;
      height: 100%;
      max-width: none;
      max-height: none;
      border-radius: 0;
    }

    .reply-permission-menu {
      width: 100%;
      position: fixed;
      bottom: 0;
      left: 0;
      right: 0;
      border-radius: 16px 16px 0 0;
    }
  }
</style>