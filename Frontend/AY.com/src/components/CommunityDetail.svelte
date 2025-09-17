<script lang="ts">
  import { onMount } from "svelte";
  import axios from "axios";
  import type { User, Thread, Community, Participant } from "../types/type";
  import ThreadItem from "./utils/ThreadItem.svelte";
  import ImageModal from "./modals/ImageModal.svelte";
  import ThreadSkeleton from "./utils/ThreadSkeleton.svelte";

  import AyLogo from "../assets/Dark_Logo_RemoveBG.png";
  import Back from "../assets/Back.png";
  import Verified from "../assets/Verified.png";

  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;
  export let isTablet: boolean = false;

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if (!user) {
    window.location.href = "/";
  }

  let communityId: string = "";
  onMount(() => {
    const path = window.location.pathname;
    const match = path.match(/^\/community\/([a-zA-Z0-9-]+)/);

    if (match) {
      communityId = match[1];
      fetchCommunity();
      fetchCommunityParticipants();
      fetchThreads(currentTab);
    } else {
      console.error("Invalid community URL");
    }
  });

  let community: Community | null = null;
  let participants: Participant[] = [];
  let threads: Thread[] = [];
  let mediaItems: {threadId: string, url: string}[] = [];
  let topMembers: User[] = [];
  let moderators: Participant[] = [];
  const joinRequests: Participant[] = [];

  type Tab = "top" | "latest" | "media" | "about" | "manage";
  let currentTab: Tab = "top";
  let isLoading = true;
  let isJoining = false;
  let isUserJoined = false;
  let isUserCreator = false;
  let isUserModerator = false;

  let modalOpen = false;
  let currentThread: Thread | null = null;
  let currentImageIndex = 0;
  let showMembersModal = false;
  let membersModalTab: "members" | "moderators" = "members";

  let membersPerPage = 25;
  let currentMembersPage = 1;
  let memberSearchQuery = "";
  let filteredParticipants: Participant[] = [];

  async function fetchCommunity() {
    try {
      isLoading = true;
      const response = await axios.get(`http://localhost:8080/get-community/${communityId}`);
      community = response.data.community;

      if (community && user) {
        isUserCreator = community.user_id === user.id;
        checkUserJoined();
      }

      isLoading = false;
    } catch (error) {
      console.error("Error fetching community:", error);
      isLoading = false;
    }
  }

  async function fetchCommunityParticipants() {
    try {
      const response = await axios.get(`http://localhost:8080/get-all-community-participants/${communityId}`);
      const rawParticipants = response.data.participants || [];

      participants = await Promise.all(
        rawParticipants.map(async (participant: Participant) => {
          try {
            const userResponse = await axios.get(`http://localhost:8080/get-user/${participant.user_id}`);
            return {
              ...participant,
              user: userResponse.data.user
            };
          } catch (error) {
            console.error(`Error fetching user ${participant.user_id}:`, error);
            return participant;
          }
        })
      );

      console.log("Participants", participants)
      moderators = participants.filter(p => p.role === "Admin" || p.role === "Creator");
      console.log("Moderators", moderators)

      const regularMembers = participants.filter(p => p.role === "Member" && p.user);
      topMembers = regularMembers
        .map(p => p.user!)
        .sort((a, b) => (b.follower || 0) - (a.follower || 0))
        .slice(0, 3);

      if (user) {
        isUserModerator = moderators.some(mod => mod.user_id === user.id);
      }

      applyMembersFilter();
    } catch (error) {
      console.error("Error fetching community participants:", error);
    }
  }

  async function fetchThreads(tab: Tab) {
    try {
      isLoading = true;
      threads = [];
      mediaItems = [];

      const response = await axios.get("http://localhost:8080/get-thread");
      let fetchedThreads: Thread[] = response.data.thread || [];

      fetchedThreads = fetchedThreads.filter(thread =>
        thread.posted_in_community_id === communityId
      );

      const processedThreads = await Promise.all(
        fetchedThreads.map(async thread => {
          return await processThread(thread);
        })
      );

      if (tab === "top") {
        threads = processedThreads.sort((a, b) => (b.likes || 0) - (a.likes || 0));
      } else if (tab === "latest") {
        threads = processedThreads.sort((a, b) =>
          new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
        );
      } else if (tab === "media") {
        const mediaThreads = processedThreads.filter(
          thread => thread.media_urls && thread.media_urls.length > 0
        );
        threads = mediaThreads;
        extractMediaFromThreads(mediaThreads);
      }

      isLoading = false;
    } catch (error) {
      console.error(`Error fetching threads for ${tab} tab:`, error);
      isLoading = false;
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

  async function processThread(thread: Thread): Promise<Thread> {
    try {
      if (!thread.user || !thread.user.id) {
        const userResponse = await axios.get(`http://localhost:8080/get-user/${thread.user_id}`);
        thread.user = userResponse.data.user;
      }

      const replyCount = await fetchReplyCount(thread.id);
      const repostCount = await fetchRepostCount(thread.id);
      const likeCount = await fetchLikeCount(thread.id);
      const isVoted = await checkVote(thread.poll.id);

      let isLiked = false;
      let isReposted = false;
      let isBookmarked = false;

      if (user) {
        isLiked = await checkLike(thread.id);
        isReposted = await checkRepost(thread.id);
        isBookmarked = await checkBookmark(thread.id);
      }

      return {
        ...thread,
        likes: likeCount,
        comments: replyCount,
        repost: repostCount,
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

  async function checkUserJoined() {
    try {
      await axios.get(`http://localhost:8080/get-community-participant/${communityId}/${user!.id}`);
      isUserJoined = true;
    } catch (error) {
      isUserJoined = false;
    }
  }

  function changeTab(tab: Tab) {
    currentTab = tab;
    fetchThreads(tab);
  }

  function changeMembersModalTab(tab: "members" | "moderators") {
    membersModalTab = tab;
    currentMembersPage = 1;
    applyMembersFilter();
  }

  function applyMembersFilter() {
    let filtered = [...participants];

    if (membersModalTab === "members") {
      filtered = filtered.filter(p => p.role === "Member");
    } else {
      filtered = filtered.filter(p => p.role === "Admin" || p.role === "Creator");
    }

    if (memberSearchQuery.trim()) {
      const query = memberSearchQuery.toLowerCase();
      filtered = filtered.filter(p =>
        p.user && (
          p.user.name.toLowerCase().includes(query) ||
          p.user.username.toLowerCase().includes(query)
        )
      );
    }

    filteredParticipants = filtered;
    console.log("Filtered Participants", filteredParticipants)
  }

  function handleMemberSearch(event: Event) {
    memberSearchQuery = (event.target as HTMLInputElement).value;
    currentMembersPage = 1;
    applyMembersFilter();
  }

  function changeMembersPerPage(event: Event) {
    membersPerPage = parseInt((event.target as HTMLSelectElement).value);
    currentMembersPage = 1;
    applyMembersFilter();
  }

  function getPaginatedMembers() {
    const startIndex = (currentMembersPage - 1) * membersPerPage;
    const endIndex = startIndex + membersPerPage;
    console.log("Paginated Members", filteredParticipants.slice(startIndex, endIndex))
    return filteredParticipants.slice(startIndex, endIndex);
  }

  function getTotalMembersPages() {
    return Math.ceil(filteredParticipants.length / membersPerPage);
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

  function formatMemberCount(count: number): string {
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

  function openMembersModal() {
    showMembersModal = true;
  }

  function closeMembersModal() {
    showMembersModal = false;
  }

  async function joinCommunity() {
    if (!community || !user || isJoining) return;

    isJoining = true;
    try {
      await axios.post("http://localhost:8080/add-community-participant", {
        community_id: communityId,
        user_id: user.id
      });

      isUserJoined = true;
      await fetchCommunityParticipants();
    } catch (error) {
      console.error("Error joining community:", error);
    } finally {
      isJoining = false;
    }
  }

  async function leaveCommunity() {
    if (!community || !user || isJoining) return;

    isJoining = true;
    try {
      await axios.delete(`http://localhost:8080/remove-community-participant/${communityId}/${user.id}`);

      isUserJoined = false;
      await fetchCommunityParticipants();
    } catch (error) {
      console.error("Error leaving community:", error);
    } finally {
      isJoining = false;
    }
  }

  async function setRole(userId: string, role: string) {
    try {
      await axios.patch("http://localhost:8080/set-role", {
        community_id: communityId,
        user_id: userId,
        role: role
      });

      await fetchCommunityParticipants();
    } catch (error) {
      console.error("Error setting role:", error);
    }
  }

  async function promoteToModerator(userId: string) {
    await setRole(userId, "Admin");
  }

  async function demoteToMember(userId: string) {
    await setRole(userId, "Member");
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
      }
      threads = [...threads];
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
      }
      threads = [...threads];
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
      threads = [...threads];
    } catch (error) {
      console.error("Error toggling bookmark:", error);
    }
  }

  function navigateToThread(threadId: string) {
    window.location.href = `/thread/${threadId}`;
  }

  function navigateToProfile(userId: string) {
    window.location.href = `/profile/${userId}`;
  }

  function goBack() {
    window.history.back();
  }

  async function handleVote(thread: Thread, optionIndex: number) {
    const option: string = thread.poll.poll_options[optionIndex];
    const pollId: string = thread.poll.id;

    await axios.post("http://localhost:8080/vote", {
      user_id: user?.id,
      poll_id: pollId,
      option: option
    });

    fetchCommunityParticipants();
    fetchThreads("top");
  }
</script>

<div class="community-detail">
  {#if isLoading && !community}
    <div class="loading">
      <div class="loading-spinner"></div>
      <p>Loading community...</p>
    </div>
  {:else if !community}
    <div class="not-found">
      <h2>Community not found</h2>
      <p>The community you're looking for doesn't exist or has been removed.</p>
      <button class="back-button-large" on:click={goBack}>Go back</button>
    </div>
  {:else}
    <div class="community-header">
      <div class="header-top">
        <button class="back-button" on:click={goBack}>
          <img class="back-img {isDarkMode && "dark-theme"}" src={Back || "/placeholder.svg"} alt="Back" />
        </button>
        <div class="community-title">
          <h1>{community.name}</h1>
        </div>
      </div>

      <div class="community-banner">
        <img src={community.banner || "/placeholder.svg?height=200&width=600"} alt="Community banner" />
      </div>

      <div class="community-info">
        <div class="community-avatar">
          <img src={community.icon || AyLogo} alt="Community icon" />
        </div>

        <div class="community-actions">
          {#if isUserJoined}
            <button
              class="leave-button"
              on:click={leaveCommunity}
              disabled={isJoining}
            >
              {isJoining ? "Processing..." : "Leave"}
            </button>
          {:else if !isUserCreator}
            <button
              class="join-button"
              on:click={joinCommunity}
              disabled={isJoining}
            >
              {isJoining ? "Processing..." : "Request to Join"}
            </button>
          {/if}
        </div>

        <div class="community-name">
          {community.name}
        </div>

        <div class="community-categories">
          {#if community.categories && community.categories.length > 0}
            {#each community.categories as category}
              <span class="category-tag">{category}</span>
            {/each}
          {:else}
            <span class="category-tag">Uncategorized</span>
          {/if}
        </div>

        <div class="community-description">{community.description}</div>

        <div class="community-stats">
          <button class="member-count" on:click={openMembersModal}>
            <strong>{formatMemberCount(participants.length)}</strong> Members
          </button>
        </div>
      </div>

      <div class="community-tabs">
        <button
          class="tab {currentTab === "top" ? "active" : ""}"
          on:click={() => changeTab("top")}
        >
          Top
        </button>
        <button
          class="tab {currentTab === "latest" ? "active" : ""}"
          on:click={() => changeTab("latest")}
        >
          Latest
        </button>
        <button
          class="tab {currentTab === "media" ? "active" : ""}"
          on:click={() => changeTab("media")}
        >
          Media
        </button>
        <button
          class="tab {currentTab === "about" ? "active" : ""}"
          on:click={() => changeTab("about")}
        >
          About
        </button>
        {#if isUserModerator}
          <button
            class="tab {currentTab === "manage" ? "active" : ""}"
            on:click={() => changeTab("manage")}
          >
            Manage
          </button>
        {/if}
      </div>
    </div>

    <div class="community-content">
      {#if isLoading}
        <div class="loading">
          <div class="loading-spinner"></div>
          <p>Loading content...</p>
        </div>
      {:else if currentTab === "top"}
        <div class="top-section">
          {#if topMembers.length > 0}
            <div class="top-members">
              <h3>Top Members</h3>
              <div class="top-members-list">
                {#each topMembers as member}
                  <div class="top-member-card" on:click={() => navigateToProfile(member.id)}>
                    <div class="member-avatar">
                      <img src={member.profile_picture || "/placeholder.svg?height=60&width=60"} alt={member.name} />
                    </div>
                    <div class="member-info">
                      <div class="member-name">
                        {member.name}
                        {#if member.is_verified}
                          <img class="verified-badge" src={Verified || "/placeholder.svg"} alt="Verified" />
                        {/if}
                      </div>
                      <div class="member-handle">@{member.username}</div>
                      <div class="member-followers">
                        <strong>{formatMemberCount(member.follower || 0)}</strong> followers
                      </div>
                    </div>
                  </div>
                {/each}
              </div>
            </div>
          {/if}

          <div class="threads-list">
            <h3>Top Posts</h3>
            {#if threads.length === 0}
              <div class="empty-state">
                <h2>No posts yet</h2>
                <p>Be the first to post in this community!</p>
              </div>
            {:else}
              {#each threads as thread}
                <ThreadItem
                  item={thread}
                  {isDarkMode}
                  {user}
                  isReply={false}
                  {navigateToThread}
                  openImageModal={(thread, index) => openImageModal(thread, index)}
                  toggleLike={(thread) => toggleLike(thread)}
                  toggleRepost={(thread) => toggleRepost(thread)}
                  toggleBookmark={(thread) => toggleBookmark(thread)}
                  {handleVote}
                  {formatDate}
                  on:deleteThread={() => fetchThreads(currentTab)}
                />
              {/each}
            {/if}
          </div>
        </div>
      {:else if currentTab === "latest"}
        <div class="threads-list">
          {#if threads.length === 0}
            <div class="empty-state">
              <h2>No posts yet</h2>
              <p>Be the first to post in this community!</p>
            </div>
          {:else}
            {#each threads as thread}
              <ThreadItem
                item={thread}
                {isDarkMode}
                {user}
                isReply={false}
                {navigateToThread}
                openImageModal={(thread, index) => openImageModal(thread, index)}
                toggleLike={(thread) => toggleLike(thread)}
                toggleRepost={(thread) => toggleRepost(thread)}
                toggleBookmark={(thread) => toggleBookmark(thread)}
                {handleVote}
                {formatDate}
                on:deleteThread={() => fetchThreads(currentTab)}
              />
            {/each}
          {/if}
        </div>
      {:else if currentTab === "media"}
        {#if mediaItems.length === 0}
          <div class="empty-state">
            <h2>No media yet</h2>
            <p>When community members post photos or videos, they will show up here.</p>
          </div>
        {:else}
          <div class="media-grid">
            {#each mediaItems as item}
              <div class="media-item" on:click={() => navigateToThread(item.threadId)}>
                <img src={item.url || "/placeholder.svg"} alt="Media content" />
              </div>
            {/each}
          </div>
        {/if}
      {:else if currentTab === "about"}
        <div class="about-section">
          <div class="about-card">
            <h3>About {community.name}</h3>
            <p>{community.description}</p>
            <div class="about-meta">
              <div class="about-item">
                <span class="about-label">Created</span>
                <span class="about-value">{formatJoinDate(community.created_at)}</span>
              </div>
              <div class="about-item">
                <span class="about-label">Creator</span>
                {#if participants.find(p => p.role === "Creator" && p.user)}
                  {@const creator = participants.find(p => p.role === "Creator" && p.user)}
                  <span class="about-value creator-name" on:click={() => navigateToProfile(creator!.user_id)}>
                    {creator!.user!.name}
                  </span>
                {:else}
                  <span class="about-value">Unknown</span>
                {/if}
              </div>
              <div class="about-item">
                <span class="about-label">Members</span>
                <span class="about-value">{formatMemberCount(participants.length)}</span>
              </div>
            </div>
          </div>

          <div class="about-rules">
            <h3>Community Rules</h3>
            {#if community.rules && community.rules.length > 0}
              <p>{community.rules}</p>
            {:else}
              <p>No specific rules have been set for this community.</p>
            {/if}
          </div>

          <div class="about-moderators">
            <h3>Moderators</h3>
            <div class="moderators-list">
              {#if moderators.length > 0}
                {#each moderators as mod}
                  {#if mod.user}
                    <div class="moderator-item" on:click={() => navigateToProfile(mod.user_id)}>
                      <div class="moderator-avatar">
                        <img src={mod.user.profile_picture || "/placeholder.svg?height=40&width=40"} alt={mod.user.name} />
                      </div>
                      <div class="moderator-info">
                        <div class="moderator-name">
                          {mod.user.name}
                          {#if mod.user.is_verified}
                            <img class="verified-badge" src={Verified || "/placeholder.svg"} alt="Verified" />
                          {/if}
                        </div>
                        <div class="moderator-handle">@{mod.user.username}</div>
                      </div>
                      <div class="moderator-role">{mod.role}</div>
                    </div>
                  {/if}
                {/each}
              {:else}
                <p>No moderators found.</p>
              {/if}
            </div>
          </div>
        </div>
      {:else if currentTab === "manage"}
        <div class="manage-section">
          <h3>Manage Join Requests</h3>
          {#if joinRequests.length === 0}
            <div class="empty-state">
              <h2>No pending join requests</h2>
              <p>When users request to join the community, they will appear here.</p>
            </div>
          {:else}
            <div class="join-requests-list">
              {#each joinRequests as request}
                {#if request.user}
                  <div class="join-request-item">
                    <div class="request-user" on:click={() => navigateToProfile(request.user_id)}>
                      <div class="request-avatar">
                        <img src={request.user.profile_picture || "/placeholder.svg?height=40&width=40"} alt={request.user.name} />
                      </div>
                      <div class="request-info">
                        <div class="request-name">
                          {request.user.name}
                          {#if request.user.is_verified}
                            <img class="verified-badge" src={Verified || "/placeholder.svg"} alt="Verified" />
                          {/if}
                        </div>
                        <div class="request-handle">@{request.user.username}</div>
                      </div>
                    </div>
                    <div class="request-actions">
                      <button class="accept-button">Accept</button>
                      <button class="reject-button">Reject</button>
                    </div>
                  </div>
                {/if}
              {/each}
            </div>
          {/if}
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
    on:updateThread={() => fetchThreads(currentTab)}
  />
{/if}

{#if showMembersModal && community}
  <div class="modal-overlay" on:click={closeMembersModal}>
    <div class="members-modal" on:click|stopPropagation>
      <div class="modal-header">
        <h2>Community Members</h2>
        <button class="close-modal-button" on:click={closeMembersModal}>✕</button>
      </div>

      <div class="modal-tabs">
        <button
          class="modal-tab {membersModalTab === "members" ? "active" : ""}"
          on:click={() => changeMembersModalTab("members")}
        >
          Members
        </button>
        <button
          class="modal-tab {membersModalTab === "moderators" ? "active" : ""}"
          on:click={() => changeMembersModalTab("moderators")}
        >
          Moderators
        </button>
      </div>

      <div class="modal-search">
        <input
          type="text"
          placeholder="Search members"
          value={memberSearchQuery}
          on:input={handleMemberSearch}
        />
      </div>

      <div class="modal-content">
        {#if filteredParticipants.length === 0}
          <div class="empty-state">
            <p>No {membersModalTab} found matching your search.</p>
          </div>
        {:else}
          <div class="members-list">
            {#each filteredParticipants as participant}
              {#if participant.user}
                <div class="member-item">
                  <div class="member-profile" on:click={() => navigateToProfile(participant.user_id)}>
                    <div class="member-avatar">
                      <img src={participant.user.profile_picture || "/placeholder.svg?height=40&width=40"} alt={participant.user.name} />
                    </div>
                    <div class="member-info">
                      <div class="member-name">
                        {participant.user.name}
                        {#if participant.user.is_verified}
                          <img class="verified-badge" src={Verified || "/placeholder.svg"} alt="Verified" />
                        {/if}
                      </div>
                      <div class="member-handle">@{participant.user.username}</div>
                    </div>
                  </div>

                  {#if isUserCreator && participant.role !== "Creator"}
                    <div class="member-actions">
                      {#if participant.role === "Member"}
                        <button class="promote-button" on:click={() => promoteToModerator(participant.user_id)}>
                          Promote to Moderator
                        </button>
                      {:else if participant.role === "Admin"}
                        <button class="demote-button" on:click={() => demoteToMember(participant.user_id)}>
                          Demote to Member
                        </button>
                      {/if}
                    </div>
                  {/if}
                </div>
              {/if}
            {/each}
          </div>
        {/if}
      </div>

      <div class="modal-footer">
        <div class="pagination">
          <button
            class="pagination-button"
            disabled={currentMembersPage === 1}
            on:click={() => currentMembersPage--}
          >
            Previous
          </button>

          <span class="pagination-info">
            Page {currentMembersPage} of {getTotalMembersPages()}
          </span>

          <button
            class="pagination-button"
            disabled={currentMembersPage === getTotalMembersPages()}
            on:click={() => currentMembersPage++}
          >
            Next
          </button>
        </div>

        <div class="items-per-page">
          <span>Show:</span>
          <select value={membersPerPage} on:change={changeMembersPerPage}>
            <option value="25">25</option>
            <option value="30">30</option>
            <option value="35">35</option>
          </select>
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .back-img {
    width: 20px;
    height: 20px;
    color: var(--text-primary);
  }

  .dark-theme {
    filter: invert(1);
  }

  .community-detail {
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

  .community-header {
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

  .community-title {
    display: flex;
    align-items: center;
  }

  h1 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .community-banner {
    width: 100%;
    height: 200px;
    overflow: hidden;
  }

  .community-banner img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .community-info {
    padding: 0 16px 16px;
    position: relative;
  }

  .community-avatar {
    width: 80px;
    height: 80px;
    border-radius: 12px;
    overflow: hidden;
    border: 4px solid var(--bg-primary);
    margin-top: -40px;
    margin-bottom: 12px;
  }

  .community-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .community-actions {
    position: absolute;
    top: 16px;
    right: 16px;
  }

  .join-button, .leave-button {
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .join-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
  }

  .join-button:hover:not(:disabled) {
    background-color: #1a8cd8;
  }

  .leave-button {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .leave-button:hover:not(:disabled) {
    background-color: rgba(255, 0, 0, 0.1);
    border-color: rgba(255, 0, 0, 0.3);
    color: #ff0000;
  }

  .join-button:disabled, .leave-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .community-name {
    font-size: 20px;
    font-weight: 700;
    margin-bottom: 8px;
  }

  .community-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;
  }

  .category-tag {
    background-color: rgba(29, 161, 242, 0.1);
    color: var(--primary-color);
    font-size: 12px;
    padding: 4px 12px;
    border-radius: 9999px;
  }

  .community-description {
    font-size: 15px;
    margin-bottom: 12px;
    line-height: 1.4;
  }

  .community-stats {
    display: flex;
    gap: 16px;
    font-size: 15px;
    color: var(--text-secondary);
  }

  .member-count {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 15px;
    cursor: pointer;
    padding: 0;
    text-align: left;
  }

  .member-count:hover {
    text-decoration: underline;
  }

  .community-tabs {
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

  .community-content {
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

  .top-section {
    padding: 16px;
  }

  .top-members {
    margin-bottom: 24px;
  }

  .top-members h3, .threads-list h3 {
    font-size: 18px;
    margin-bottom: 16px;
    color: var(--text-primary);
  }

  .top-members-list {
    display: flex;
    gap: 16px;
    overflow-x: auto;
    padding-bottom: 8px;
  }

  .top-member-card {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
    min-width: 200px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .top-member-card:hover {
    background-color: var(--hover-color);
  }

  .member-avatar {
    width: 60px;
    height: 60px;
    border-radius: 50%;
    overflow: hidden;
    margin-bottom: 12px;
  }

  .member-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .member-name {
    font-weight: 700;
    font-size: 16px;
    display: flex;
    align-items: center;
    margin-bottom: 4px;
  }

  .verified-badge {
    width: 16px;
    height: 16px;
    margin-left: 4px;
  }

  .member-handle {
    font-size: 14px;
    color: var(--text-secondary);
    margin-bottom: 8px;
  }

  .member-followers {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .threads-list {
    padding: 0 16px;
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

  .about-section {
    padding: 16px;
  }

  .about-card {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 16px;
  }

  .about-card h3, .about-rules h3, .about-moderators h3 {
    font-size: 18px;
    margin-top: 0;
    margin-bottom: 12px;
  }

  .about-meta {
    margin-top: 16px;
    display: flex;
    flex-wrap: wrap;
    gap: 16px;
  }

  .about-item {
    display: flex;
    flex-direction: column;
  }

  .about-label {
    font-size: 13px;
    color: var(--text-secondary);
  }

  .about-value {
    font-size: 15px;
    font-weight: 500;
  }

  .creator-name {
    cursor: pointer;
    color: var(--primary-color);
  }

  .creator-name:hover {
    text-decoration: underline;
  }

  .about-rules {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 16px;
  }

  .about-rules ul {
    margin: 0;
    padding-left: 20px;
  }

  .about-rules li {
    margin-bottom: 8px;
    font-size: 15px;
  }

  .about-moderators {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
  }

  .moderators-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .moderator-item {
    display: flex;
    align-items: center;
    padding: 8px;
    border-radius: 8px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .moderator-item:hover {
    background-color: var(--hover-color);
  }

  .moderator-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .moderator-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .moderator-info {
    flex: 1;
  }

  .moderator-name {
    font-weight: 700;
    font-size: 15px;
    display: flex;
    align-items: center;
  }

  .moderator-handle {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .moderator-role {
    font-size: 14px;
    color: var(--primary-color);
    font-weight: 500;
  }

  .manage-section {
    padding: 16px;
  }

  .manage-section h3 {
    font-size: 18px;
    margin-bottom: 16px;
  }

  .join-requests-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .join-request-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px;
    background-color: var(--bg-secondary);
    border-radius: 12px;
  }

  .request-user {
    display: flex;
    align-items: center;
    cursor: pointer;
  }

  .request-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .request-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .request-name {
    font-weight: 700;
    font-size: 15px;
    display: flex;
    align-items: center;
  }

  .request-handle {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .request-actions {
    display: flex;
    gap: 8px;
  }

  .accept-button, .reject-button {
    border-radius: 9999px;
    padding: 6px 12px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
  }

  .accept-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
  }

  .accept-button:hover {
    background-color: #1a8cd8;
  }

  .reject-button {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .reject-button:hover {
    background-color: rgba(255, 0, 0, 0.1);
    border-color: rgba(255, 0, 0, 0.3);
    color: #ff0000;
  }

  /* Members Modal */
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

  .members-modal {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 600px;
    max-width: 90vw;
    max-height: 90vh;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-header h2 {
    font-size: 20px;
    margin: 0;
  }

  .close-modal-button {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 20px;
    cursor: pointer;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .close-modal-button:hover {
    background-color: var(--hover-color);
  }

  .modal-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-tab {
    flex: 1;
    height: 48px;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 15px;
    font-weight: 500;
    cursor: pointer;
    position: relative;
  }

  .modal-tab:hover {
    background-color: var(--hover-color);
  }

  .modal-tab.active:after {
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

  .modal-search {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .modal-search input {
    width: 100%;
    padding: 10px 16px;
    border-radius: 9999px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-primary);
    color: var(--text-primary);
    font-size: 14px;
  }

  .modal-search input:focus {
    outline: none;
    border-color: var(--primary-color);
  }

  .modal-content {
    flex: 1;
    overflow-y: auto;
    padding: 16px;
  }

  .members-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .member-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px;
    border-radius: 12px;
    transition: background-color 0.2s;
  }

  .member-item:hover {
    background-color: var(--hover-color);
  }

  .member-profile {
    display: flex;
    align-items: center;
    cursor: pointer;
    flex: 1;
  }

  .member-actions {
    display: flex;
    gap: 8px;
  }

  .promote-button, .demote-button {
    border-radius: 9999px;
    padding: 6px 12px;
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
  }

  .promote-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
  }

  .promote-button:hover {
    background-color: #1a8cd8;
  }

  .demote-button {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
  }

  .demote-button:hover {
    background-color: rgba(255, 0, 0, 0.1);
    border-color: rgba(255, 0, 0, 0.3);
    color: #ff0000;
  }

  .modal-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 16px;
    border-top: 1px solid var(--border-color);
  }

  .pagination {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .pagination-button {
    background-color: transparent;
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 9999px;
    padding: 6px 16px;
    font-size: 14px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .pagination-button:hover:not(:disabled) {
    background-color: var(--hover-color);
  }

  .pagination-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .pagination-info {
    font-size: 14px;
    color: var(--text-secondary);
  }

  .items-per-page {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 14px;
    color: var(--text-secondary);
  }

  .items-per-page select {
    padding: 6px;
    border-radius: 4px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-primary);
    color: var(--text-primary);
  }

  @media (max-width: 768px) {
    .header-top {
      padding: 10px 12px;
    }

    h1 {
      font-size: 18px;
    }

    .community-banner {
      height: 150px;
    }

    .community-avatar {
      width: 60px;
      height: 60px;
      margin-top: -30px;
    }

    .community-name {
      font-size: 18px;
    }

    .community-description {
      font-size: 14px;
    }

    .tab {
      height: 48px;
      font-size: 14px;
    }

    .top-members-list {
      flex-direction: column;
      gap: 8px;
    }

    .top-member-card {
      display: flex;
      align-items: center;
      min-width: auto;
      padding: 12px;
    }

    .member-avatar {
      width: 40px;
      height: 40px;
      margin-bottom: 0;
      margin-right: 12px;
    }

    .media-grid {
      grid-template-columns: repeat(2, 1fr);
    }

    .about-card h3, .about-rules h3, .about-moderators h3 {
      font-size: 16px;
    }

    .members-modal {
      width: 100%;
      height: 100%;
      max-width: 100%;
      max-height: 100%;
      border-radius: 0;
    }

    .modal-footer {
      flex-direction: column;
      gap: 16px;
    }

    .pagination {
      width: 100%;
      justify-content: space-between;
    }
  }

  @media (max-width: 480px) {
    .community-actions {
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

    .member-actions {
      margin-top: 8px;
    }

    .member-item {
      flex-direction: column;
      align-items: flex-start;
    }

    .member-profile {
      margin-bottom: 8px;
    }
  }
</style>