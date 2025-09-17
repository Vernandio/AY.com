<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import axios from "axios";
  import type { PollResult, Thread, User } from "../types/type";
  import ImageGrid from "./grids/ImageGrid.svelte";

  import Schedule from "../assets/Schedule.png";
  import Comment from "../assets/Comment.png";
  import Repost from "../assets/Repost.png";
  import Like from "../assets/Like.png";
  import Back from "../assets/Back.png";
  import Bookmark from "../assets/Bookmark.png";
  import Share from "../assets/Share.png";
  import RepostActive from "../assets/Repost_Active.png";
  import LikeActive from "../assets/Like_Active.png";
  import BookmarkActive from "../assets/Bookmark_Activate.png";
  import Verified from "../assets/Verified.png";
  import Circular from "./utils/Circular.svelte";
  import EmojiComponent from "./utils/Emoji.svelte";
  import ImagePreview from "./utils/ImagePreview.svelte";
  import ComposeTools from "./utils/ComposeTools.svelte";
  import PollCreation from "./utils/PollCreation.svelte";
  import ScheduleModal from "./modals/ScheduleModal.svelte";
  import Poll from "./utils/Poll.svelte";
  import ImageModal from "./modals/ImageModal.svelte";
  import ThreadItem from "./utils/ThreadItem.svelte";
  import ThreadSkeleton from "./utils/ThreadSkeleton.svelte";

  let thread: Thread | null = null;
  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;
  export let isTablet: boolean = false;

  const dispatch = createEventDispatcher();

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  let replies: Thread[] = [];
  let isLoadingReplies = true;
  let replyText = "";
  let selectedImages: Array<{url: string, description: string}> = [];
  let imageFiles: File[] = [];

  async function fetchThread(id: string) {
    const response = await axios.get(`http://localhost:8080/get-specific-thread/${id}`);
    const threadData: Thread = response.data.thread;

    try {
      const userResponse = await axios.get(`http://localhost:8080/get-user/${threadData.user_id}`);
      threadData.user = userResponse.data.user;

      const likeResponse = await axios.get(`http://localhost:8080/get-like-count-thread/${threadData.id}`);
      threadData.likes = likeResponse.data.like || 0;

      const replyResponse = await axios.get(`http://localhost:8080/get-reply-count/${threadData.id}`);
      threadData.comments = replyResponse.data.comment || 0;

      const repostResponse = await axios.get(`http://localhost:8080/get-repost-count/${threadData.id}`);
      threadData.repost = repostResponse.data.repost || 0;

      if (user) {
        try {
          await axios.get(`http://localhost:8080/get-like/${user.id}/${threadData.id}`);
          threadData.isLiked = true;
        } catch (error) {
          threadData.isLiked = false;
        }

        try {
          await axios.get(`http://localhost:8080/get-repost/${user.id}/${threadData.id}`);
          threadData.isReposted = true;
        } catch (error) {
          threadData.isReposted = false;
        }

        try {
          await axios.get(`http://localhost:8080/get-bookmark/${user.id}/${threadData.id}`);
          threadData.isBookmarked = true;
        } catch (error) {
          threadData.isBookmarked = false;
        }
      }
      thread = threadData;
    } catch (error) {
      console.error("Error processing thread:", error);
    }
  }

  let isFollowing: boolean = true;
  async function checkFollowing(userId: string): Promise<boolean> {
    if(user?.id == userId) return true;
    try {
      const response = await axios.get(`http://localhost:8080/check-follow/${userId}/${user?.id}`);
      return response.data.success;
    } catch (error) {
      console.error("Error checking following status:", error);
      return false;
    }
  }

  onMount(async () => {
    let threadId: string = "";
    if (typeof window !== "undefined") {
      const path = window.location.pathname;
      const regex = /^\/thread\/([a-zA-Z0-9-]+)/;
      const match = path.match(regex);

      if (match) {
        const dynamicPart = match[1];
        threadId = dynamicPart;

        await fetchThread(threadId);
        parsedContent = await parseRichText(thread!.content);
      } else {
        console.log("No match found.");
      }
    }
    await fetchReplies();
    isFollowing = await checkFollowing(thread!.user.id);
  });

  async function checkVote(pollId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/check-vote/${user?.id}/${pollId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function fetchReplies() {
    if (!thread) return;

    isLoadingReplies = true;
    try {
      const response = await axios.get(`http://localhost:8080/get-reply-by-thread/${thread.id}`);

      const processedReplies = await Promise.all(response.data.thread.map(async (reply: Thread) => {
        try {
          const userResponse = await axios.get(`http://localhost:8080/get-user/${reply.user_id}`);
          reply.user = userResponse.data.user;

          const likeResponse = await axios.get(`http://localhost:8080/get-like-count-thread/${reply.id}`);
          reply.likes = likeResponse.data.like || 0;

          const replyResponse = await axios.get(`http://localhost:8080/get-reply-count/${reply.id}`);
          reply.comments = replyResponse.data.comment || 0;

          const repostResponse = await axios.get(`http://localhost:8080/get-repost-count/${reply.id}`);
          reply.repost = repostResponse.data.repost || 0;

          if (user) {
            try {
              await axios.get(`http://localhost:8080/get-like/${user.id}/${reply.id}`);
              reply.isLiked = true;
            } catch (error) {
              reply.isLiked = false;
            }

            try {
              await axios.get(`http://localhost:8080/get-repost/${user.id}/${reply.id}`);
              reply.isReposted = true;
            } catch (error) {
              reply.isReposted = false;
            }

            try {
              await axios.get(`http://localhost:8080/get-bookmark/${user.id}/${reply.id}`);
              reply.isBookmarked = true;
            } catch (error) {
              reply.isBookmarked = false;
            }
          }

          let cleanedPollResult: PollResult[] = [];
          let isVoted: boolean = false;
          if(reply.thread_type == "Poll"){
            isVoted = await checkVote(reply.poll.id);
            cleanedPollResult = reply.poll_result.map(result => ({
              ...result,
              option: result.option.replace(/"/g, "")
            }));
          }
          reply.isVoted = isVoted;
          reply.poll_result = cleanedPollResult;

          console.log("Reply After:", reply);

          return reply;
        } catch (error) {
          console.error("Error processing reply:", error);
          return reply;
        }
      }));

      replies = processedReplies;
    } catch (error) {
      console.error("Error fetching replies:", error);
    } finally {
      isLoadingReplies = false;
    }
  }

  function goBack() {
    window.history.back();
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

  async function checkMention(text: string): Promise<User[]> {
    const words = text.split(" ");
    const richTextPromises = words.map(async (word) => {
      if (word.startsWith("@")) {
        const username = word.substring(1);
        try {
          const response = await axios.get(`http://localhost:8080/get-user-username/${username}`);
          if (response.data.success && response.data.user) {
            return response.data.user;
          }
        } catch (error) {
          console.error("Error checking username:", error);
        }
      }
      return null;
    });

    const mentionedUsers = await Promise.all(richTextPromises);
    return mentionedUsers.filter(user => user !== null) as User[];
  }

  async function sendMentionNotification(threadUser: User, type: string) {
    let content: string = "";
    if(threadUser.id == user?.id) return;
    if(type == "mention"){
      content = `${user?.username} has ${type}ed you in their reply`;
    }
    try {
      const response = await axios.post("http://localhost:8080/send-notification", {
        user_id: threadUser?.id,
        content: content,
        type: type,
        item_id: `${user?.id}`
      });

      console.log("Notification sent successfully:", response.data);
    } catch (error) {
      console.error("Error sending follow notification:", error);
    }
  }

  async function submitReply() {
    if (!replyText.trim() && selectedImages.length === 0 || !thread || !user) return;

    try {
      const formData = new FormData();
      formData.append("user_id", user.id);
      formData.append("parent_id", thread.id);
      formData.append("content", replyText);

      if(showPollModal){
        formData.append("thread_type", "poll");
        formData.append("poll_options", JSON.stringify(pollOptions.filter(option => option.trim() !== "")));
        formData.append("poll_expire_at", getPollExpireAt(pollDays, pollHours, pollMinutes));
      }

      if(scheduledPostTime){
        formData.append("scheduled_time", convertToISODate(scheduledPostTime));
      }

      if (imageFiles.length > 0) {
        imageFiles.forEach(file => {
          formData.append("media_urls", file);
        });
      }

      await axios.post("http://localhost:8080/create-reply", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });

      thread.comments = (thread.comments || 0) + 1;

      const mentionedUsers:  User[] = await checkMention(replyText);
      mentionedUsers.forEach(user => {
        if(user.id != null && user.id != ""){
          sendMentionNotification(user, "mention");
        }
      });

      await fetchReplies();

      dispatch("updateThread");
    } catch (error) {
      console.error("Error submitting reply:", error);
      alert("Failed to submit reply. Please try again.");
    }

    reset();
  }

  function reset(){
    replyText = "";
    selectedImages = [];
    showPollModal = false;
    pollOptions = ["", ""];
    pollDays = 1;
    pollHours = 0;
    pollMinutes = 0;
    scheduledPostTime = null;
  }

  function openImagePicker() {
    const fileInput = document.createElement("input");
    fileInput.type = "file";
    fileInput.multiple = true;
    fileInput.accept = "image/*";
    fileInput.onchange = (e) => {
      const files = (e.target as HTMLInputElement).files;
      if (files) {
        for (let i = 0; i < files.length; i++) {
          const file = files[i];
          imageFiles = [...imageFiles, file];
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
    imageFiles = imageFiles.filter((_, i) => i !== index);
  }

    async function sendNotification(thread: Thread, type: string) {
    let content: string = "";
    if(type == "like" || type == "repost"){
      content = `${user?.username} has ${type}ed your thread`;
    }else{
      return;
    }
    try {
      const response = await axios.post("http://localhost:8080/send-notification", {
        user_id: thread.user.id,
        content: content,
        type: type,
        item_id: `${thread.id}`
      });

      console.log("Notification sent successfully:", response.data);
    } catch (error) {
      console.error("Error sending follow notification:", error);
    }
  }

  async function toggleLike(replyThread: Thread) {
    if (!replyThread || !user) return;

    try {
      if (replyThread.isLiked) {
        await axios.delete(`http://localhost:8080/remove-like-thread/${user.id}/${replyThread.id}`);
        replyThread.isLiked = false;
        if (replyThread.likes && replyThread.likes > 0) replyThread.likes--;
      } else {
        await axios.post("http://localhost:8080/create-like", {
          user_id: user.id,
          thread_id: replyThread.id
        });
        replyThread.isLiked = true;
        replyThread.likes = (replyThread.likes || 0) + 1;
        sendNotification(replyThread, "like");
      }
      if(replyThread.id == thread!.id) {
        fetchThread(thread!.id);
      }else{
        fetchReplies();
      }
    } catch (error) {
      console.error("Error toggling like:", error);
    }
  }

  async function toggleRepost(replyThread: Thread) {
    if (!replyThread || !user) return;

    try {
      if (replyThread.isReposted) {
        await axios.delete(`http://localhost:8080/remove-repost/${user.id}/${replyThread.id}`);
        replyThread.isReposted = false;
        if (replyThread.repost && replyThread.repost > 0) replyThread.repost--;
      } else {
        await axios.post("http://localhost:8080/create-repost", {
          user_id: user.id,
          thread_id: replyThread.id
        });
        replyThread.isReposted = true;
        replyThread.repost = (replyThread.repost || 0) + 1;
        sendNotification(replyThread, "repost");
      }
      if(replyThread.id == thread!.id) {
        fetchThread(thread!.id);
      }else{
        fetchReplies();
      }
    } catch (error) {
      console.error("Error toggling repost:", error);
    }
  }

  async function toggleBookmark(replyThread: Thread) {
    if (!replyThread || !user) return;

    try {
      if (replyThread.isBookmarked) {
        await axios.delete(`http://localhost:8080/remove-bookmark/${user.id}/${replyThread.id}`);
        replyThread.isBookmarked = false;
      } else {
        await axios.post("http://localhost:8080/create-bookmark", {
          user_id: user.id,
          thread_id: replyThread.id
        });
        replyThread.isBookmarked = true;
      }
      if(replyThread.id == thread!.id) {
        fetchThread(thread!.id);
      }else{
        fetchReplies();
      }
    } catch (error) {
      console.error("Error toggling bookmark:", error);
    }
  }

  function formatDate(dateString: string): string {
    if (!dateString) return "";

    const date = new Date(dateString);
    const hours = date.getHours();
    const minutes = date.getMinutes().toString().padStart(2, "0");
    const ampm = hours >= 12 ? "PM" : "AM";
    const formattedHours = hours % 12 || 12;

    const month = date.toLocaleString("default", { month: "short" });
    const day = date.getDate();
    const year = date.getFullYear();

    return `${formattedHours}:${minutes} ${ampm} · ${month} ${day}, ${year}`;
  }


  function navigateToThread(threadId: string) {
    window.location.href = `/thread/${threadId}`;
  }

  let showGifModal = false;
  let showEmojiPicker = false;

  function openEmojiPicker() {
    showEmojiPicker = true;
  }

  function closeEmojiPicker() {
    showEmojiPicker = false;
  }

  const MAX_CHARS = 200;
  let charsRemaining = MAX_CHARS;
  let charPercentage = 0;
  let isNearLimit = false;
  let isOverLimit = false;
  $: charsRemaining = MAX_CHARS - replyText.length;
  $: charPercentage = (replyText.length / MAX_CHARS) * 100;
  $: isNearLimit = charsRemaining <= 20;
  $: isOverLimit = charsRemaining < 0;

  let showPollModal = false;
  let showScheduleModal = false;

  function openPollModal() {
    showPollModal = true;
  }

  function openScheduleModal() {
    showScheduleModal = true;
  }

  function closeScheduleModal() {
    showScheduleModal = false;
  }

  let pollOptions: string[] = ["", ""];
  let pollDays = 1;
  let pollHours = 0;
  let pollMinutes = 0;

  function addPollOption() {
    if (pollOptions.length < 4) {
      pollOptions = [...pollOptions, ""];
    }
  }

  function removePoll() {
    showPollModal = false;
    pollOptions = ["", ""];
  }

  let scheduleDate = new Date();
  let scheduledPostTime: string | null = null;

  function clearSchedule() {
    scheduledPostTime = null;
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

  async function handleVote(thread: Thread, optionIndex: number) {
    const option: string = thread.poll.poll_options[optionIndex];
    const pollId: string = thread.poll.id;

    await axios.post("http://localhost:8080/vote", {
      user_id: user?.id,
      poll_id: pollId,
      option: option
    });

    fetchReplies();
  }

  let modalOpen = false;
  let currentThread: Thread | null = null;
  let currentImageIndex = 0;

  function openImageModal(thread: Thread, index: number) {
    currentThread = thread;
    currentImageIndex = index;
    modalOpen = true;
  }

  function closeImageModal() {
    modalOpen = false;
    currentThread = null;
  }

  function handleThreadUpdate() {
    if (currentThread) {
      fetchThread(currentThread.id);
    }
    fetchReplies();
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
</script>

<div class="thread-detail">
  <div class="thread-header">
    <button class="back-button" on:click={goBack}>
      <img class="back-img {isDarkMode && "dark-theme"}" src={Back} />
    </button>
    <h2>Post</h2>
  </div>

  {#if thread}
    <div class="thread-main">
      <div class="thread-author">
        <div class="author-avatar">
          <img src={thread.user?.profile_picture || "/placeholder.svg"} alt={thread.user?.name} />
        </div>
        <div class="author-info">
          <div class="author-name-container">
            <span class="author-name">{thread.user?.name}</span>
            {#if thread.user?.is_verified}
              <img class="verified-badge" src={Verified} />
            {/if}
          </div>
          <span class="author-handle">@{thread.user?.username}</span>
        </div>
      </div>

      <div class="thread-content">
        <!-- <p class="thread-text">{thread.content}</p> -->
        <p class="thread-text" on:click={handleRichTextClick}>
          {#if parsedContent}
            {@html parsedContent}
          {:else}
            {thread.content}
          {/if}
        </p>


        {#if thread.media_urls && thread.media_urls.length > 0}
          <ImageGrid
            images={thread.media_urls}
            {isDarkMode}
            onImageClick={(index) => openImageModal(thread!, index)}
          />
        {/if}


        {#if thread.thread_type === "Poll" && thread.poll.poll_options != null && thread.poll.poll_options.length > 0}
          <Poll
            {thread}
            userId={user?.id}
            on:vote={(e) => handleVote(thread!, e.detail.optionIndex)}
          />
        {/if}

        <p class="thread-time">{formatDate(thread.created_at)}</p>

        <div class="thread-actions">
          <button class="action-button">
            <img class="action-icon {isDarkMode && "dark-theme"}" src={Comment || "/placeholder.svg"} style="width: 20px; height: 20px; margin-top: 4px;" alt="Comment" />
            <span class="action-count">{thread.comments || 0}</span>
          </button>
          <button class="action-button" on:click={() => toggleRepost(thread!)} class:active={thread.isReposted}>
            <img class="action-icon {(isDarkMode && !thread.isReposted) && "dark-theme"}" src={thread.isReposted ? RepostActive : Repost || "/placeholder.svg"} style="width: 24px; height: 24px; margin-top: 4px;" alt="Retweet" />
            <span class="action-count" class:active={thread.isReposted}>{thread.repost || 0}</span>
          </button>
          <button class="action-button" on:click={() => toggleLike(thread!)} class:active={thread.isLiked}>
            <img class="action-icon {(isDarkMode && !thread.isLiked) && "dark-theme"}" src={thread.isLiked ? LikeActive : Like || "/placeholder.svg"} style="width: 18px; height: 18px; margin-top: 4px;" alt="Like" />
            <span class="action-count" class:active={thread.isLiked}>{thread.likes || 0}</span>
          </button>
          <button class="action-button" on:click={() => toggleBookmark(thread!)} class:active={thread.isBookmarked}>
            <img class="action-count {(isDarkMode && !thread.isBookmarked) && "dark-theme"}" src={thread.isBookmarked ? BookmarkActive : Bookmark || "/placeholder.svg"} style="width: 16.5px; height: 16.5px; margin-top: 4px;" alt="Bookmark" />
          </button>
          <button class="action-button">
            <img class="action-icon {isDarkMode && "dark-theme"}" style="width: 18px; height: 18px; margin-top: 4px;" src={Share || "/placeholder.svg"} />
          </button>
        </div>
      </div>

      {#if scheduledPostTime}
        <div class="scheduled-time-banner">
          <img src={Schedule || "/placeholder.svg"} alt="Schedule" class="schedule-icon {isDarkMode && "dark-theme"}" />
          <span>{scheduledPostTime}</span>
        </div>
      {/if}

      {#if thread.reply_permission === "everyone" || (thread.reply_permission === "following" && isFollowing) || (thread.reply_permission === "verified" && user?.is_verified)}
        <div class="reply-compose">
          <div class="reply-avatar">
            <img src={user?.profile_picture || "/placeholder.svg"} alt="Your avatar" />
          </div>
          <div class="reply-input-container">
            <textarea
              class="reply-input"
              placeholder="Post your reply"
              bind:value={replyText}
              maxlength={MAX_CHARS + 10}
            ></textarea>

            {#if selectedImages.length > 0}
              <ImagePreview
                images={selectedImages}
                onRemove={removeImage}
              />
            {/if}

            <div class="reply-actions">
              <ComposeTools
                {isDarkMode}
                onImageClick={openImagePicker}
                onPollClick={openPollModal}
                onScheduleClick={openScheduleModal}
                onEmojiClick={openEmojiPicker}
              />

              <div class="post-button-container">
                <Circular
                textLength={replyText.length}
                />
              </div>

              <button
                class="reply-button"
                disabled={!replyText.trim() && selectedImages.length === 0}
                on:click={submitReply}
              >
                Reply
              </button>
            </div>
          </div>
        </div>
      {/if}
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

    <div class="replies-section">
      {#if isLoadingReplies}
        <ThreadSkeleton count={10} {isDarkMode} />
      {:else}
        {#each replies as reply}
          <ThreadItem
            item={reply}
            {isDarkMode}
            {user}
            isReply={false}
            {navigateToThread}
            {openImageModal}
            {toggleLike}
            {toggleRepost}
            {toggleBookmark}
            {handleVote}
            {formatDate}
            on:deleteThread={handleThreadUpdate}
          />
        {/each}
      {/if}
    </div>
  {/if}
</div>

{#if showEmojiPicker}
  <div class="modal-overlay" on:click={closeEmojiPicker}>
    <EmojiComponent
      onClose={closeEmojiPicker}
      onSelect={emoji => {
        replyText += emoji;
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

{#if modalOpen && currentThread}
  <ImageModal
    {isMobile}
    {isTablet}
    thread={currentThread}
    images={currentThread.media_urls}
    currentIndex={currentImageIndex}
    isOpen={modalOpen}
    {isDarkMode}
    on:close={closeImageModal}
    on:updateThread={handleThreadUpdate}
  />
{/if}

<style>
  .back-img{
    width: 20px;
    height: 20px;
    color: var(--text-primary);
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
    overflow: hidden;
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

  .dark-theme {
    filter: invert(1);
  }

  .thread-detail {
    width: 100%;
    height: 100%;
    background-color: var(--bg-primary);
    display: flex;
    flex-direction: column;
  }

  .thread-header {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    z-index: 10;
  }

  .back-button {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 20px;
    cursor: pointer;
    margin-right: 20px;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .back-button:hover {
    background-color: var(--hover-color);
  }

  .thread-header h2 {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
  }

  .thread-main {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .thread-author {
    display: flex;
    margin-bottom: 10px;
  }

  .author-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .author-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .author-info {
    display: flex;
    flex-direction: column;
  }

  .author-name-container {
    display: flex;
    align-items: center;
  }

  .author-name {
    font-weight: 700;
    font-size: 16px;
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

  .author-handle {
    color: var(--text-secondary);
    font-size: 14px;
  }

  .thread-content {
    margin-bottom: 10px;
  }

  .thread-text {
    font-size: 23px;
    line-height: 1.3;
    margin-bottom: 16px;
    word-wrap: break-word;
  }

  .thread-time {
    color: var(--text-secondary);
    font-size: 14px;
    margin: 16px 0;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .thread-actions {
    display: flex;
    justify-content: space-between;
    padding: 0px 10px 12px 10px;
    border-bottom: 1px solid var(--border-color);
    max-width: 100%;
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
    transform: scale(1.1);
    color: var(--primary-color);
  }

  .action-button.active {
    color: var(--primary-color);
  }

  .action-button:nth-child(2).active {
    color: #00ba7c;
  }

  .action-button:nth-child(3).active {
    color: #f91880;
  }

  .action-button:nth-child(4).active {
    color: #1d9bf0;
  }

  .action-icon {
    width: 20px;
    height: 20px;
  }

  .action-count {
    font-size: 13px;
  }

  .action-count.active {
    color: inherit;
  }

  .reply-compose {
    display: flex;
    padding: 10px 0;
    border-bottom: 1px solid var(--border-color);
  }

  .reply-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .reply-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .reply-input-container {
    flex: 1;
  }

  .reply-input {
    width: 100%;
    border: none;
    background: none;
    color: var(--text-primary);
    font-size: 17px;
    resize: none;
    outline: none;
    padding: 8px 0;
    margin-bottom: 8px;
    min-height: 50px;
  }

  .reply-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 8px;
  }

  .reply-button {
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

  .reply-button:hover:not(:disabled) {
    background-color: #1a8cd8;
  }

  .reply-button:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .replies-section {
    padding: 0 16px;
  }

  .loading {
    padding: 24px 0;
    text-align: center;
    color: var(--text-secondary);
  }

  .post-button-container {
    margin-left: auto;
    margin-right: 10px;
    display: flex;
    align-items: center;
    gap: 12px;
  }
</style>