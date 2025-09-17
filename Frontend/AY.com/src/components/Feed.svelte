<script lang="ts">
  import axios from "axios";
  import type { Post, Thread, User, PollResult, Community } from "../types/type";
  import ImageModal from "./modals/ImageModal.svelte";
  import ScheduleModal from "./modals/ScheduleModal.svelte";

  import Schedule from "../assets/Schedule.png";
  import Placeholder from "../assets/Profile.png";
  import Verified from "../assets/Verified.png";
  import Globe from "../assets/Globe_Blue.png";
  import Follow from "../assets/Follow_Blue.png";

  import Circular from "./utils/Circular.svelte";
  import EmojiComponent from "./utils/Emoji.svelte";
  import ImagePreview from "./utils/ImagePreview.svelte";
  import ComposeTools from "./utils/ComposeTools.svelte";
  import PollCreation from "./utils/PollCreation.svelte";
  import { stopPropagation } from "svelte/legacy";
  import { onMount } from "svelte";
  import ThreadItem from "./utils/ThreadItem.svelte";
  import ThreadSkeleton from "./utils/ThreadSkeleton.svelte";

  export let posts: Post[];
  export let isDarkMode: boolean;
  export let isMobile: boolean;
  export let isTablet: boolean;
  let isLoading = true;

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!user){
    window.location.href = "/";
  }

  let newPostText = "";

  let modalOpen = false;
  let currentThread: Thread | null = null;
  let currentImageIndex = 0;

  let showImagePicker = false;
  let showGifModal = false;
  let showPollModal = false;
  let showEmojiPicker = false;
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

  function openImageModal(thread: Thread, index: number) {
    currentThread = thread;
    currentImageIndex = index;
    modalOpen = true;
  }

  function closeImageModal() {
    modalOpen = false;
    currentThread = null;
  }

  function openPollModal() {
    showPollModal = true;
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

  function toggleReplyPermissionMenu() {
    showReplyPermissionMenu = !showReplyPermissionMenu;
  }

  function setReplyPermission(permission: ReplyPermission) {
    replyPermission = permission;
    showReplyPermissionMenu = false;
  }

  const MAX_CHARS = 200;
  let charsRemaining = MAX_CHARS;
  let charPercentage = 0;
  let isNearLimit = false;
  let isOverLimit = false;
  $: charsRemaining = MAX_CHARS - newPostText.length;
  $: charPercentage = (newPostText.length / MAX_CHARS) * 100;
  $: isNearLimit = charsRemaining <= 20;
  $: isOverLimit = charsRemaining < 0;

  async function fetchUserById(userId: string): Promise<User> {
    try {
      const response = await axios.get(`http://localhost:8080/get-user/${userId}`);
      return response.data.user;
    } catch (error) {
      console.error("Error fetching user:", error);
      return user!;
    }
  }

  async function fetchLikeCount(threadId: string): Promise<number> {
    try {
      const response = await axios.get(`http://localhost:8080/get-like-count-thread/${threadId}`);
      return response.data.like || 0;
    } catch (error) {
      return 0;
    }
  }

  async function fetchReplyCount(threadId: string): Promise<number> {
    try {
      const response = await axios.get(`http://localhost:8080/get-reply-count/${threadId}`);
      return response.data.comment || 0;
    } catch (error) {
      return 0;
    }
  }

  async function fetchRepostCount(threadId: string): Promise<number> {
    try {
      const response = await axios.get(`http://localhost:8080/get-repost-count/${threadId}`);
      return response.data.repost || 0;
    } catch (error) {
      return 0;
    }
  }

  async function checkLike(threadId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/get-like/${user?.id}/${threadId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function checkRepost(threadId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/get-repost/${user?.id}/${threadId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function checkBookmark(threadId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/get-bookmark/${user?.id}/${threadId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function checkVote(pollId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/check-vote/${user?.id}/${pollId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  let threads: Thread[] = [];

  async function fetchThreads(): Promise<Thread[]> {
    try {
      isLoading = true;
      const response = await axios.get("http://localhost:8080/get-thread");
      console.log("Response Data:", response.data);
      const threads: Thread[] = response.data.thread;
      console.log("Fetched Threads:", threads);

      const cleanedThreads = await Promise.all(threads.map(async thread => {
        const user = await fetchUserById(thread.user_id);
        const replyCount = await fetchReplyCount(thread.id);
        const repostCount = await fetchRepostCount(thread.id);
        const likeCount = await fetchLikeCount(thread.id);
        const isLiked = await checkLike(thread.id);
        const isReposted = await checkRepost(thread.id);
        const isBookmarked = await checkBookmark(thread.id);
        let isVoted: boolean = false;

        let cleanedPollResult: PollResult[] = [];

        if(thread.thread_type == "Poll"){
          isVoted = await checkVote(thread.poll.id);
          cleanedPollResult = thread.poll_result.map(result => ({
            ...result,
            option: result.option.replace(/"/g, "")
          }));
        }

        return {
          ...thread,
          user: user,
          poll_result: cleanedPollResult,
          likes: likeCount,
          comments: replyCount,
          repost: repostCount,
          isLiked: isLiked,
          isReposted: isReposted,
          isBookmarked: isBookmarked,
          isVoted: isVoted,
        };
      }));
      isLoading = false;

      return cleanedThreads.sort((a, b) => {
        const aTime = new Date(a.created_at).getTime();
        const bTime = new Date(b.created_at).getTime();
        return bTime - aTime;
      });
    } catch (error) {
      console.error("Error fetching threads:", error);
      isLoading = false;
      return [];
    }
  }

  fetchThreads().then(cleanedThreads => {
    threads = cleanedThreads;
    filterBlock();
    filterThreadsByTab();
  });

  function formatDate(dateString: string): string {
    if (!dateString) return "";

    const date = new Date(dateString);
    const now = new Date();
    date.setHours(date.getHours() - 7); 
    const diffMs = now.getTime() - date.getTime();

    const seconds = Math.floor(diffMs / 1000);
    const minutes = Math.floor(diffMs / (1000 * 60));
    const hours = Math.floor(diffMs / (1000 * 60 * 60));
    const days = Math.floor(diffMs / (1000 * 60 * 60 * 24));
    const weeks = Math.floor(days / 7);
    const months = Math.floor(days / 30);
    const years = Math.floor(days / 365);

    if (seconds < 60) return `${seconds}s ago`;
    if (minutes < 60) return `${minutes}m ago`;
    if (hours < 24) return `${hours}h ago`;
    if (days < 7) return `${days}d ago`;
    if (weeks < 5) return `${weeks}w ago`;
    if (months < 12) return `${months}mo ago`;
    return `${years}y ago`;
  }

  async function handleVote(thread: Thread, optionIndex: number) {
    const option: string = thread.poll.poll_options[optionIndex];
    const pollId: string = thread.poll.id;

    await axios.post("http://localhost:8080/vote", {
      user_id: user?.id,
      poll_id: pollId,
      option: option
    });

    threads = [];
    fetchThreads().then(cleanedThreads => {
      threads = cleanedThreads;
      filterBlock();
      filterThreadsByTab();
    });
  }

  function clearSchedule() {
    scheduledPostTime = null;
    showScheduleModal = false;
  }

  function autoResizeTextarea() {
    const textarea = document.querySelector(".auto-resize-textarea");
    if (textarea) {
      textarea.style.height = "auto";
      textarea.style.height = textarea.scrollHeight + "px";
    }
  }

  $: if (newPostText !== undefined) {
    setTimeout(autoResizeTextarea, 0);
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
      content = `${user?.username} has ${type}ed you in their thread`;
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

  async function handleSubmit() {
    if (isOverLimit) return;
    if (!newPostText.trim() && selectedImages.length === 0 && selectedGif === null && !showPollModal) return;

    const formData = new FormData();

    formData.append("user_id", user!.id);
    formData.append("content", newPostText);
    if(user){
      formData.append("is_advertisement", "false");
    }else{
      formData.append("is_advertisement", "true");
    }

    if (selectedCommunity) {
      formData.append("community_id", selectedCommunity.id);
    }

    console.log("Selected Category:", selectedCategory);
    if (selectedCategory) {
      formData.append("categories", JSON.stringify(selectedCategory));
    }

    formData.append("reply_permission", replyPermission);
    if(showPollModal){
      formData.append("thread_type", "poll");
      formData.append("poll_options", JSON.stringify(pollOptions.filter(option => option.trim() !== "")));
      formData.append("poll_expire_at", getPollExpireAt(pollDays, pollHours, pollMinutes));
    }

    if(scheduledPostTime){
      formData.append("scheduled_post_at", convertToISODate(scheduledPostTime));
    }

    if (imageFile) {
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
      const mentionedUsers:  User[] = await checkMention(newPostText);
      mentionedUsers.forEach(user => {
        if(user.id != null && user.id != ""){
          sendMentionNotification(user, "mention");
        }
      });

      threads = [];
      fetchThreads().then(cleanedThreads => {
        threads = cleanedThreads;
        filterBlock();
        filterThreadsByTab();
      });
    }
    catch (error) {
      if (axios.isAxiosError(error)) {
          const message = `${error.response?.data?.message || "Unknown error"}. ${error.message}`;
          alert(message);
      } else {
          console.error("Unexpected error:", error);
          alert("An unexpected error occurred.");
      }
    }

    reset();
  }

  onMount(() => {
    const handlePostCreated = () => {
      threads = [];
      fetchThreads().then(cleanedThreads => {
        threads = cleanedThreads;
        filterBlock();
        filterThreadsByTab();
      });
    };

    window.addEventListener("post-created", handlePostCreated);
    fetchUserCommunities();

    return () => {
      window.removeEventListener("post-created", handlePostCreated);
    };
  });


  function reset(){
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
    selectedCommunity = null;
    selectedCategory = [""];
  }

  function openImagePicker() {
    showImagePicker = true;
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
      showImagePicker = false;
    };
    fileInput.click();
  }

  function removeImage(index: number) {
    selectedImages = selectedImages.filter((_, i) => i !== index);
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

  async function toggleLike(thread: Thread) {
    if (!thread || !user) return;

    try {
      if (thread.isLiked) {
        await axios.delete(`http://localhost:8080/remove-like-thread/${user.id}/${thread.id}`);
        thread.isLiked = false;
        if (thread.likes && thread.likes > 0) thread.likes--;
      } else {
        await axios.post("http://localhost:8080/create-like", {
          user_id: user.id,
          thread_id: thread.id
        });
        thread.isLiked = true;
        thread.likes = (thread.likes || 0) + 1;
        await sendNotification(thread, "like");
      }
      fetchThreads().then(cleanedThreads => {
        threads = cleanedThreads;
        filterBlock();
        filterThreadsByTab();
      });
    } catch (error) {
      console.error("Error toggling like:", error);
    }
  }

  async function toggleRepost(thread: Thread) {
    if (!thread || !user) return;

    try {
      if (thread.isReposted) {
        await axios.delete(`http://localhost:8080/remove-repost/${user.id}/${thread.id}`);
        thread.isReposted = false;
        if (thread.repost && thread.repost > 0) thread.repost--;
      } else {
        await axios.post("http://localhost:8080/create-repost", {
          user_id: user.id,
          thread_id: thread.id
        });
        thread.isReposted = true;
        thread.repost = (thread.repost || 0) + 1;
        await sendNotification(thread, "repost");
      }
      fetchThreads().then(cleanedThreads => {
        threads = cleanedThreads;
        filterBlock();
        filterThreadsByTab();
      });
    } catch (error) {
      console.error("Error toggling repost:", error);
    }
  }

  async function toggleBookmark(thread: Thread) {
    if (!thread || !user) return;

    try {
      if (thread.isBookmarked) {
        await axios.delete(`http://localhost:8080/remove-bookmark/${user.id}/${thread.id}`);
        thread.isBookmarked = false;
      } else {
        await axios.post("http://localhost:8080/create-bookmark", {
          user_id: user.id,
          thread_id: thread.id
        });
        thread.isBookmarked = true;
      }
      fetchThreads().then(cleanedThreads => {
        threads = cleanedThreads;
        filterBlock();
        filterThreadsByTab();
      });
    } catch (error) {
      console.error("Error toggling bookmark:", error);
    }
  }

  function handleThreadUpdate() {
    fetchThreads().then(cleanedThreads => {
      threads = cleanedThreads;
      filterBlock();
      filterThreadsByTab();
    });
  }

  function navigateToThread(threadId: string) {
    window.location.href = `/thread/${threadId}`;
  }

  let currentTab: "for-you" | "following" = "for-you";
  let filteredThreads: Thread[] = [];

  async function checkFollow(userId: string, threadUserId: string): Promise<boolean> {
    if(userId === threadUserId) return false;
    try {
      await axios.get(`http://localhost:8080/check-follow/${userId}/${threadUserId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function filterThreadsByTab() {
    console.log("Filtered threads");
    if (currentTab === "for-you") {
      filteredThreads = filteredThreads;
    } else if (currentTab === "following" && user) {
      const followingThreads = [];
      console.log("Following threads");

      for (const thread of filteredThreads) {
        if (thread.user && thread.user.id) {
          const isFollowing = await checkFollow(user.id, thread.user.id);
          console.log("IsFollowing", isFollowing);
          if (isFollowing) {
            followingThreads.push(thread);
          }
        }
      }
      console.log("Following Threads:", followingThreads);

      filteredThreads = followingThreads;
    }
  }

  async function checkBlock(userId: string, blockedId: string) {
    console.log("UserID: ", userId, "BlockedID: ", blockedId);
    try{
      await axios.get(`http://localhost:8080/check-block/${userId}/${blockedId}`);
      return true;
    }catch (error) {
      return false;
    }
  }

  async function filterBlock() {
    const notBlockThread = [];
    console.log("Threads:", threads);

    for (const thread of threads) {
      const isBlocked = await checkBlock(user!.id, thread.user.id);
      if (!isBlocked) {
        notBlockThread.push(thread);
      }
    }

    filteredThreads = notBlockThread;
  }

  function changeTab(tab: "for-you" | "following") {
    currentTab = tab;
    if (tab === "following") {
      filterThreadsByTab();
    } else {
      handleThreadUpdate();
    }
  }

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

<div class="feed">
  {#if !isMobile}
  <div class="feed-header">
    <div class="tabs">
      <button
        class="tab {currentTab === "for-you" ? "active" : ""}"
        on:click={() => changeTab("for-you")}
      >
        For you
      </button>
      <button
        class="tab {currentTab === "following" ? "active" : ""}"
        on:click={() => changeTab("following")}
      >
        Following
      </button>
    </div>
  </div>

  <div class="compose-post">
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
          class="auto-resize-textarea"
          rows="1"
          maxlength={MAX_CHARS + 10}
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
          <img class="permission-icon" src={replyPermissionOptions.find(opt => opt.value === replyPermission)?.icon} />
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
                <img class="reply-option-icon" src={option.icon} />
                <span>{option.label}</span>
                {#if replyPermission === option.value}
                  <span class="check-icon">✓</span>
                {/if}
              </button>
            {/each}
          </div>
        {/if}

        <div class="compose-actions">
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
          </div>

          {#if isMobile}
            <button class="schedule-button" on:click={openScheduleModal}>Schedule</button>
          {:else}
            <button
              class="post-button"
              disabled={!newPostText.trim() && selectedImages.length === 0 && selectedGif === null && !showPollModal}
              on:click={handleSubmit}
            >
              {scheduledPostTime ? "Schedule" : "Post"}
            </button>
          {/if}
        </div>
      </div>
    </div>
  </div>
  {/if}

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

  <div class="posts-list">
    {#if isLoading}
      <ThreadSkeleton count={10} {isDarkMode} />
    {:else if filteredThreads.length === 0}
      <div class="empty-state">
        {#if currentTab === "following"}
          <p>Follow some accounts to see their posts here.</p>
        {:else}
          <p>No posts to display.</p>
        {/if}
      </div>
    {:else}
      {#each filteredThreads as thread}
        <ThreadItem
          item={thread}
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
</div>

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

{#if showEmojiPicker}
  <div class="modal-overlay" on:click={closeEmojiPicker}>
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

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 20px;
    text-align: center;
    color: var(--text-secondary);
  }

  .auto-resize-textarea {
    width: 100%;
    border: none;
    background: none;
    color: var(--text-primary);
    font-size: 17px;
    resize: none;
    outline: none;
    padding: 12px 0;
    overflow: hidden;
    min-height: 56px;
  }

  .dark-theme{
    filter: invert(1);
  }

  .feed {
    width: 100%;
    background-color: var(--bg-primary);
  }

  .feed-header {
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    z-index: 10;
    border-bottom: 1px solid var(--border-color);
  }

  .tabs {
    display: flex;
    height: 53px;
  }

  .tab {
    flex: 1;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 15px;
    font-weight: 500;
    cursor: pointer;
    position: relative;
    transition: background-color 0.2s;
  }

  .tab:hover {
    background-color: var(--hover-color);
  }

  .tab.active::after {
    content: '';
    position: absolute;
    bottom: 0;
    left: 50%;
    transform: translateX(-50%);
    width: 56px;
    height: 4px;
    background-color: var(--primary-color);
    border-radius: 9999px;
  }

  .compose-post {
    display: flex;
    flex-direction: column;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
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
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .compose-input {
    flex: 1;
  }

  textarea {
    width: 100%;
    border: none;
    background: none;
    color: var(--text-primary);
    font-size: 17px;
    resize: none;
    outline: none;
    padding: 12px 0;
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
    display: flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    color: white;
    border-radius: 50%;
    font-size: 12px;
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
    display: flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    color: white;
    border-radius: 50%;
    margin-right: 12px;
    font-size: 16px;
  }

  .check-icon {
    margin-left: auto;
    color: var(--primary-color);
  }

  .compose-actions {
    display: flex;
    align-items: center;
    margin-top: 12px;
    border-top: 1px solid var(--border-color);
    padding-top: 12px;
  }


  .post-button, .schedule-button {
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

  .post-button:hover:not(:disabled), .schedule-button:hover {
    background-color: #1a8cd8;
  }

  .post-button:disabled {
    opacity: 0.5;
    cursor: default;
  }

  .posts-list {
    display: flex;
    flex-direction: column;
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

  .post-button-container {
    margin-left: auto;
    margin-right: 10px;
    display: flex;
    align-items: center;
    gap: 12px;
  }

  @media (max-width: 768px) {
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