<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import type { PollResult, Thread, User } from "../../types/type";

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!user){
    window.location.href = "/";
  }

  export let thread: Thread | null = null;
  export let images: string[] = [];
  export let currentIndex: number = 0;
  export let isOpen: boolean = false;
  export let isDarkMode: boolean = false;

  import Schedule from "../../assets/Schedule.png";
  import Comment from "../../assets/Comment.png";
  import Repost from "../../assets/Repost.png";
  import Like from "../../assets/Like.png";
  import Bookmark from "../../assets/Bookmark.png";
  import Share from "../../assets/Share.png";
  import Image from "../../assets/Image_Icon.png";
  import GIF from "../../assets/GIF.png";
  import Emoji from "../../assets/Emoji.png";
  import Verified from "../../assets/Verified.png";

  const dispatch = createEventDispatcher();

  export let isMobile: boolean;
  export let isTablet: boolean;

  let isReplyInputActive = false;
  let replyText = "";

  let selectedImages: Array<{url: string, description: string}> = [];
  let selectedGif: string | null = null;
  let showEmojiPicker = false;

  function closeModal() {
    dispatch("close");
  }

  function nextImage() {
    if (currentIndex < images.length - 1) {
      currentIndex += 1;
    }
  }

  function prevImage() {
    if (currentIndex > 0) {
      currentIndex -= 1;
    }
  }

  function activateReplyInput() {
    isReplyInputActive = true;
  }

  let imageFiles: File[] | null = [];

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
    if ((!replyText.trim() && selectedImages.length === 0 && !selectedGif) || !thread || !user) return;

    try {
      const formData = new FormData();
      formData.append("user_id", user.id);
      formData.append("parent_id", thread.id);
      formData.append("content", replyText);

      if (imageFiles) {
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

      replyText = "";
      selectedImages = [];
      imageFiles = [];
      selectedGif = null;
      isReplyInputActive = false;

      await fetchReplies();

      dispatch("updateThread");
    } catch (error) {
      console.error("Error submitting reply:", error);
      alert("Failed to submit reply. Please try again.");
    }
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
          imageFiles = [...imageFiles!, file];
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
  }

  function openGifModal() {
    selectedGif = "/placeholder.svg?height=200&width=300";
  }

  function removeGif() {
    selectedGif = null;
  }

  function toggleEmojiPicker() {
    showEmojiPicker = !showEmojiPicker;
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

  const MAX_CHARS = 200;
  let charsRemaining = MAX_CHARS;
  let charPercentage = 0;
  let isNearLimit = false;
  let isOverLimit = false;
  $: charsRemaining = MAX_CHARS - replyText.length;
  $: charPercentage = (replyText.length / MAX_CHARS) * 100;
  $: isNearLimit = charsRemaining <= 20;
  $: isOverLimit = charsRemaining < 0;

  import LikeActive from "../../assets/Like_Active.png";
  import RepostActive from "../../assets/Repost_Active.png";
  import BookmarkActive from "../../assets/Bookmark_Activate.png";
  import axios from "axios";
  import Circular from "../utils/Circular.svelte";
  import EmojiComponent from "../utils/Emoji.svelte";
  import ImagePreview from "../utils/ImagePreview.svelte";
  import ComposeTools from "../utils/ComposeTools.svelte";
  import PollCreation from "../utils/PollCreation.svelte";
  import ScheduleModal from "./ScheduleModal.svelte";
  import Poll from "../utils/Poll.svelte";
  import ThreadItem from "../utils/ThreadItem.svelte";
  import ThreadSkeleton from "../utils/ThreadSkeleton.svelte";

  async function reset(){
    if (user) {
      try {
        await axios.get(`http://localhost:8080/get-like/${user.id}/${thread?.id}`);
        thread!.isLiked = true;
      } catch (error) {
        thread!.isLiked = false;
      }

      try {
        await axios.get(`http://localhost:8080/get-repost/${user.id}/${thread?.id}`);
        thread!.isReposted = true;
      } catch (error) {
        thread!.isReposted = false;
      }

      try {
        await axios.get(`http://localhost:8080/get-bookmark/${user.id}/${thread?.id}`);
        thread!.isBookmarked = true;
      } catch (error) {
        thread!.isBookmarked = false;
      }
    }
  }

  onMount(async () => {
    await reset();
  });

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

  async function toggleLike(threads: Thread) {
    if (!threads || !user) return;

    try {
      if (threads!.isLiked) {
        await axios.delete(`http://localhost:8080/remove-like-thread/${user.id}/${threads.id}`);
        threads.isLiked = false;
        if (threads.likes && threads.likes > 0) threads.likes--;
      } else {
        await axios.post("http://localhost:8080/create-like", {
          user_id: user.id,
          thread_id: threads.id
        });
        threads.isLiked = true;
        threads.likes = (threads.likes || 0) + 1;
        sendNotification(threads, "like");
      }

      if(threads.id == thread!.id){
        thread!.likes = threads.likes;
      }else{
        fetchReplies();
      }
      handleChange();
    } catch (error) {
      console.error("Error toggling like:", error);
    }
  }

  async function toggleRepost(threads: Thread) {
    if (!threads || !user) return;

    try {
      if (threads!.isReposted) {
        await axios.delete(`http://localhost:8080/remove-repost/${user.id}/${threads.id}`);
        threads.isReposted = false;
        if (threads.repost && threads.repost > 0) threads.repost--;
      } else {
        await axios.post("http://localhost:8080/create-repost", {
          user_id: user.id,
          thread_id: threads.id
        });
        threads.isReposted = true;
        threads.repost = (threads.repost || 0) + 1;
        sendNotification(threads, "repost");
      }

      if(threads.id == thread!.id){
        thread!.likes = threads.likes;
      }else{
        fetchReplies();
      }
      handleChange();
    } catch (error) {
      console.error("Error toggling repost:", error);
    }
  }

  async function toggleBookmark(threads: Thread) {
    if (!threads || !user) return;

    try {
      if (threads!.isBookmarked) {
        await axios.delete(`http://localhost:8080/remove-bookmark/${user.id}/${threads.id}`);
        threads.isBookmarked = false;
      } else {
        await axios.post("http://localhost:8080/create-bookmark", {
          user_id: user.id,
          thread_id: threads.id
        });
        threads.isBookmarked = true;
      }

      if(threads.id == thread!.id){
        thread!.likes = threads.likes;
      }else{
        fetchReplies();
      }
      handleChange();
    } catch (error) {
      console.error("Error toggling bookmark:", error);
    }
  }

  function handleChange() {
    dispatch("updateThread");
  }

  let replies: Thread[] = [];
  let isLoadingReplies = false;

  onMount(async () => {
    if (thread && user) {
      try {
        const likeResponse = await axios.get(`http://localhost:8080/get-like-count-thread/${thread.id}`);
        thread.likes = likeResponse.data.like || 0;

        if (user.id) {
          try {
            await axios.get(`http://localhost:8080/get-like/${user.id}/${thread.id}`);
            thread.isLiked = true;
          } catch (error) {
            thread.isLiked = false;
          }
        }
      } catch (error) {
        console.error("Error checking like status:", error);
      }

      try {
        const repostResponse = await axios.get(`http://localhost:8080/get-repost-count/${thread.id}`);
        thread.repost = repostResponse.data.repost || 0;

        if (user.id) {
          try {
            await axios.get(`http://localhost:8080/get-repost/${user.id}/${thread.id}`);
            thread.isReposted = true;
          } catch (error) {
            thread.isReposted = false;
          }
        }
      } catch (error) {
        console.error("Error checking repost status:", error);
      }

      try {
        if (user.id) {
          try {
            await axios.get(`http://localhost:8080/get-bookmark/${user.id}/${thread.id}`);
            thread.isBookmarked = true;
          } catch (error) {
            thread.isBookmarked = false;
          }
        }
      } catch (error) {
        console.error("Error checking bookmark status:", error);
      }

      await fetchReplies();
    }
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

  function navigateToThread(threadId: string) {
    window.location.href = `/thread/${threadId}`;
  }

  function changeModal(changeThread: Thread, index: number) {
    thread = null;
    replies = [];
    thread = changeThread;
    currentIndex = index;
    images = thread.media_urls;
    fetchReplies();
    reset();
  }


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
  const pollDays = 1;
  const pollHours = 0;
  const pollMinutes = 0;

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
  }

  function handleThreadUpdate() {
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

  onMount(async () => {
    parsedContent = await parseRichText(thread!.content);
    console.log("Parsed Content:", parsedContent);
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
</script>

{#if isOpen && images.length > 0 && thread}
  <div class="modal-overlay">
    {#if isMobile || isTablet}
      <div class="mobile-modal">
        <div class="mobile-header">
          <button class="mobile-close-button" on:click={closeModal}>✕</button>
          <button class="mobile-more-button">•••</button>
        </div>

        <div class="mobile-image-container">
          {#if images[currentIndex].endsWith('.mp4')}
            <video src={images[currentIndex]} controls>
              Your browser does not support the video tag.
            </video>
          {:else}
            <img src={images[currentIndex] || "/placeholder.svg"} alt="Full size media" />
          {/if}
          <!-- <img src={images[currentIndex] || "/placeholder.svg"} alt="Full size media" /> -->

          {#if images.length > 1}
            <button
              class="nav-button prev"
              on:click={prevImage}
              disabled={currentIndex === 0}
              aria-label="Previous image"
            >
              ←
            </button>
            <button
              class="nav-button next"
              on:click={nextImage}
              disabled={currentIndex === images.length - 1}
              aria-label="Next image"
            >
              →
            </button>
          {/if}
        </div>

        <div class="mobile-footer">
          {#if thread.content}
            <div class="mobile-content" on:click={handleRichTextClick}>
              {#if parsedContent}
                {@html parsedContent}
              {:else}
                {thread.content.length > 60 ? thread.content.slice(0, 60) + "..." : thread.content}
              {/if}
            </div>
          {/if}

          <div class="mobile-actions">
            <button class="mobile-action-button">
              <img class="action-icon {isDarkMode && "dark-theme"}" src={Comment || "/placeholder.svg"} style="width: 20px; height: 20px; margin-top: 4px;" alt="Comment" />
              <span class="action-count">{thread.comments || 0}</span>
            </button>
            <button class="mobile-action-button" on:click={() => toggleRepost(thread!)} class:active={thread!.isReposted}>
              <img class="action-icon {(isDarkMode && !thread!.isReposted) && "dark-theme"}" src={thread!.isReposted ? RepostActive : Repost} style="width: 24px; height: 24px; margin-top: 4px;" alt="Retweet" />
              <span class="action-count">{thread.repost || 0}</span>
            </button>
            <button class="mobile-action-button" on:click={() => toggleLike(thread!)} class:active={thread!.isLiked}>
              <img class="action-icon {(isDarkMode && !thread!.isLiked) && "dark-theme"}" src={thread!.isLiked ? LikeActive : Like} style="width: 18px; height: 18px; margin-top: 4px;" alt="Like" />
              <span class="action-count">{thread.likes || 0}</span>
            </button>
            <button class="mobile-action-button" on:click={() => toggleBookmark(thread!)} class:active={thread!.isBookmarked}>
              <img class="action-icon {(isDarkMode && !thread!.isBookmarked) && "dark-theme"}" src={thread!.isBookmarked ? BookmarkActive : Bookmark} style="width: 16.5px; height: 16.5px; margin-top: 4px;" alt="Bookmark" />
            </button>
            <button class="mobile-action-button">
              <img class="action-icon {isDarkMode && "dark-theme"}" src={Share || "/placeholder.svg"} style="width: 18px; height: 18px; margin-top: 4px;" alt="Share" />
            </button>
          </div>
        </div>
      </div>
    {:else}
      <div class="modal-container">
        <div class="modal-header">
          <button class="close-button" on:click={closeModal}>✕</button>
        </div>

        <div class="modal-content">
          <div class="image-container">
            {#if images[currentIndex].endsWith('.mp4')}
              <video src={images[currentIndex]} controls>
                Your browser does not support the video tag.
              </video>
            {:else}
              <img src={images[currentIndex] || "/placeholder.svg"} alt="Full size media" />
            {/if}

            {#if images.length > 1}
              <button
                class="nav-button prev"
                on:click={prevImage}
                disabled={currentIndex === 0}
                aria-label="Previous image"
              >
                ←
              </button>
              <button
                class="nav-button next"
                on:click={nextImage}
                disabled={currentIndex === images.length - 1}
                aria-label="Next image"
              >
                →
              </button>
              <div class="image-counter">
                {currentIndex + 1} / {images.length}
              </div>
            {/if}
          </div>

          <div class="thread-container">
            <div class="thread-header">
              <div class="user-avatar">
                <img src={thread.user.profile_picture || "/placeholder.svg"} alt={thread.user.name} />
              </div>
              <div class="user-info">
                <div class="user-name-container">
                  <span class="user-name">{thread.user.name}</span>
                  {#if thread.user?.is_verified}
                    <img class="verified-badge" src={Verified} />
                  {/if}
                </div>
                <span class="user-handle">@{thread.user.username}</span>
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
                  <span class="stat-value">{thread.comments || 0}</span>
                </button>
                <button class="action-button" on:click={() => toggleRepost(thread!)} class:active={thread!.isReposted}>
                  <img class="action-icon {(isDarkMode && !thread!.isReposted) && "dark-theme"}" src={thread!.isReposted ? RepostActive : Repost || "/placeholder.svg"} style="width: 24px; height: 24px; margin-top: 4px;" alt="Retweet" />
                  <span class="stat-value" class:active={thread!.isReposted}>{thread.repost || 0}</span>
                </button>
                <button class="action-button" on:click={() => toggleLike(thread!)} class:active={thread!.isLiked}>
                  <img class="action-icon {(isDarkMode && !thread!.isLiked) && "dark-theme"}" src={thread!.isLiked ? LikeActive : Like || "/placeholder.svg"} style="width: 18px; height: 18px; margin-top: 4px;" alt="Like" />
                  <span class="stat-value" class:active={thread!.isLiked}>{thread.likes || 0}</span>
                </button>
                <button class="action-button" on:click={() => toggleBookmark(thread!)} class:active={thread!.isBookmarked}>
                  <img class="action-icon {(isDarkMode && !thread!.isBookmarked) && "dark-theme"}" src={thread!.isBookmarked ? BookmarkActive : Bookmark || "/placeholder.svg"} style="width: 16.5px; height: 16.5px; margin-top: 4px;" alt="Bookmark" />
                </button>
                <button class="action-button">
                  <img class="action-icon {isDarkMode && "dark-theme"}" src={Share || "/placeholder.svg"} style="width: 18px; height: 18px; margin-top: 4px;" alt="Share" />
                </button>
              </div>

              {#if scheduledPostTime}
                <div class="scheduled-time-banner">
                  <img src={Schedule || "/placeholder.svg"} alt="Schedule" class="schedule-icon {isDarkMode && "dark-theme"}" />
                  <span>{scheduledPostTime}</span>
                </div>
              {/if}
              <div class="reply-section">
                <div class="reply-avatar">
                  <img src={user?.profile_picture || "/placeholder.svg"} alt="Your avatar" />
                </div>
                <div class="reply-input-container" class:active={isReplyInputActive}>
                  {#if !isReplyInputActive}
                    <div class="reply-placeholder" on:click={activateReplyInput}>
                      Post your reply
                    </div>
                  {:else}
                    <textarea
                      class="reply-input"
                      placeholder="Post your reply"
                      bind:value={replyText}
                      autofocus
                      maxlength={MAX_CHARS + 10}
                    ></textarea>

                    {#if selectedImages.length > 0}
                      <ImagePreview
                        images={selectedImages}
                        onRemove={removeImage}
                      />
                    {/if}

                    {#if selectedGif}
                      <div class="gif-preview-container">
                        <img src={selectedGif || "/placeholder.svg"} alt="Selected GIF" />
                        <button class="remove-gif-btn" on:click={removeGif}>✕</button>
                      </div>
                    {/if}

                    <div class="reply-compose-tools">
                      <ComposeTools
                        {isDarkMode}
                        onGifClick={openGifModal}
                        onImageClick={openImagePicker}
                        onPollClick={openPollModal}
                        onScheduleClick={openScheduleModal}
                        onEmojiClick={toggleEmojiPicker}
                      />

                      <div class="post-button-container">
                        <Circular
                        textLength={replyText.length}
                        />
                      </div>

                      <button
                        class="reply-button"
                        disabled={!replyText.trim() && selectedImages.length === 0 && !selectedGif}
                        on:click={submitReply}
                      >
                        Reply
                      </button>
                    </div>

                    {#if showEmojiPicker}
                      <EmojiComponent
                        onClose={toggleEmojiPicker}
                        onSelect={emoji => {
                          replyText += emoji;
                        }}
                      />
                    {/if}
                  {/if}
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
                      openImageModal={changeModal}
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
            </div>
          </div>
        </div>
      </div>
    {/if}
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

  .dark-theme {
    filter: invert(1);
  }

  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.9);
    display: flex;
    justify-content: center;
    align-items: center;
    z-index: 1000;
  }

  .modal-container {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    max-width: 1350px;
    margin: 0 auto;
  }

  .modal-header {
    display: flex;
    justify-content: space-between;
    padding: 12px;
  }

  .close-button {
    background: none;
    border: none;
    color: white;
    font-size: 24px;
    cursor: pointer;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .close-button:hover {
    background-color: rgba(255, 255, 255, 0.1);
  }

  .modal-content {
    display: flex;
    flex: 1;
    overflow: hidden;
  }

  .image-container {
    flex: 1;
    position: relative;
    display: flex;
    justify-content: center;
    align-items: center;
    background-color: #000;
  }

  .image-container img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
  }

  .thread-container {
    width: 450px;
    background-color: var(--bg-primary, #000);
    color: var(--text-primary, #fff);
    overflow-y: auto;
    border-left: 1px solid var(--border-color, #2f3336);
  }

  .thread-header {
    display: flex;
    padding: 16px;
    border-bottom: 1px solid var(--border-color, #2f3336);
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-info {
    flex: 1;
  }

  .user-name-container {
    display: flex;
    align-items: center;
  }

  .user-name {
    font-weight: 700;
    font-size: 15px;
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
    margin-left: 4px;
  }

  .user-handle {
    color: var(--text-secondary, #71767b);
    font-size: 14px;
  }

  .thread-content {
    padding: 16px;
  }

  .thread-text {
    font-size: 17px;
    line-height: 1.3;
    margin-bottom: 12px;
    word-wrap: break-word;
  }

  .thread-time {
    color: var(--text-secondary, #71767b);
    font-size: 14px;
    margin-bottom: 16px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--border-color, #2f3336);
  }

  .stat-value {
    font-weight: 700;
    margin-right: 4px;
  }

  .thread-actions {
    display: flex;
    justify-content: space-between;
    padding: 12px 0;
    border-bottom: 1px solid var(--border-color, #2f3336);
  }

  .action-button {
    background: none;
    border: none;
    color: var(--text-secondary, #71767b);
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
    transition: color 0.2s;
  }

  .action-button:hover {
    transform: scale(1.1);
    color: var(--primary-color, #1d9bf0);
  }

  .action-icon {
    width: 20px;
    height: 20px;
  }

  .reply-section {
    display: flex;
    padding-top: 16px;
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
    display: flex;
    flex-direction: column;
  }

  .reply-placeholder {
    color: var(--text-secondary, #71767b);
    font-size: 15px;
    padding: 12px 0;
    cursor: text;
  }

  .reply-input {
    width: 100%;
    background: none;
    border: none;
    color: var(--text-primary, #fff);
    font-size: 15px;
    padding: 8px 0;
    margin-bottom: 8px;
    outline: none;
    resize: none;
    min-height: 80px;
  }

  .gif-preview-container {
    position: relative;
    margin-bottom: 12px;
    border-radius: 16px;
    overflow: hidden;
  }

  .gif-preview-container img {
    width: 100%;
    max-height: 300px;
    object-fit: cover;
  }

  .remove-gif-btn {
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

  .reply-compose-tools {
    display: flex;
    justify-content: space-between;
    align-items: center;
    border-top: 1px solid var(--border-color, #2f3336);
    padding-top: 8px;
  }

  .reply-button {
    background-color: var(--primary-color, #1d9bf0);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 6px 16px;
    font-weight: 700;
    font-size: 14px;
    cursor: pointer;
  }

  .reply-button:hover:not(:disabled) {
    background-color: #1a8cd8;
  }

  .reply-button:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .nav-button {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    background: rgba(0, 0, 0, 0.5);
    border: none;
    color: white;
    font-size: 24px;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .nav-button.prev {
    left: 16px;
  }

  .nav-button.next {
    right: 16px;
  }

  .nav-button:hover:not(:disabled) {
    background: rgba(0, 0, 0, 0.8);
  }

  .nav-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .image-counter {
    position: absolute;
    bottom: 16px;
    left: 50%;
    transform: translateX(-50%);
    background: rgba(0, 0, 0, 0.7);
    color: white;
    padding: 4px 8px;
    border-radius: 4px;
    font-size: 14px;
  }

  .mobile-modal {
    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    position: relative;
  }

  .mobile-header {
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    display: flex;
    justify-content: space-between;
    padding: 16px;
    z-index: 10;
  }

  .mobile-close-button, .mobile-more-button {
    background: none;
    border: none;
    color: white;
    font-size: 20px;
    cursor: pointer;
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .mobile-image-container {
    flex: 1;
    display: flex;
    justify-content: center;
    align-items: center;
    width: 100%;
    height: 100%;
    position: relative;
  }

  .mobile-image-container img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
  }

  .mobile-footer {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    background-color: rgba(0, 0, 0, 0.7);
    padding: 12px 16px;
  }

  .mobile-content {
    color: white;
    font-size: 14px;
    margin-bottom: 12px;
    padding-bottom: 8px;
    border-bottom: 1px solid rgba(255, 255, 255, 0.2);
  }

  .mobile-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }

  .mobile-action-button {
    background: none;
    border: none;
    color: white;
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
  }

  .action-count {
    color: white;
    font-size: 14px;
  }

  .post-button-container {
    margin-left: auto;
    margin-right: 10px;
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .replies-section {
    margin-top: 20px;
    border-top: 1px solid var(--border-color, #2f3336);
    padding-top: 16px;
  }

  .loading-spinner {
    text-align: center;
    padding: 20px;
    color: var(--text-secondary, #71767b);
  }
</style>