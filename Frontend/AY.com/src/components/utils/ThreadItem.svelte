<script lang="ts">
  import type { Thread, User } from "../../types/type";
  import ImageGrid from "../grids/ImageGrid.svelte";
  import Poll from "./Poll.svelte";
  import { createEventDispatcher } from "svelte";
  import { onMount } from "svelte";

  import Unfollow from "../../assets/Unfollow.png";
  import Block from "../../assets/Block.png";
  import Follow from "../../assets/Follow.png";
  import Delete from "../../assets/Delete.png";
  import Pin from "../../assets/Pin.png";
  import Verified from "../../assets/Verified.png";
  import Comment from "../../assets/Comment.png";
  import Repost from "../../assets/Repost.png";
  import Like from "../../assets/Like.png";
  import Bookmark from "../../assets/Bookmark.png";
  import Share from "../../assets/Share.png";
  import RepostActive from "../../assets/Repost_Active.png";
  import LikeActive from "../../assets/Like_Active.png";
  import BookmarkActive from "../../assets/Bookmark_Activate.png";
  import Placeholder from "../../assets/Profile.png";
  import ReportPic from "../../assets/report.png";
  import axios from "axios";

  export let item: Thread;
  export let isDarkMode: boolean;
  export let user: User | null;
  export let isReply: boolean = false;

  export let navigateToThread: (id: string) => void;
  export let openImageModal: (thread: Thread, index: number) => void;
  export let toggleLike: (thread: Thread) => void;
  export let toggleRepost: (thread: Thread) => void;
  export let toggleBookmark: (thread: Thread) => void;
  export let handleVote: (thread: Thread, optionIndex: number) => void;
  export let formatDate: (date: string) => string;

  const containerClass = "post";
  const avatarClass = "post-avatar";
  const contentClass = "post-content";
  const headerClass = "post-header";
  const authorClass = "post-author";
  const handleClass = "post-handle";
  const timeClass = "post-time";
  const textClass = "post-text";
  const actionsClass = "post-actions";

  let showMoreOptions = false;
  let isSmallScreen = false;
  let isFollow = false;
  let isBlock = false;

  let isAuthor: boolean;
  let displayUsername: string;
  let displayDate: string;

  onMount(() => {
    checkScreenSize();
    window.addEventListener("resize", checkScreenSize);

    return () => {
      window.removeEventListener("resize", checkScreenSize);
    };
  });

  function checkScreenSize() {
    isSmallScreen = window.innerWidth < 500;
  }

  function toggleMoreOptions(e: MouseEvent) {
    e.stopPropagation();
    showMoreOptions = !showMoreOptions;
  }

  function handleClickOutside(e: MouseEvent) {
    if (showMoreOptions && !e.target) return;

    const target = e.target as HTMLElement;
    if (showMoreOptions && !target.closest(".more-options-modal") && !target.closest(".post-more")) {
      showMoreOptions = false;
    }
  }

  const dispatch = createEventDispatcher();

  async function deleteThread(e: MouseEvent) {
    e.stopPropagation();
    if (confirm("Are you sure you want to delete this post?")) {
      const response = await axios.delete(`http://localhost:8080/delete-thread/${item.id}`);
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
      }else{
        alert("Failed to delete the post. Please try again later.");
      }
    }
    showMoreOptions = false;
  }

  async function unpinThread(e: MouseEvent) {
    e.stopPropagation();
      const response = await axios.patch(`http://localhost:8080/unpin-thread/${item.id}`);
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
      }else{
        alert("Failed to pin the post. Please try again later.");
      }
    showMoreOptions = false;
  }

  async function pinThread(e: MouseEvent) {
    e.stopPropagation();
      const response = await axios.patch(`http://localhost:8080/pin-thread/${item.id}`);
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
      }else{
        alert("Failed to pin the post. Please try again later.");
      }
    showMoreOptions = false;
  }

  async function checkFollow() {
    const response = await axios.get(`http://localhost:8080/check-follow/${user?.id}/${item.user.id}`);
    if(response.data.success){
      isFollow = true;
    }else{
      isFollow = false;
    }
  }

  async function sendFollowNotification(thread: Thread, type: string) {
    let content: string = "";
    if(type == "follow"){
      content = `${user?.username} has ${type}ed you`;
    }
    try {
      const response = await axios.post("http://localhost:8080/send-notification", {
        user_id: thread.user.id,
        content: content,
        type: type,
        item_id: `${user?.id}`
      });

      console.log("Notification sent successfully:", response.data);
    } catch (error) {
      console.error("Error sending follow notification:", error);
    }
  }

  async function follow(e: MouseEvent) {
    e.stopPropagation();
    const requestBody = {
      follower_id: user?.id,
      followed_id: item.user.id
    };
    console.log("BODY:", requestBody);
    await axios.post("http://localhost:8080/follow", requestBody)
    .then((response) => {
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
        sendFollowNotification(item, "follow");
      }
    })
    .catch((error) => {
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
    });
    showMoreOptions = false;
  }

  async function unfollow(e: MouseEvent) {
    e.stopPropagation();
      const response = await axios.delete(`http://localhost:8080/unfollow/${user?.id}/${item.user.id}`);
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
      }
    showMoreOptions = false;
  }

  async function checkBlock() {
    const response = await axios.get(`http://localhost:8080/check-block/${user?.id}/${item.user.id}`);
    if(response.data.success){
      isBlock = true;
    }else{
      isBlock = false;
    }
  }

  async function block(e: MouseEvent) {
    e.stopPropagation();
    const requestBody = {
      user_id: user?.id,
      blocked_id: item.user.id
    };
    await axios.post("http://localhost:8080/block", requestBody)
    .then((response) => {
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
      }
    })
    .catch((error) => {
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
    });
    showMoreOptions = false;
  }

  async function unblock(e: MouseEvent) {
    e.stopPropagation();
      const response = await axios.delete(`http://localhost:8080/unblock/${user?.id}/${item.user.id}`);
      if(response.data.success){
        dispatch("deleteThread", { threadId: item.id });
      }
    showMoreOptions = false;
  }

  async function report(e: MouseEvent) {
    if (!reportReason.trim()) {
      alert("Please provide a reason for reporting this user.");
      return;
    }

    isSubmittingReport = true;

    try {
      const response = await axios.post(`http://localhost:8080/create-report-request`, {
        reporter_id: user?.id,
        reported_id: item.user.id,
        reason: reportReason.trim(),
      });
      
      if(response.data.success){
        alert("Report submitted successfully. Thank you for helping keep our community safe.");
        closeReportModal();
      } else {
        alert("Failed to submit report. Please try again later.");
      }
    } catch (error) {
      console.error("Error submitting report:", error);
      alert("Failed to submit report. Please try again later.");
    } finally {
      isSubmittingReport = false;
    }
  }

  $: isAuthor = user && item.user && user.id === item.user.id;

  $: displayUsername = isSmallScreen && item.user?.username?.length > 10
    ? item.user.username.substring(0, 8) + "..."
    : item.user?.username;

  $: displayDate = formatDate(item.created_at);

  let currentPath: string;
  let profile: boolean;

  onMount(() => {
    currentPath = window.location.pathname;
    checkFollow();
    checkBlock();
    if(currentPath.includes("/profile")) {
      profile = true;
    } else {
      profile = false;
    }
  });

  function navigateToProfile(e: MouseEvent) {
    e.stopPropagation();
    if (item.user && item.user.id) {
      window.location.href = `/profile/${item.user.id}`;
    }
  }

  async function parseRichText(text: string) {
    if (!text) return "";

    const words = text.split(" ");
    const richTextPromises = words.map(async (word) => {
      if (word.startsWith("@")) {
        const username = word.substring(1);
        try {
          const response = await axios.get(`http://localhost:8080/get-user-username/${username}`);
          if (response.data.success && response.data.user) {
            return `<span class="mention" style="color: #1d9bf0; cursor: pointer;" onmouseover="this.style.textDecoration='underline';" onmouseout="this.style.textDecoration='none';" data-user-id="${response.data.user.id}">${word}</span>`;
          }
        } catch (error) {
          console.error("Error checking username:", error);
        }
        return word;
      }
      else if (word.startsWith("#")) {
        const tag = word.substring(1);
        return `<span class="hashtag" style="color: #1d9bf0; cursor: pointer;" onmouseover="this.style.textDecoration='underline';" onmouseout="this.style.textDecoration='none';" data-tag="${tag}">${word}</span>`;
      }
      return word;
    });

    const richTextParts = await Promise.all(richTextPromises);
    return richTextParts.join(" ");
  }

  let parsedContent = "";

  onMount(async () => {
    parsedContent = await parseRichText(item.content);
  });

  function handleRichTextClick(e: MouseEvent) {
    e.stopPropagation();

    const target = e.target as HTMLElement;

    if (target.classList.contains("mention")) {
      const userId = target.getAttribute("data-user-id");
      if (userId) {
        window.location.href = `/profile/${userId}`;
      }
    } else if (target.classList.contains("hashtag")) {
      const tag = target.getAttribute("data-tag");
      if (tag) {
        window.location.href = `/explore/${tag}`;
      }
    }
  }

  let showReportModal = false;
  let reportReason = "";
  let isSubmittingReport = false;

  function openReportModal(e: MouseEvent) {
    e.stopPropagation();
    showMoreOptions = false;
    showReportModal = true;
    reportReason = "";
  }

  function closeReportModal() {
    showReportModal = false;
    reportReason = "";
    isSubmittingReport = false;
  }
</script>

<svelte:window on:click={handleClickOutside} on:resize={checkScreenSize} />

<div class={containerClass} on:click={() => navigateToThread(item.id)}>
  <div class={avatarClass} on:click={navigateToProfile}>
    <img src={item.user?.profile_picture || Placeholder} alt={item.user?.name} />
  </div>
  <div class={contentClass}>
    <div class={headerClass}>
      <div class="user-info">
        <span class={authorClass} on:click={navigateToProfile}>
          {isSmallScreen && item.user?.name?.length > 15 ? item.user?.name.substring(0, 12) + "..." : item.user?.name}
        </span>
        {#if item.user?.is_verified}
          <img class="verified-badge" src={Verified || "/placeholder.svg"} />
        {/if}
        {#if profile && item.pinned}
          <div class="repost-indicator">
          <img src={Pin || "/placeholder.svg"} alt="Reposted" class="back-img {isDarkMode && "dark-theme"}" />
          <span>User pinned this thread</span>
          </div>
        {/if}
        {#if item.isReposted}
          <div class="repost-indicator">
          <img src={Repost || "/placeholder.svg"} alt="Reposted" class="back-img {isDarkMode && "dark-theme"}" />
          <span>You Reposted</span>
          </div>
        {/if}
      </div>
      <div class="meta-info">
        <span class={handleClass} on:click={navigateToProfile}>@{displayUsername}</span>
        <span class={timeClass}>· {isSmallScreen ? displayDate.split(" ")[0] : displayDate}</span>
        {#if !isReply}
          <div class="more-options-container">
            <button class="post-more" on:click={toggleMoreOptions}>{isSmallScreen ? "···" : "•••"}</button>
            {#if showMoreOptions}
              <div class="more-options-modal" class:right-aligned={isSmallScreen}>
                {#if isAuthor}
                  <button class="option-button delete" on:click={deleteThread}>
                    <img class="back-img {isDarkMode && "dark-theme"}" src={Delete || "/placeholder.svg"} />
                    <span>Delete</span>
                  </button>
                  {#if item.pinned}
                    <button class="option-button pin" on:click={unpinThread}>
                      <img class="back-img {isDarkMode && "dark-theme"}" src={Pin || "/placeholder.svg"} />
                      <span>Unpin thread</span>
                    </button>
                  {:else}
                    <button class="option-button pin" on:click={pinThread}>
                      <img class="back-img {isDarkMode && "dark-theme"}" src={Pin || "/placeholder.svg"} />
                      <span>Pin to your profile</span>
                    </button>
                  {/if}
                {:else}
                    {#if !isFollow}
                      <button class="option-button" on:click={follow}>
                        <img class="back-img {isDarkMode && "dark-theme"}" src={Follow || "/placeholder.svg"} />
                        <span>Follow User</span>
                      </button>
                    {:else}
                      <button class="option-button" on:click={unfollow}>
                        <img class="back-img {isDarkMode && "dark-theme"}" src={Unfollow || "/placeholder.svg"} />
                        <span>Unfollow User</span>
                      </button>
                    {/if}
                    {#if !isBlock}
                      <button class="option-button" on:click={block}>
                        <img class="back-img {isDarkMode && "dark-theme"}" src={Block || "/placeholder.svg"} />
                        <span>Block User</span>
                      </button>
                    {:else}
                      <button class="option-button" on:click={unblock}>
                        <img class="back-img {isDarkMode && "dark-theme"}" src={Block || "/placeholder.svg"} />
                        <span>Unblock User</span>
                      </button>
                    {/if}
                    <button class="option-button" on:click={openReportModal}>
                      <img class="back-img {isDarkMode && "dark-theme"}" src={ReportPic || "/placeholder.svg"} />
                      <span>Report User</span>
                    </button>
                {/if}
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </div>
    <!-- <div class={textClass}>{item.content}</div> -->
     <div class="text-class" on:click={handleRichTextClick}>
      {#if parsedContent}
        {@html parsedContent}
      {:else}
        {item.content}
      {/if}
    </div>
    {#if item.media_urls && item.media_urls.length > 0}
      <ImageGrid
        images={item.media_urls}
        {isDarkMode}
        onImageClick={(index) => openImageModal(item, index)}
      />
    {/if}
    {#if item.thread_type === "Poll" && ((isReply && item.poll?.poll_options) || (!isReply && item.poll?.poll_options))}
      <Poll
        thread={item}
        userId={user?.id}
        on:vote={(e) => handleVote(item, e.detail.optionIndex)}
      />
    {/if}
    <div class={actionsClass} on:click={(e) => e.stopPropagation()}>
      <button class="action-button" on:click={() => navigateToThread(item.id)}>
        <img class="action-icon {isDarkMode && "dark-theme"}"
             src={Comment || "/placeholder.svg"}
             style={!isReply ? "width: 20px; height: 20px; margin-top: 4px;" : ""}
             alt="Comment" />
        <span class="action-count">{item.comments || 0}</span>
      </button>
      <button class="action-button" on:click={(e) => {
        e.stopPropagation();
        toggleRepost(item);
      }} class:active={item.isReposted}>
        <img class="action-icon {(isDarkMode && !item.isReposted) && "dark-theme"}"
             src={item.isReposted ? RepostActive : Repost || "/placeholder.svg"}
             style={!isReply ? "width: 24px; height: 24px; margin-top: 4px;" : ""}
             alt="Retweet" />
        <span class="action-count" class:active={item.isReposted}>{item.repost || 0}</span>
      </button>
      <button class="action-button" on:click={(e) => {
        e.stopPropagation();
        toggleLike(item);
      }} class:active={item.isLiked}>
        <img class="action-icon {(isDarkMode && !item.isLiked) && "dark-theme"}"
             src={item.isLiked ? LikeActive : Like || "/placeholder.svg"}
             style={!isReply ? "width: 18px; height: 18px; margin-top: 4px;" : ""}
             alt="Like" />
        <span class="action-count" class:active={item.isLiked}>{item.likes || 0}</span>
      </button>
      <button class="action-button" on:click={(e) => {
        e.stopPropagation();
        toggleBookmark(item);
      }} class:active={item.isBookmarked}>
        <img class="action-icon {(isDarkMode && !item.isBookmarked) && "dark-theme"}"
             src={item.isBookmarked ? BookmarkActive : Bookmark || "/placeholder.svg"}
             style={!isReply ? "width: 16.5px; height: 16.5px; margin-top: 4px;" : ""}
             alt="Bookmark" />
      </button>
      <button class="action-button">
        <img class="action-icon {isDarkMode && "dark-theme"}"
             style={!isReply ? "width: 18px; height: 18px; margin-top: 4px;" : ""}
             src={Share || "/placeholder.svg"}
             alt="Share" />
      </button>
    </div>
  </div>
</div>

{#if showReportModal}
  <div class="modal-overlay" on:click={closeReportModal}>
    <div class="report-modal" on:click="{(e) => e.stopPropagation()}">
      <div class="modal-header">
        <h3>Report @{item.user?.username}</h3>
        <button class="close-button" on:click={closeReportModal}>✕</button>
      </div>
      <div class="modal-body">
        <p class="modal-description">
          Help us understand what's happening with this account. Your report is anonymous, except if you're reporting an intellectual property infringement.
        </p>
        <div class="form-group">
          <label for="report-reason">What's the issue?</label>
          <textarea
            id="report-reason"
            bind:value={reportReason}
            placeholder="Please describe why you're reporting this user..."
            rows="4"
            maxlength="500"
            disabled={isSubmittingReport}
          ></textarea>
          <div class="character-count">
            {reportReason.length}/500
          </div>
        </div>
      </div>
      <div class="modal-footer">
        <button class="cancel-button" on:click={closeReportModal} disabled={isSubmittingReport}>
          Cancel
        </button>
        <button 
          class="submit-button" 
          on:click={report} 
          disabled={!reportReason.trim() || isSubmittingReport}
        >
          {isSubmittingReport ? 'Submitting...' : 'Submit Report'}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .repost-indicator{
    display: flex;
    align-items: center;
    font-size: 14px;
    color: var(--text-secondary);
  }
  .back-img{
    width: 20px;
    height: 20px;
    margin-left: 5px;
    margin-right: 5px;
    color: var(--text-primary);
  }
  .verified-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    color: white;
    border-radius: 50%;
    font-size: 10px;
    margin-left: 2px;
    margin-top: 5px;
    margin-right: 10px;
  }
  .dark-theme {
    filter: invert(1);
  }
  .post {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    transition: background-color 0.2s;
    cursor: pointer;
  }
  .post:hover {
    background-color: rgba(255, 255, 255, 0.03);
  }
  .post-avatar, .reply-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
    flex-shrink: 0;
    cursor: pointer;
    transition: opacity 0.2s;
  }
  .post-avatar:hover, .reply-avatar:hover {
    opacity: 0.8;
  }
  .post-avatar img, .reply-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .post-content, .reply-content {
    flex: 1;
    min-width: 0;
  }
  .post-header, .reply-header {
    display: flex;
    flex-direction: column;
    margin-bottom: 4px;
  }
  .user-info {
    display: flex;
    align-items: center;
  }
  .meta-info {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
  }
  .post-author, .reply-author {
    font-weight: 700;
    margin-right: 4px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    cursor: pointer;
    transition: text-decoration 0.2s;
  }
  .post-author:hover, .reply-author:hover {
    text-decoration: underline;
  }
  .post-handle, .post-time, .reply-handle, .reply-time {
    color: var(--text-secondary);
    margin-right: 4px;
    white-space: nowrap;
  }
  .post-handle, .reply-handle {
    cursor: pointer;
    transition: text-decoration 0.2s;
  }
  .post-handle:hover, .reply-handle:hover {
    text-decoration: underline;
  }
  .post-more {
    margin-left: auto;
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    width: 30px;
    height: 30px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .post-more:hover {
    background-color: rgba(29, 155, 240, 0.1);
    color: var(--primary-color);
  }
  .post-text, .reply-text {
    margin-bottom: 12px;
    word-wrap: break-word;
    overflow-wrap: break-word;
  }
  .post-actions, .reply-actions {
    display: flex;
    justify-content: space-between;
    max-width: 800px;
  }
  .action-button {
    background: none;
    border: none;
    color: var(--text-secondary);
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
    transition: color 0.2s;
  }
  .action-button:hover {
    color: var(--primary-color);
    transform: scale(1.2);
  }
  .action-count {
    margin-left: 3px;
    font-weight: bolder;
    font-size: 15px;
  }
  .action-count.active {
    color: var(--primary-color);
  }
  .reply-item {
    display: flex;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    transition: background-color 0.2s;
    cursor: pointer;
  }
  .reply-item:hover {
    background-color: rgba(255, 255, 255, 0.03);
  }
  .more-options-container {
    position: relative;
    margin-left: auto;
  }
  .more-options-modal {
    position: absolute;
    top: 30px;
    right: 0;
    background-color: var(--bg-primary);
    border-radius: 12px;
    box-shadow: 0 0 10px rgba(0, 0, 0, 0.2);
    width: 250px;
    z-index: 100;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }
  .more-options-modal.right-aligned {
    right: 0;
  }
  .option-button {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 12px 16px;
    background: none;
    border: none;
    text-align: left;
    color: var(--text-primary);
    cursor: pointer;
    transition: background-color 0.2s;
  }
  .option-button:hover {
    background-color: var(--hover-color);
  }
  .option-button.delete:hover {
    color: #e0245e;
  }
  .option-button.pin:hover {
    color: #38e18c;
  }
  .option-icon {
    margin-right: 12px;
    font-size: 18px;
  }
  @media (max-width: 500px) {
    .post-header {
      flex-direction: column;
      align-items: flex-start;
    }
    .meta-info {
      width: 100%;
      margin-top: 2px;
    }
    .action-count {
      font-size: 13px;
    }
    .post-actions {
      justify-content: space-around;
    }
    .action-button {
      padding: 0;
    }
  }

  /* Report Modal Styles */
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

  .report-modal {
    background: var(--bg-primary);
    border-radius: 16px;
    width: 90%;
    max-width: 500px;
    max-height: 90vh;
    overflow-y: auto;
    border: 1px solid var(--border-color);
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h3 {
    margin: 0;
    color: var(--text-primary);
    font-size: 20px;
    font-weight: 700;
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 24px;
    cursor: pointer;
    padding: 4px;
    border-radius: 50%;
    width: 32px;
    height: 32px;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.2s;
  }

  .close-button:hover {
    background-color: var(--hover-color);
  }

  .modal-body {
    padding: 20px;
  }

  .modal-description {
    color: var(--text-secondary);
    margin-bottom: 20px;
    line-height: 1.5;
    font-size: 15px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  .form-group label {
    display: block;
    margin-bottom: 8px;
    font-weight: 600;
    color: var(--text-primary);
    font-size: 15px;
  }

  .form-group textarea {
    width: 100%;
    padding: 12px;
    border: 1px solid var(--border-color);
    border-radius: 8px;
    background: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 15px;
    font-family: inherit;
    resize: vertical;
    min-height: 100px;
    outline: none;
    transition: border-color 0.2s;
  }

  .form-group textarea:focus {
    border-color: var(--primary-color);
  }

  .form-group textarea:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .character-count {
    text-align: right;
    font-size: 13px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .modal-footer {
    display: flex;
    justify-content: flex-end;
    gap: 12px;
    padding: 20px;
    border-top: 1px solid var(--border-color);
  }

  .cancel-button {
    background: none;
    border: 1px solid var(--border-color);
    color: var(--text-primary);
    padding: 10px 20px;
    border-radius: 9999px;
    font-size: 15px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .cancel-button:hover:not(:disabled) {
    background-color: var(--hover-color);
  }

  .cancel-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .submit-button {
    background: #f4212e;
    color: white;
    border: none;
    padding: 10px 20px;
    border-radius: 9999px;
    font-size: 15px;
    font-weight: 600;
    cursor: pointer;
    transition: all 0.2s;
  }

  .submit-button:hover:not(:disabled) {
    background: #d91b2a;
  }

  .submit-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
