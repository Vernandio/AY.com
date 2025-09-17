<script lang="ts">
  import { onMount } from "svelte";
  import axios from "axios";
  import type { Community, User } from "../types/type";
  import CreateCommunityModal from "./modals/CreateCommunityModal.svelte";
  import AyLogo from "../assets/Dark_Logo_RemoveBG.png";

  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if (!user) {
    window.location.href = "/";
  }

  let showCreateCommunityModal = false;

  type Tab = "all" | "joined";
  let currentTab: Tab = "all";

  let allCommunities: Community[] = [];
  let joinedCommunities: Community[] = [];
  let filteredCommunities: Community[] = [];

  let itemsPerPage = 25;
  let currentPage = 1;
  let totalPages = 1;

  let isLoading = true;
  let isJoining = false;

  let selectedCategory = "All";
  let searchQuery = "";

  let categoryOptions: string[] = [""];

  onMount(async () => {
    try {
      const response = await axios.get("http://localhost:8080/get-community-categories");
      const data = response.data;
      if (data.success && Array.isArray(data.categories)) {
        categoryOptions = data.categories
          .filter((cat: string) => typeof cat === "string" && cat.trim() !== "")
          .map((cat: string) => cat.trim());
      }
      categoryOptions.push("All");
    } catch (error) {
      console.error("Error fetching categories:", error);
    }
  });

  const joinedStatusCache: Record<string, boolean> = {};

  onMount(async () => {
    await fetchCommunities();
  });

  async function fetchCommunities() {
    isLoading = true;

    try {
      const allResponse = await axios.get("http://localhost:8080/get-all-communities");
      allCommunities = allResponse.data.communities || [];

      const joinedResponse = await axios.get(`http://localhost:8080/get-user-communities/${user!.id}`);
      joinedCommunities = joinedResponse.data.communities || [];

      joinedCommunities.forEach(community => {
        joinedStatusCache[community.id] = true;
      });

      applyFilters();
    } catch (error) {
      console.error("Error fetching communities:", error);
    } finally {
      isLoading = false;
    }
  }

  function applyFilters() {
    let communities = currentTab === "all" ? allCommunities : joinedCommunities;

    if (selectedCategory !== "All") {
      communities = communities.filter(community =>
        community.categories && community.categories.includes(selectedCategory)
      );
    }

    if (searchQuery.trim()) {
      const query = searchQuery.toLowerCase();
      communities = communities.filter(community =>
        community.name.toLowerCase().includes(query) ||
        community.description.toLowerCase().includes(query)
      );
    }

    communities = communities.filter(community =>
      community.review
    );

    totalPages = Math.ceil(communities.length / itemsPerPage);
    if (currentPage > totalPages) {
      currentPage = Math.max(1, totalPages);
    }

    const startIndex = (currentPage - 1) * itemsPerPage;
    const endIndex = startIndex + itemsPerPage;
    filteredCommunities = communities.slice(startIndex, endIndex);
  }

  function changeTab(tab: Tab) {
    currentTab = tab;
    currentPage = 1;
    applyFilters();
    fetchCommunities();
  }

  function changePage(page: number) {
    currentPage = page;
    applyFilters();
  }

  function changeItemsPerPage(items: number) {
    itemsPerPage = items;
    currentPage = 1;
    applyFilters();
  }

  function handleCategoryChange(event: Event) {
    selectedCategory = (event.target as HTMLSelectElement).value;
    currentPage = 1;
    applyFilters();
  }

  function handleSearchInput(event: Event) {
    searchQuery = (event.target as HTMLInputElement).value;
    currentPage = 1;
    applyFilters();
  }

  async function checkIsJoined(communityId: string): Promise<boolean> {
    if (joinedStatusCache[communityId] !== undefined) {
      return joinedStatusCache[communityId];
    }

    try {
      await axios.get(`http://localhost:8080/get-community-participant/${communityId}/${user!.id}`);
      joinedStatusCache[communityId] = true;
      return true;
    } catch (error) {
      joinedStatusCache[communityId] = false;
      return false;
    }
  }

  async function joinCommunity(communityId: string) {
    if (isJoining) return;

    isJoining = true;
    try {
      await axios.post("http://localhost:8080/add-community-participant", {
        community_id: communityId,
        user_id: user!.id
      });

      joinedStatusCache[communityId] = true;

      if (currentTab === "joined") {
        await fetchCommunities();
      } else {
        filteredCommunities = filteredCommunities.map(c => c);
      }
    } catch (error) {
      console.error("Error joining community:", error);
      alert("Failed to join community. Please try again.");
    } finally {
      isJoining = false;
    }
  }

  async function leaveCommunity(communityId: string) {
    if (isJoining) return;

    isJoining = true;
    try {
      await axios.delete(`http://localhost:8080/remove-community-participant/${communityId}/${user!.id}`);

      joinedStatusCache[communityId] = false;

      if (currentTab === "joined") {
        await fetchCommunities();
      } else {
        filteredCommunities = filteredCommunities.map(c => c);
      }
    } catch (error) {
      console.error("Error leaving community:", error);
      alert("Failed to leave community. Please try again.");
    } finally {
      isJoining = false;
    }
  }

  function navigateToCommunity(communityId: string) {
    window.location.href = `/community/${communityId}`;
  }

  function openCreateCommunityModal() {
    showCreateCommunityModal = true;
  }

  function closeCreateCommunityModal() {
    showCreateCommunityModal = false;
    fetchCommunities();
  }
</script>

<div class="communities-page">
  <div class="communities-header">
    <div class="header-content">
      <h1>Communities</h1>
      <button class="create-button" on:click={openCreateCommunityModal}>
        Create Community
      </button>
    </div>

    <div class="search-filters">
      <div class="search-container">
        <input
          type="text"
          placeholder="Search communities..."
          class="search-input"
          value={searchQuery}
          on:input={handleSearchInput}
        />
      </div>

      <div class="filter-container">
        <select
          class="category-filter"
          value={selectedCategory}
          on:change={handleCategoryChange}
        >
          {#each categoryOptions as category}
            <option value={category}>{category}</option>
          {/each}
        </select>
      </div>
    </div>

    <div class="tabs">
      <button
        class="tab {currentTab === "all" ? "active" : ""}"
        on:click={() => changeTab("all")}
      >
        For You
      </button>
      <button
        class="tab {currentTab === "joined" ? "active" : ""}"
        on:click={() => changeTab("joined")}
      >
        Joined
      </button>
    </div>
  </div>

  <div class="communities-content">
    {#if isLoading}
      <div class="loading-state">
        <div class="loading-spinner"></div>
        <p>Loading communities...</p>
      </div>
    {:else if filteredCommunities.length === 0}
      <div class="empty-state">
        {#if currentTab === "all"}
          <h2>No communities found</h2>
          <p>Try adjusting your filters or create a new community.</p>
          <button class="primary-button" on:click={openCreateCommunityModal}>
            Create Community
          </button>
        {:else}
          <h2>You haven't joined any communities yet</h2>
          <p>Join communities to see them here.</p>
          <button class="primary-button" on:click={() => changeTab("all")}>
            Browse Communities
          </button>
        {/if}
      </div>
    {:else}
      <div class="communities-grid">
        {#each filteredCommunities as community}
          <div class="community-card" on:click={() => navigateToCommunity(community.id)}>
            <div class="community-banner">
              <img src={community.banner || "/placeholder.svg?height=100&width=300"} alt="Community banner" />
            </div>

            <div class="community-icon">
              <img src={community.icon || AyLogo} alt={community.name} />
            </div>

            <div class="community-info">
              <h3 class="community-name">{community.name}</h3>

              <div class="community-categories">
                {#if community.categories && community.categories.length > 0}
                  {#each community.categories.slice(0, 3) as category}
                    <span class="category-tag">{category}</span>
                  {/each}
                  {#if community.categories.length > 3}
                    <span class="category-tag">+{community.categories.length - 3}</span>
                  {/if}
                {:else}
                  <span class="category-tag">Uncategorized</span>
                {/if}
              </div>

              <p class="community-description">
                {community.description.length > 100
                  ? community.description.substring(0, 100) + "..."
                  : community.description}
              </p>

              <!-- Stop propagation to prevent navigation when clicking the button -->
              <div class="community-actions" on:click|stopPropagation>
                {#await checkIsJoined(community.id) then isJoined}
                  {#if isJoined}
                    <button
                      class="leave-button"
                      on:click={() => leaveCommunity(community.id)}
                      disabled={isJoining}
                    >
                      {isJoining ? "Processing..." : "Leave"}
                    </button>
                  {:else}
                    <button
                      class="join-button"
                      on:click={() => joinCommunity(community.id)}
                      disabled={isJoining}
                    >
                      {isJoining ? "Processing..." : "Request to Join"}
                    </button>
                  {/if}
                {/await}
              </div>
            </div>
          </div>
        {/each}
      </div>

      <div class="pagination">
        <div class="pagination-controls">
          <button
            class="pagination-button"
            disabled={currentPage === 1}
            on:click={() => changePage(currentPage - 1)}
          >
            Previous
          </button>

          <div class="pagination-info">
            Page {currentPage} of {totalPages}
          </div>

          <button
            class="pagination-button"
            disabled={currentPage === totalPages}
            on:click={() => changePage(currentPage + 1)}
          >
            Next
          </button>
        </div>

        <div class="items-per-page">
          <span>Show:</span>
          <select
            value={itemsPerPage}
            on:change={(e) => changeItemsPerPage(parseInt(e.target.value))}
          >
            <option value="25">25</option>
            <option value="30">30</option>
            <option value="35">35</option>
          </select>
        </div>
      </div>
    {/if}
  </div>
</div>

{#if showCreateCommunityModal}
  <CreateCommunityModal
    isOpen={showCreateCommunityModal}
    {isDarkMode}
    {isMobile}
    on:close={closeCreateCommunityModal}
  />
{/if}

<style>
  .communities-page {
    width: 100%;
    background-color: var(--bg-primary);
    min-height: 100vh;
  }

  .communities-header {
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    z-index: 10;
    border-bottom: 1px solid var(--border-color);
  }

  .header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 12px 16px;
    height: 53px;
  }

  h1 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .create-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .create-button:hover {
    background-color: #1a8cd8;
  }

  .search-filters {
    display: flex;
    padding: 12px 16px;
    gap: 12px;
  }

  .search-container {
    flex: 1;
  }

  .search-input {
    width: 100%;
    padding: 10px 16px;
    border-radius: 9999px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-primary);
    color: var(--text-primary);
    font-size: 14px;
  }

  .search-input:focus {
    outline: none;
    border-color: var(--primary-color);
  }

  .filter-container {
    width: 150px;
  }

  .category-filter {
    width: 100%;
    padding: 10px;
    border-radius: 9999px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-primary);
    color: var(--text-primary);
    font-size: 14px;
  }

  .category-filter:focus {
    outline: none;
    border-color: var(--primary-color);
  }

  .tabs {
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

  .communities-content {
    padding: 16px;
  }

  .loading-state {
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
    margin-bottom: 24px;
  }

  .primary-button {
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

  .primary-button:hover {
    background-color: #1a8cd8;
  }

  .communities-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 16px;
  }

  .community-card {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    overflow: hidden;
    border: 1px solid var(--border-color);
    transition: transform 0.2s, box-shadow 0.2s;
    cursor: pointer;
  }

  .community-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .community-banner {
    height: 100px;
    overflow: hidden;
  }

  .community-banner img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .community-icon {
    width: 60px;
    height: 60px;
    border-radius: 16px;
    overflow: hidden;
    border: 4px solid var(--bg-primary);
    margin-top: -30px;
    margin-left: 16px;
    background-color: var(--bg-primary);
  }

  .community-icon img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .community-info {
    padding: 12px 16px 16px;
  }

  .community-name {
    font-size: 18px;
    font-weight: 700;
    margin: 0 0 8px;
    color: var(--text-primary);
  }

  .community-categories {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    margin-bottom: 12px;
  }

  .category-tag {
    background-color: rgba(29, 161, 242, 0.1);
    color: var(--primary-color);
    font-size: 12px;
    padding: 2px 8px;
    border-radius: 9999px;
  }

  .community-description {
    font-size: 14px;
    color: var(--text-secondary);
    margin: 0 0 16px;
    line-height: 1.4;
  }

  .community-actions {
    display: flex;
    justify-content: flex-end;
  }

  .join-button, .leave-button {
    border-radius: 9999px;
    padding: 6px 16px;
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

  .pagination {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-top: 24px;
    padding: 16px 0;
    border-top: 1px solid var(--border-color);
  }

  .pagination-controls {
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
    .search-filters {
      flex-direction: column;
      gap: 8px;
    }

    .filter-container {
      width: 100%;
    }

    .communities-grid {
      grid-template-columns: 1fr;
    }

    .pagination {
      flex-direction: column;
      gap: 16px;
    }

    .pagination-controls {
      width: 100%;
      justify-content: space-between;
    }
  }
</style>