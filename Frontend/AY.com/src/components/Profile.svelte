<script lang="ts">
  import axios from "axios";
  import { onMount } from "svelte";
  import type { Thread, User, PollResult } from "../types/type";
  import ImageModal from "../components/modals/ImageModal.svelte";
  import ThreadItem from "../components/utils/ThreadItem.svelte";
  import ProfilePictureModal from "../components/modals/ProfilePictureModal.svelte";
  import EditProfileModal from "../components/modals/EditProfileModal.svelte";

  import AYLogo from "../assets/Dark_Logo_RemoveBG.png";
  import Verified from "../assets/Verified.png";
  import Placeholder from "../assets/Profile.png";
  import Back from "../assets/Back.png";
  import Follow from "../assets/Follow.png";
  import Unfollow from "../assets/Unfollow.png";
  import ThreadSkeleton from "./utils/ThreadSkeleton.svelte";

  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;
  export let isTablet: boolean = false;

  const currentUser: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!currentUser){
    window.location.href = "/";
  }

  let profileUser: User | null = null;
  let threads: Thread[] = [];
  let mediaItems: {threadId: string, url: string}[] = [];
  let currentTab: "posts" | "replies" | "likes" | "media" = "posts";
  let isLoading = true;
  let isFollowing = false;
  let isOwnProfile = false;
  let userId: string = "";

  let modalOpen = false;
  let currentThread: Thread | null = null;
  let currentImageIndex = 0;

  let profilePictureModalOpen = false;

  let editProfileModalOpen = false;

  onMount(async () => {
    const path = window.location.pathname;
    const match = path.match(/^\/profile\/([a-zA-Z0-9-]+)/);

    if (match) {
      userId = match[1];
      isOwnProfile = userId === currentUser?.id;

      await fetchProfileUser();
      await fetchTabContent(currentTab);
    } else {
      console.error("Invalid profile URL");
      window.location.href = "/";
    }
  });

  async function countFollower(userId: string){
    try {
      const response = await axios.get(`http://localhost:8080/count-follower/${userId}`);
      return response.data.follower || 0;
    } catch (error) {
      console.error("Error fetching follower count:", error);
      return 0;
    }
  }

  async function countFollowing(userId: string){
    try {
      const response = await axios.get(`http://localhost:8080/count-following/${userId}`);
      return response.data.following || 0;
    } catch (error) {
      console.error("Error fetching follower count:", error);
      return 0;
    }
  }

  async function fetchProfileUser() {
    try {
      isLoading = true;
      const response = await axios.get(`http://localhost:8080/get-user/${userId}`);
      profileUser = response.data.user;
      profileUser!.follower = await countFollower(userId);
      profileUser!.following = await countFollowing(userId);

      if (!isOwnProfile && currentUser) {
        try {
          await axios.get(`http://localhost:8080/check-follow/${currentUser.id}/${userId}`);
          isFollowing = true;
        } catch (error) {
          isFollowing = false;
        }
      }

      isLoading = false;
    } catch (error) {
      console.error("Error fetching profile user:", error);
      isLoading = false;
    }
  }

  async function fetchTabContent(tab: "posts" | "replies" | "likes" | "media") {
    isLoading = true;
    threads = [];
    mediaItems = [];

    try {
      let endpoint = "";

      switch (tab) {
        case "posts":
          endpoint = `http://localhost:8080/get-thread-user/${userId}`;
          break;
        case "replies":
          endpoint = `http://localhost:8080/get-user-reply/${userId}`;
          break;
        case "likes":
          endpoint = `http://localhost:8080/get-likes/${userId}`;
          break;
        case "media":
          endpoint = `http://localhost:8080/get-thread-user/${userId}`;
          break;
      }

      const response = await axios.get(endpoint);
      const fetchedThreads: Thread[] = response.data.thread || [];

      const processedThreads = await Promise.all(fetchedThreads.map(async thread => {
        return await processThread(thread);
      }));

      threads = processedThreads.sort((a, b) => {
        if (a.pinned && !b.pinned) return -1;
        if (!a.pinned && b.pinned) return 1;

        return new Date(b.created_at).getTime() - new Date(a.created_at).getTime();
      });

      if (tab === "media") {
        extractMediaFromThreads(threads);
      }

    } catch (error) {
      console.error(`Error fetching ${tab}:`, error);
    } finally {
      isLoading = false;
    }
  }

  async function processThread(thread: Thread): Promise<Thread> {
    try {
      if (!thread.user || !thread.user.id) {
        const userResponse = await axios.get(`http://localhost:8080/get-user/${thread.user_id}`);
        thread.user = userResponse.data.user;
      }

      const replyCount = await fetchReplyCount(thread.id);
      const repostCount = await fetchRepostCount(thread.id);
      const likeCount = await fetchLikeCount(thread.id);

      let isLiked = false;
      let isReposted = false;
      let isBookmarked = false;
      let isVoted = false;

      if (currentUser) {
        isLiked = await checkLike(thread.id);
        isReposted = await checkRepost(thread.id);
        isBookmarked = await checkBookmark(thread.id);

        if (thread.thread_type === "Poll" && thread.poll) {
          isVoted = await checkVote(thread.poll.id);
        }
      }

      let cleanedPollResult: PollResult[] = [];
      if (thread.thread_type === "Poll" && thread.poll_result) {
        cleanedPollResult = thread.poll_result.map(result => ({
          ...result,
          option: result.option.replace(/"/g, "")
        }));
      }

      return {
        ...thread,
        poll_result: cleanedPollResult,
        likes: likeCount,
        comments: replyCount,
        repost: repostCount,
        pinned: thread.pinned || false,
        isLiked,
        isReposted,
        isBookmarked,
        isVoted
      };
    } catch (error) {
      console.error("Error processing thread:", error);
      return thread;
    }
  }

  function extractMediaFromThreads(threads: Thread[]) {
    mediaItems = [];

    threads.forEach(thread => {
      if (thread.media_urls && thread.media_urls.length > 0) {
        thread.media_urls.forEach(url => {
          mediaItems.push({
            threadId: thread.id,
            url
          });
        });
      }
    });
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
      await axios.get(`http://localhost:8080/get-like/${currentUser?.id}/${threadId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function checkRepost(threadId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/get-repost/${currentUser?.id}/${threadId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function checkBookmark(threadId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/get-bookmark/${currentUser?.id}/${threadId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  async function checkVote(pollId: string): Promise<boolean> {
    try {
      await axios.get(`http://localhost:8080/check-vote/${currentUser?.id}/${pollId}`);
      return true;
    } catch (error) {
      return false;
    }
  }

  function changeTab(tab: "posts" | "replies" | "likes" | "media") {
    currentTab = tab;
    fetchTabContent(tab);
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

  function formatJoinDate(dateString: string): string {
    if (!dateString) return "";

    const date = new Date(dateString);
    const month = date.toLocaleString("default", { month: "long" });
    const year = date.getFullYear();

    return `${month} ${year}`;
  }

  function formatFollowerCount(count: number): string {
    if (!count) return "0";

    if (count >= 1000000) {
      return (count / 1000000).toFixed(1) + "M";
    } else if (count >= 1000) {
      return (count / 1000).toFixed(1) + "K";
    } else {
      return count.toString();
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

  function openProfilePictureModal() {
    if (profileUser) {
      profilePictureModalOpen = true;
    }
  }

  function closeProfilePictureModal() {
    profilePictureModalOpen = false;
  }

  function openEditProfileModal() {
    if (isOwnProfile && profileUser) {
      editProfileModalOpen = true;
    }
  }

  function closeEditProfileModal() {
    editProfileModalOpen = false;
  }

  function handleProfileUpdated() {
    fetchProfileUser();
  }

  async function sendNotification(thread: Thread, type: string) {
    let content: string = "";
    if(type == "like" || type == "repost"){
      content = `${currentUser?.username} has ${type}ed your thread`;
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
    if (!thread || !currentUser) return;

    try {
      if (thread.isLiked) {
        await axios.delete(`http://localhost:8080/remove-like-thread/${currentUser.id}/${thread.id}`);
        thread.isLiked = false;
        if (thread.likes && thread.likes > 0) thread.likes--;
      } else {
        await axios.post("http://localhost:8080/create-like", {
          user_id: currentUser.id,
          thread_id: thread.id
        });
        thread.isLiked = true;
        thread.likes = (thread.likes || 0) + 1;
        sendNotification(thread, "like");
      }
      threads = [...threads];

      if (currentTab === "likes") {
        fetchTabContent("likes");
      }
    } catch (error) {
      console.error("Error toggling like:", error);
    }
  }

  async function toggleRepost(thread: Thread) {
    if (!thread || !currentUser) return;

    try {
      if (thread.isReposted) {
        await axios.delete(`http://localhost:8080/remove-repost/${currentUser.id}/${thread.id}`);
        thread.isReposted = false;
        if (thread.repost && thread.repost > 0) thread.repost--;
      } else {
        await axios.post("http://localhost:8080/create-repost", {
          user_id: currentUser.id,
          thread_id: thread.id
        });
        thread.isReposted = true;
        thread.repost = (thread.repost || 0) + 1;
        sendNotification(thread, "repost");
      }
      threads = [...threads];
    } catch (error) {
      console.error("Error toggling repost:", error);
    }
  }

  async function toggleBookmark(thread: Thread) {
    if (!thread || !currentUser) return;

    try {
      if (thread.isBookmarked) {
        await axios.delete(`http://localhost:8080/remove-bookmark/${currentUser.id}/${thread.id}`);
        thread.isBookmarked = false;
      } else {
        await axios.post("http://localhost:8080/create-bookmark", {
          user_id: currentUser.id,
          thread_id: thread.id
        });
        thread.isBookmarked = true;
      }
      threads = [...threads];
    } catch (error) {
      console.error("Error toggling bookmark:", error);
    }
  }

  async function handleVote(thread: Thread, optionIndex: number) {
    if (!thread || !thread.poll || !currentUser) return;

    const option: string = thread.poll.poll_options[optionIndex];
    const pollId: string = thread.poll.id;

    try {
      await axios.post("http://localhost:8080/vote", {
        user_id: currentUser.id,
        poll_id: pollId,
        option: option
      });

      const updatedThread = await processThread(thread);

      const index = threads.findIndex(t => t.id === thread.id);
      if (index !== -1) {
        threads[index] = updatedThread;
        threads = [...threads];
      }
    } catch (error) {
      console.error("Error voting on poll:", error);
    }
  }

  function navigateToThread(threadId: string) {
    window.location.href = `/thread/${threadId}`;
  }

  async function toggleFollow() {
    if (!profileUser || !currentUser || isOwnProfile) return;

    try {
      if (isFollowing) {
        await axios.delete(`http://localhost:8080/unfollow/${currentUser.id}/${profileUser.id}`);
        isFollowing = false;
      } else {
        await axios.post("http://localhost:8080/follow", {
          follower_id: currentUser.id,
          followed_id: profileUser.id
        });
        isFollowing = true;
      }

      await fetchProfileUser();
    } catch (error) {
      console.error("Error toggling follow:", error);
    }
  }

  function goBack() {
    window.history.back();
  }

  let showReportModal = false;
  let reportReason = "";
  let isSubmittingReport = false;

  function openReportModal(e: MouseEvent) {
    e.stopPropagation();
    showReportModal = true;
    reportReason = "";
  }

  function closeReportModal() {
    showReportModal = false;
    reportReason = "";
    isSubmittingReport = false;
  }

  async function block(e: MouseEvent) {
    e.stopPropagation();
    const requestBody = {
      user_id: currentUser!.id,
      blocked_id: profileUser!.id
    };
    await axios.post("http://localhost:8080/block", requestBody)
    .then((response) => {
      if(response.data.success){
        window.location.href = "/";
      }
    })
    .catch((error) => {
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
    });
  }

  async function unblock(e: MouseEvent) {
    e.stopPropagation();
      const response = await axios.delete(`http://localhost:8080/unblock/${currentUser!.id}/${profileUser!.id}`);
      if(response.data.success){
        window.location.href = "/";
      }
  }

  async function report(e: MouseEvent) {
    if (!reportReason.trim()) {
      alert("Please provide a reason for reporting this user.");
      return;
    }

    isSubmittingReport = true;

    try {
      const response = await axios.post(`http://localhost:8080/create-report-request`, {
        reporter_id: currentUser!.id,
        reported_id: profileUser!.id,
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
</script>

<div class="profile">
  {#if isLoading && !profileUser}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading profile...</p>
    </div>
  {:else if !profileUser}
    <div class="not-found">
      <h2>User not found</h2>
      <p>The user you're looking for doesn't exist or has been removed.</p>
      <button class="back-button-large" on:click={goBack}>Go back</button>
    </div>
  {:else}
    <div class="profile-header">
      <div class="header-top">
        <button class="back-button" on:click={goBack}>
          <img class="back-img {isDarkMode && "dark-theme"}" src={Back} />
        </button>
        <div class="profile-title">
          <h1>{profileUser.name}</h1>
          <span class="post-count">{threads.length} posts</span>
        </div>
      </div>

      <div class="profile-banner">
        <img src={profileUser.banner || AYLogo} alt="Profile banner" />
      </div>

      <div class="profile-info">
        <div class="profile-avatar" on:click={openProfilePictureModal}>
          <img src={profileUser.profile_picture || Placeholder} alt={profileUser.name} />
        </div>

        <div class="profile-actions">
          {#if isOwnProfile}
            <button class="edit-button" on:click={openEditProfileModal}>
              Edit profile
            </button>
          {:else}
            <button class="follow-button {isFollowing ? "following" : ""}" on:click={toggleFollow}>
              {isFollowing ? "Unfollow" : "Follow"}
            </button>
            <button class="follow-button" on:click={block}>
              Block
            </button>
            <button class="follow-button" on:click={openReportModal}>
              Report
            </button>
          {/if}
        </div>

        <div class="profile-name">
          {profileUser.name}
          {#if profileUser.is_verified}
            <img class="verified-badge" src={Verified} alt="Verified" />
          {/if}
          {#if profileUser.is_subscribed}
            <span class="premium-badge">Premium</span>
          {/if}
        </div>

        <div class="profile-handle">@{profileUser.username}</div>

        {#if profileUser.bio}
          <div class="profile-bio">{profileUser.bio}</div>
        {/if}

        <div class="profile-meta">
          <div class="profile-joined">
            <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="calendar-icon {isDarkMode ? "dark-theme" : ""}">
              <rect width="18" height="18" x="3" y="4" rx="2" ry="2" />
              <line x1="16" x2="16" y1="2" y2="6" />
              <line x1="8" x2="8" y1="2" y2="6" />
              <line x1="3" x2="21" y1="10" y2="10" />
            </svg>
            <span>Joined {formatJoinDate(profileUser.created_at)}</span>
          </div>
        </div>

        <div class="profile-stats">
          <div class="stat-item">
            <span class="stat-value">{formatFollowerCount(profileUser.following || 0)}</span>
            <span class="stat-label">Following</span>
          </div>
          <div class="stat-item">
            <span class="stat-value">{formatFollowerCount(profileUser.follower || 0)}</span>
            <span class="stat-label">Followers</span>
          </div>
        </div>
      </div>

      <div class="profile-tabs">
        <button
          class="tab {currentTab === "posts" ? "active" : ""}"
          on:click={() => changeTab("posts")}
        >
          Posts
        </button>
        <button
          class="tab {currentTab === "replies" ? "active" : ""}"
          on:click={() => changeTab("replies")}
        >
          Replies
        </button>
        <button
          class="tab {currentTab === "media" ? "active" : ""}"
          on:click={() => changeTab("media")}
        >
          Media
        </button>
        {#if isOwnProfile}
          <button
            class="tab {currentTab === "likes" ? "active" : ""}"
            on:click={() => changeTab("likes")}
          >
            Likes
          </button>
        {/if}
      </div>
    </div>

    <div class="profile-content">
      {#if isLoading}
        <ThreadSkeleton count={5} {isDarkMode} />
      {:else if currentTab === "media" && mediaItems.length === 0}
        <div class="empty-state">
          <h2>No media</h2>
          <p>When they post photos or videos, they will show up here.</p>
        </div>
      {:else if currentTab === "media" && mediaItems.length > 0}
        <div class="media-grid">
          {#each mediaItems as item}
            <div class="media-item" on:click={() => navigateToThread(item.threadId)}>
              <img src={item.url} alt="Media content" />
            </div>
          {/each}
        </div>
      {:else if threads.length === 0}
        <div class="empty-state">
          {#if currentTab === "posts"}
            <h2>No posts yet</h2>
            <p>When they post, their posts will show up here.</p>
          {:else if currentTab === "replies"}
            <h2>No replies yet</h2>
            <p>When they reply to a post, their replies will show up here.</p>
          {:else if currentTab === "likes"}
            <h2>No likes yet</h2>
            <p>Posts they like will show up here.</p>
          {/if}
        </div>
      {:else}
        <div class="threads-list">
          {#each threads as thread}
            <ThreadItem
              item={thread}
              {isDarkMode}
              user={currentUser}
              isReply={false}
              {navigateToThread}
              openImageModal={(thread, index) => openImageModal(thread, index)}
              toggleLike={(thread) => toggleLike(thread)}
              toggleRepost={(thread) => toggleRepost(thread)}
              toggleBookmark={(thread) => toggleBookmark(thread)}
              handleVote={(thread, optionIndex) => handleVote(thread, optionIndex)}
              {formatDate}
              on:deleteThread={() => {
                fetchTabContent(currentTab);
              }}
              on:pinThread={() => {
                fetchTabContent(currentTab);
              }}
            />
          {/each}
        </div>
      {/if}
    </div>
  {/if}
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
    on:updateThread={() => {
      fetchTabContent(currentTab);
    }}
  />
{/if}

{#if profilePictureModalOpen && profileUser}
  <ProfilePictureModal
    isOpen={profilePictureModalOpen}
    user={profileUser}
    {isDarkMode}
    onClose={closeProfilePictureModal}
  />
{/if}

{#if editProfileModalOpen && profileUser}
  <EditProfileModal
    isOpen={editProfileModalOpen}
    user={profileUser}
    {isDarkMode}
    onClose={closeEditProfileModal}
    onProfileUpdated={handleProfileUpdated}
  />
{/if}

{#if showReportModal}
  <div class="modal-overlay" on:click={closeReportModal}>
    <div class="report-modal" on:click="{(e) => e.stopPropagation()}">
      <div class="modal-header">
        <h3>Report @{profileUser!.username}</h3>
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
  .back-img{
    width: 20px;
    height: 20px;
    color: var(--text-primary);
  }

  .dark-theme {
    filter: invert(1);
  }

  .profile {
    width: 100%;
    background-color: var(--bg-primary);
  }

  .loading {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 40px 0;
    color: var(--text-secondary);
  }

  .loading-spinner {
    width: 30px;
    height: 30px;
    border: 3px solid var(--border-color);
    border-top-color: var(--primary-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .not-found {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 20px;
    text-align: center;
  }

  .not-found h2 {
    font-size: 24px;
    margin-bottom: 8px;
    color: var(--text-primary);
  }

  .not-found p {
    font-size: 15px;
    color: var(--text-secondary);
    margin-bottom: 24px;
  }

  .back-button-large {
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 10px 20px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .back-button-large:hover {
    background-color: #1a8cd8;
  }

  .profile-header {
    border-bottom: 1px solid var(--border-color);
  }

  .header-top {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    z-index: 10;
  }

  .back-button {
    background: none;
    border: none;
    cursor: pointer;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-right: 20px;
  }

  .back-button:hover {
    background-color: var(--hover-color);
  }

  .profile-title {
    display: flex;
    flex-direction: column;
  }

  h1 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .post-count {
    font-size: 13px;
    color: var(--text-secondary);
  }

  .profile-banner {
    width: 100%;
    height: 200px;
    overflow: hidden;
  }

  .profile-banner img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .profile-info {
    padding: 0 16px 16px;
    position: relative;
  }

  .profile-avatar {
    width: 134px;
    height: 134px;
    border-radius: 50%;
    overflow: hidden;
    border: 4px solid var(--bg-primary);
    margin-top: -70px;
    margin-bottom: 12px;
    cursor: pointer;
    transition: opacity 0.2s;
  }

  .profile-avatar:hover {
    opacity: 0.9;
  }

  .profile-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .profile-actions {
    position: absolute;
    top: 16px;
    right: 16px;
  }

  .edit-button, .follow-button {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .edit-button:hover {
    background-color: var(--hover-color);
  }

  .follow-button {
    background-color: var(--text-primary);
    color: var(--bg-primary);
    border: none;
  }

  .follow-button:hover {
    background-color: var(--text-secondary);
  }

  .follow-button.following {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .follow-button.following:hover {
    background-color: rgba(255, 0, 0, 0.1);
    border-color: rgba(255, 0, 0, 0.3);
    color: #ff0000;
  }

  .profile-name {
    font-size: 20px;
    font-weight: 700;
    display: flex;
    align-items: center;
    margin-bottom: 4px;
  }

  .verified-badge {
    width: 16px;
    height: 16px;
    margin-left: 4px;
  }

  .premium-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background-color: #f9a825;
    color: black;
    border-radius: 9999px;
    font-size: 12px;
    font-weight: 700;
    padding: 2px 8px;
    margin-left: 8px;
  }

  .profile-handle {
    font-size: 15px;
    color: var(--text-secondary);
    margin-bottom: 12px;
  }

  .profile-bio {
    font-size: 15px;
    margin-bottom: 12px;
    line-height: 1.4;
  }

  .profile-meta {
    display: flex;
    gap: 16px;
    font-size: 15px;
    color: var(--text-secondary);
    margin-bottom: 12px;
  }

  .profile-joined {
    display: flex;
    align-items: center;
    gap: 4px;
  }

  .calendar-icon {
    color: var(--text-secondary);
  }

  .profile-stats {
    display: flex;
    gap: 20px;
  }

  .stat-item {
    display: flex;
    gap: 4px;
    text-decoration: none;
    color: var(--text-secondary);
  }

  .stat-value {
    color: var(--text-primary);
    font-weight: 700;
  }

  .profile-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
  }

  .tab {
    flex: 1;
    height: 53px;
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

  .tab.active:after {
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

  .profile-content {
    min-height: 300px;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 20px;
    text-align: center;
  }

  .empty-state h2 {
    font-size: 24px;
    margin-bottom: 8px;
    color: var(--text-primary);
  }

  .empty-state p {
    font-size: 15px;
    color: var(--text-secondary);
  }

  .threads-list {
    display: flex;
    flex-direction: column;
  }

  .media-grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 2px;
    padding: 2px;
  }

  .media-item {
    aspect-ratio: 1/1;
    overflow: hidden;
    cursor: pointer;
    position: relative;
  }

  .media-item:hover::after {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.2);
  }

  .media-item img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  @media (max-width: 768px) {
    .header-top {
      padding: 10px 12px;
    }

    h1 {
      font-size: 18px;
    }

    .profile-banner {
      height: 150px;
    }

    .profile-avatar {
      width: 80px;
      height: 80px;
      margin-top: -40px;
    }

    .profile-name {
      font-size: 18px;
    }

    .profile-bio {
      font-size: 14px;
    }

    .tab {
      height: 48px;
      font-size: 14px;
    }

    .media-grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  @media (max-width: 480px) {
    .profile-actions {
      position: relative;
      top: 0;
      right: 0;
      margin-top: 12px;
      display: flex;
      justify-content: flex-end;
    }

    .media-grid {
      grid-template-columns: repeat(3, 1fr);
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
