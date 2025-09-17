<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import axios from "axios";
  import type { Thread, User, PollResult } from "../types/type";
  import ImageModal from "./modals/ImageModal.svelte";
  import Back from "../assets/Back.png";

  import ThreadItem from "./utils/ThreadItem.svelte";
  import ThreadSkeleton from "./utils/ThreadSkeleton.svelte";

  export let isDarkMode: boolean = true;
  export let isMobile: boolean = false;
  export let isTablet: boolean = false;

  const dispatch = createEventDispatcher();

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!user){
    window.location.href = "/";
  }

  let modalOpen = false;
  let currentThread: Thread | null = null;
  let currentImageIndex = 0;
  let bookmarkedThreads: Thread[] = [];
  let isLoading = true;
  let searchQuery = "";

  function openImageModal(thread: Thread, index: number) {
    currentThread = thread;
    currentImageIndex = index;
    modalOpen = true;
  }

  function closeImageModal() {
    modalOpen = false;
    currentThread = null;
  }

  async function fetchUserById(userId: string): Promise<User> {
    try {
      const response = await axios.get(`http://localhost:8080/get-user/${userId}`);
      return response.data.user;
    } catch (error) {
      console.error("Error fetching user:", error);
      const user: User = {
        id: "",
        name: "",
        username: "",
        email: "",
        gender: "",
        profile_picture: "",
        banner: "",
        date_of_birth: "",
        is_verified: false,
        is_active: false,
        is_banned: false,
        is_private: false,
        bio: "",
        created_at: "",
        is_subscribed: false,
      };

      return user;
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

  async function fetchBookmarks(): Promise<Thread[]> {
    try {
      isLoading = true;
      const response = await axios.get(`http://localhost:8080/get-bookmarks/${user?.id}`);
      console.log("Bookmarks response:", response.data);

      if (!response.data.thread || !Array.isArray(response.data.thread)) {
        console.error("Invalid bookmarks data format:", response.data);
        return [];
      }

      const threads: Thread[] = response.data.thread;
      console.log("Threads:", threads);

      const cleanedThreads = await Promise.all(threads.map(async thread => {
        const threadUser = await fetchUserById(thread.user_id);
        const replyCount = await fetchReplyCount(thread.id);
        const repostCount = await fetchRepostCount(thread.id);
        const likeCount = await fetchLikeCount(thread.id);
        const isLiked = await checkLike(thread.id);
        const isReposted = await checkRepost(thread.id);
        const isBookmarked = true;

        let cleanedPollOptions: string[] = [];
        let cleanedPollResult: PollResult[] = [];

        if(thread.thread_type === "Poll" && thread.poll.poll_options){
          cleanedPollOptions = thread.poll.poll_options.map(option =>
            typeof option === "string" ? option.replace(/"/g, "") : option
          );

          if (thread.poll_result) {
            cleanedPollResult = thread.poll_result.map(result => ({
              ...result,
              option: typeof result.option === "string" ? result.option.replace(/"/g, "") : result.option
            }));
          }
        }

        return {
          ...thread,
          user: threadUser,
          poll_options: cleanedPollOptions,
          poll_result: cleanedPollResult,
          likes: likeCount,
          comments: replyCount,
          repost: repostCount,
          isLiked: isLiked,
          isReposted: isReposted,
          isBookmarked: isBookmarked,
        };
      }));
      console.log("Clean Thread", cleanedThreads);
      return cleanedThreads;
    } catch (error) {
      console.error("Error fetching bookmarks:", error);
      return [];
    } finally {
      isLoading = false;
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

  function calculateTimeLeft(expireAt: string): string {
    if (!expireAt) return "";

    const now = new Date();
    const utcOffset = 7 * 60;
    const expireTime = new Date(expireAt);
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

  async function handleVote(thread: Thread, optionIndex: number) {
    const option: string = thread.poll.poll_options[optionIndex];
    const pollId: string = thread.poll.id;

    await axios.post("http://localhost:8080/vote", {
      user_id: user?.id,
      poll_id: pollId,
      option: option
    });

    fetchBookmarks().then(threads => {
      bookmarkedThreads = threads;
    });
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
        sendNotification(thread, "like");
      }
      bookmarkedThreads = [...bookmarkedThreads];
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
        sendNotification(thread, "repost");
      }
      bookmarkedThreads = [...bookmarkedThreads];
    } catch (error) {
      console.error("Error toggling repost:", error);
    }
  }

  async function toggleBookmark(thread: Thread) {
    if (!thread || !user) return;

    try {
      await axios.delete(`http://localhost:8080/remove-bookmark/${user.id}/${thread.id}`);
      bookmarkedThreads = bookmarkedThreads.filter(t => t.id !== thread.id);
    } catch (error) {
      console.error("Error removing bookmark:", error);
    }
  }

  function navigateToThread(threadId: string) {
    window.location.href = `/thread/${threadId}`;
  }

  function goBack() {
    window.history.back();
  }

  function handleSearch() {
    if (!searchQuery.trim()) {
      fetchBookmarks().then(threads => {
        bookmarkedThreads = threads;
      });
      return;
    }

    const filteredThreads = bookmarkedThreads.filter(thread =>
      thread.content.toLowerCase().includes(searchQuery.toLowerCase()) ||
      thread.user.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      thread.user.username.toLowerCase().includes(searchQuery.toLowerCase())
    );

    bookmarkedThreads = filteredThreads;
  }

  fetchBookmarks().then(threads => {
    bookmarkedThreads = threads;
  });
</script>

<div class="bookmarks">
  <div class="bookmarks-header">
    <div class="header-content">
      <button class="back-button" on:click={goBack}>
        <img class="back-img {isDarkMode && "dark-theme"}" src={Back} />
      </button>
      <h1>Bookmarks</h1>
    </div>
    <div class="search-container">
      <input
        type="text"
        placeholder="Search Bookmarks"
        bind:value={searchQuery}
        on:input={handleSearch}
        class="search-input"
      />
    </div>
  </div>

  <div class="bookmarks-list">
    {#if isLoading}
      <ThreadSkeleton count={5} {isDarkMode} />
    {:else if bookmarkedThreads.length === 0}
      <div class="empty-state">
        <h2>You haven't added any Bookmarks yet</h2>
        <p>When you do, they'll show up here.</p>
      </div>
    {:else}
      {#each bookmarkedThreads as thread}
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
  />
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

  .bookmarks {
    width: 100%;
    background-color: var(--bg-primary);
  }

  .bookmarks-header {
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    z-index: 10;
    border-bottom: 1px solid var(--border-color);
    padding: 0 16px;
  }

  .header-content {
    display: flex;
    align-items: center;
    height: 53px;
  }

  .back-button {
    background: none;
    border: none;
    cursor: pointer;
    margin-right: 20px;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
  }

  .back-button:hover {
    background-color: var(--hover-color);
  }

  h1 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .search-container {
    padding: 8px 0 12px;
  }

  .search-input {
    width: 100%;
    padding: 12px 16px;
    border-radius: 9999px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 15px;
  }

  .search-input:focus {
    outline: none;
    border-color: var(--primary-color);
    background-color: var(--bg-primary);
  }

  .bookmarks-list {
    display: flex;
    flex-direction: column;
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

  @media (max-width: 768px) {
    .bookmarks-header {
      padding: 0 12px;
    }

    .header-content {
      height: 48px;
    }

    h1 {
      font-size: 18px;
    }

    .search-container {
      padding: 6px 0 10px;
    }

    .search-input {
      padding: 10px 14px;
      font-size: 14px;
    }

    .empty-state h2 {
      font-size: 20px;
    }

    .empty-state p {
      font-size: 14px;
    }
  }
</style>