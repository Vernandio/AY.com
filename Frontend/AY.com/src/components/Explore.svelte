<script lang="ts">
import { createEventDispatcher } from "svelte";
import { onMount } from "svelte";
import type { User, Thread } from "../types/type";
import Back from "../assets/Back.png";
import Search from "../assets/Search.png";
import Setting from "../assets/Settings.png";

export let isDarkMode: boolean = false;
export let isMobile: boolean = false;
export let isTablet: boolean = false;

const dispatch = createEventDispatcher();

const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
if(!user){
  window.location.href = "/";
}

let searchQuery = "";
let isSearching = false;
let searchResults: {
  users: User[];
  threads: Thread[];
  hashtags: string[];
} = {
  users: [],
  threads: [],
  hashtags: []
};

let trendingTopics: {
  category: string;
  topics: {
    name: string;
    posts: number;
  }[];
}[] = [];

let newsItems: {
  title: string;
  category: string;
  time: string;
  posts: number;
  image?: string;
  source?: {
    name: string;
    image?: string;
  };
}[] = [];

let currentTab: "top" | "latest" | "people" | "media" | "lists" = "top";

onMount(() => {
  fetchTrendingTopics();
  fetchNewsItems();
});

async function fetchTrendingTopics() {
  try {
    // const response = await fetch('http://localhost:8080/trending-topics');
    // trendingTopics = await response.json();

    // Mock data for now
    trendingTopics = [
      {
        category: "Trending in Indonesia",
        topics: [
          { name: "#BNDNoGenre_TrackSpoiler", posts: 2565 },
          { name: "#BOYNEXTDOOR_No_Genre", posts: 2482 },
          { name: "#prabowodimatadunia", posts: 1845 }
        ]
      },
      {
        category: "Trending in Football",
        topics: [
          { name: "After 20", posts: 41700 },
          { name: "Trent Alexander-Arnold", posts: 35200 },
          { name: "Real Madrid", posts: 28900 }
        ]
      },
      {
        category: "Trending in Entertainment",
        topics: [
          { name: "Taylor Swift", posts: 89500 },
          { name: "Deadpool", posts: 67300 },
          { name: "Wolverine", posts: 54200 }
        ]
      }
    ];
  } catch (error) {
    console.error("Error fetching trending topics:", error);
  }
}

async function fetchNewsItems() {
  try {
    // const response = await fetch('http://localhost:8080/news');
    // newsItems = await response.json();

    // Mock data for now
    newsItems = [
      {
        title: "Trent Alexander-Arnold's Move to Real Madrid Confirmed",
        category: "Sports",
        time: "19 hours ago",
        posts: 213000,
        image: "/placeholder.svg?height=60&width=60",
        source: {
          name: "ESPN",
          image: "/placeholder.svg?height=20&width=20"
        }
      },
      {
        title: "Trump Enacts 100% Tariff on Foreign Films",
        category: "News",
        time: "13 hours ago",
        posts: 158000,
        image: "/placeholder.svg?height=60&width=60",
        source: {
          name: "CNN",
          image: "/placeholder.svg?height=20&width=20"
        }
      },
      {
        title: "Portnoy Turns Hate Incident into Holocaust Education",
        category: "News",
        time: "15 hours ago",
        posts: 113000,
        image: "/placeholder.svg?height=60&width=60",
        source: {
          name: "Fox News",
          image: "/placeholder.svg?height=20&width=20"
        }
      }
    ];
  } catch (error) {
    console.error("Error fetching news items:", error);
  }
}

async function search() {
  if (!searchQuery.trim()) {
    isSearching = false;
    return;
  }

  isSearching = true;

  try {
    // const response = await fetch(`http://localhost:8080/search?q=${encodeURIComponent(searchQuery)}`);
    // searchResults = await response.json();

    // Mock search results
    setTimeout(() => {
      // Mock users sorted by follower count
      const mockUsers = [
        {
          id: "u1",
          name: `${searchQuery} Official`,
          username: `${searchQuery.toLowerCase().replace(/\s+/g, "")}`,
          profile_picture: "/placeholder.svg?height=50&width=50",
          is_verified: true,
          bio: `Official account for ${searchQuery}`,
          follower_count: 2500000
        },
        {
          id: "u2",
          name: `${searchQuery} Fan`,
          username: `${searchQuery.toLowerCase().replace(/\s+/g, "")}fan`,
          profile_picture: "/placeholder.svg?height=50&width=50",
          is_verified: false,
          bio: `Biggest fan of ${searchQuery}`,
          follower_count: 150000
        },
        {
          id: "u3",
          name: `${searchQuery} News`,
          username: `${searchQuery.toLowerCase().replace(/\s+/g, "")}news`,
          profile_picture: "/placeholder.svg?height=50&width=50",
          is_verified: false,
          bio: `Latest news about ${searchQuery}`,
          follower_count: 75000
        },
        {
          id: "u4",
          name: `${searchQuery} Updates`,
          username: `${searchQuery.toLowerCase().replace(/\s+/g, "")}updates`,
          profile_picture: "/placeholder.svg?height=50&width=50",
          is_verified: false,
          bio: `Updates about ${searchQuery}`,
          follower_count: 25000
        },
        {
          id: "u5",
          name: `${searchQuery} Community`,
          username: `${searchQuery.toLowerCase().replace(/\s+/g, "")}community`,
          profile_picture: "/placeholder.svg?height=50&width=50",
          is_verified: false,
          bio: `Community for ${searchQuery} fans`,
          follower_count: 10000
        }
      ];

      // Sort users by follower count and take top 3
      const sortedUsers = mockUsers.sort((a, b) => (b.follower_count || 0) - (a.follower_count || 0)).slice(0, 3);

      searchResults = {
        users: sortedUsers,
        threads: [
          {
            id: "t1",
            user_id: "u1",
            content: `Check out the latest news about ${searchQuery}!`,
            media_urls: ["/placeholder.svg?height=400&width=600"],
            thread_type: "Normal",
            created_at: "2024-05-04T10:30:00Z",
            user: sortedUsers[0],
            likes: 1245,
            comments: 89,
            repost: 324,
            isLiked: false,
            isReposted: false,
            isBookmarked: false
          },
          {
            id: "t2",
            user_id: "u2",
            content: `I love ${searchQuery} so much! Who else is a fan?`,
            media_urls: [],
            thread_type: "Normal",
            created_at: "2024-05-03T14:20:00Z",
            user: sortedUsers[1],
            likes: 578,
            comments: 123,
            repost: 45,
            isLiked: false,
            isReposted: false,
            isBookmarked: false
          }
        ],
        hashtags: [
          `#${searchQuery.toLowerCase().replace(/\s+/g, "")}`,
          `#${searchQuery.toLowerCase().replace(/\s+/g, "")}fan`,
          `#${searchQuery.toLowerCase().replace(/\s+/g, "")}community`
        ]
      };
    }, 500);
  } catch (error) {
    console.error("Error searching:", error);
    searchResults = { users: [], threads: [], hashtags: [] };
  }
}

function changeTab(tab: "top" | "latest" | "people" | "media" | "lists") {
  currentTab = tab;
  // Would normally fetch different data based on tab
}

function formatPostCount(count: number): string {
  if (count >= 1000000) {
    return (count / 1000000).toFixed(1) + "M";
  } else if (count >= 1000) {
    return (count / 1000).toFixed(1) + "K";
  } else {
    return count.toString();
  }
}

function navigateToProfile(userId: string) {
  window.location.href = `/profile/${userId}`;
}

function navigateToThread(threadId: string) {
  window.location.href = `/thread/${threadId}`;
}

function navigateToHashtag(hashtag: string) {
  window.location.href = `/search?q=${encodeURIComponent(hashtag)}`;
}

function clearSearch() {
  searchQuery = "";
  isSearching = false;
}

function goBack() {
  if (isSearching) {
    clearSearch();
  } else {
    window.history.back();
  }
}
</script>

<div class="explore">
  <div class="explore-header">
    <div class="search-container">
      {#if isSearching}
        <button class="back-button" on:click={goBack}>
          <img class="back-img {isDarkMode && "dark-theme"}" src={Back} />
        </button>
      {/if}
      <div class="search-wrapper">
        <img class="back-img {isDarkMode && "dark-theme"}" src={Search} />
        <input
          type="text"
          placeholder="Search"
          bind:value={searchQuery}
          on:input={search}
          class="search-input"
        />
        {#if searchQuery}
          <button class="clear-button" on:click={clearSearch}>
            X
          </button>
        {/if}
      </div>
      <button class="settings-button">
          <img class="back-img {isDarkMode && "dark-theme"}" src={Setting} />
      </button>
    </div>

    {#if isSearching}
      <div class="search-tabs">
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
          class="tab {currentTab === "people" ? "active" : ""}"
          on:click={() => changeTab("people")}
        >
          People
        </button>
        <button
          class="tab {currentTab === "media" ? "active" : ""}"
          on:click={() => changeTab("media")}
        >
          Media
        </button>
        <button
          class="tab {currentTab === "lists" ? "active" : ""}"
          on:click={() => changeTab("lists")}
        >
          Lists
        </button>
      </div>
    {:else}
      <div class="explore-tabs">
        <button class="tab active">For You</button>
        <button class="tab">Trending</button>
        <button class="tab">News</button>
        <button class="tab">Sports</button>
        <button class="tab">Entertainment</button>
      </div>
    {/if}
  </div>

  <div class="explore-content">
    {#if isSearching}
      {#if currentTab === "top" || currentTab === "people"}
        <div class="search-section">
          <h2>People</h2>
          {#if searchResults.users.length === 0}
            <div class="empty-state">
              <p>No people found for "{searchQuery}"</p>
            </div>
          {:else}
            <div class="people-list">
              {#each searchResults.users as user}
                <div class="user-item" on:click={() => navigateToProfile(user.id)}>
                  <div class="user-avatar">
                    <img src={user.profile_picture || "/placeholder.svg"} alt={user.name} />
                  </div>
                  <div class="user-info">
                    <div class="user-name">
                      {user.name}
                      {#if user.is_verified}
                        <span class="verified-badge">✓</span>
                      {/if}
                    </div>
                    <div class="user-handle">@{user.username}</div>
                    {#if user.bio}
                      <div class="user-bio">{user.bio}</div>
                    {/if}
                  </div>
                  <button class="follow-button">Follow</button>
                </div>
              {/each}
            </div>
          {/if}
        </div>

        {#if currentTab === "top"}
          <div class="search-section">
            <h2>Tweets</h2>
            {#if searchResults.threads.length === 0}
              <div class="empty-state">
                <p>No tweets found for "{searchQuery}"</p>
              </div>
            {:else}
              <div class="tweets-list">
                {#each searchResults.threads as thread}
                  <div class="tweet-item" on:click={() => navigateToThread(thread.id)}>
                    <div class="tweet-avatar">
                      <img src={thread.user.profile_picture || "/placeholder.svg"} alt={thread.user.name} />
                    </div>
                    <div class="tweet-content">
                      <div class="tweet-header">
                        <span class="tweet-author">{thread.user.name}</span>
                        {#if thread.user.is_verified}
                          <span class="verified-badge">✓</span>
                        {/if}
                        <span class="tweet-handle">@{thread.user.username}</span>
                      </div>
                      <div class="tweet-text">{thread.content}</div>
                      {#if thread.media_urls && thread.media_urls.length > 0}
                        <div class="tweet-media">
                          <img src={thread.media_urls[0] || "/placeholder.svg"} alt="Tweet media" />
                        </div>
                      {/if}
                    </div>
                  </div>
                {/each}
              </div>
            {/if}
          </div>

          <div class="search-section">
            <h2>Hashtags</h2>
            {#if searchResults.hashtags.length === 0}
              <div class="empty-state">
                <p>No hashtags found for "{searchQuery}"</p>
              </div>
            {:else}
              <div class="hashtags-list">
                {#each searchResults.hashtags as hashtag}
                  <div class="hashtag-item" on:click={() => navigateToHashtag(hashtag)}>
                    <div class="hashtag-name">{hashtag}</div>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        {/if}
      {:else if currentTab === "latest"}
        <div class="search-section">
          <h2>Latest</h2>
          {#if searchResults.threads.length === 0}
            <div class="empty-state">
              <p>No recent tweets found for "{searchQuery}"</p>
            </div>
          {:else}
            <div class="tweets-list">
              {#each searchResults.threads as thread}
                <div class="tweet-item" on:click={() => navigateToThread(thread.id)}>
                  <div class="tweet-avatar">
                    <img src={thread.user.profile_picture || "/placeholder.svg"} alt={thread.user.name} />
                  </div>
                  <div class="tweet-content">
                    <div class="tweet-header">
                      <span class="tweet-author">{thread.user.name}</span>
                      {#if thread.user.is_verified}
                        <span class="verified-badge">✓</span>
                      {/if}
                      <span class="tweet-handle">@{thread.user.username}</span>
                    </div>
                    <div class="tweet-text">{thread.content}</div>
                    {#if thread.media_urls && thread.media_urls.length > 0}
                      <div class="tweet-media">
                        <img src={thread.media_urls[0] || "/placeholder.svg"} alt="Tweet media" />
                      </div>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {:else if currentTab === "media"}
        <div class="search-section">
          <h2>Media</h2>
          <div class="empty-state">
            <p>No media found for "{searchQuery}"</p>
          </div>
        </div>
      {:else if currentTab === "lists"}
        <div class="search-section">
          <h2>Lists</h2>
          <div class="empty-state">
            <p>No lists found for "{searchQuery}"</p>
          </div>
        </div>
      {/if}
    {:else}
      <div class="news-section">
        <div class="section-header">
          <h2>Today's News</h2>
          <button class="more-button">•••</button>
        </div>

        <div class="news-list">
          {#each newsItems as item}
            <div class="news-item">
              <div class="news-content">
                <div class="news-meta">
                  {#if item.source}
                    <div class="news-source">
                      {#if item.source.image}
                        <img src={item.source.image || "/placeholder.svg"} alt={item.source.name} class="source-image" />
                      {/if}
                      <span>{item.source.name}</span>
                    </div>
                  {/if}
                  <span class="news-time">{item.time}</span>
                  <span class="news-category">· {item.category}</span>
                  <span class="news-posts">· {formatPostCount(item.posts)} posts</span>
                </div>
                <div class="news-title">{item.title}</div>
              </div>
              {#if item.image}
                <div class="news-image">
                  <img src={item.image || "/placeholder.svg"} alt={item.title} />
                </div>
              {/if}
            </div>
          {/each}
        </div>
      </div>

      {#each trendingTopics as category}
        <div class="trending-section">
          <div class="section-header">
            <h2>{category.category}</h2>
            <button class="more-button">•••</button>
          </div>

          <div class="trending-list">
            {#each category.topics as topic}
              <div class="trending-item">
                <div class="trending-name">{topic.name}</div>
                <div class="trending-posts">{formatPostCount(topic.posts)} posts</div>
              </div>
            {/each}
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>

<style>
.back-img{
  width: 20px;
  height: 20px;
  color: var(--text-primary);
}

.dark-theme {
  filter: invert(1);
}

.explore {
  width: 100%;
  background-color: var(--bg-primary);
}

.explore-header {
  position: sticky;
  top: 0;
  background-color: var(--bg-primary);
  backdrop-filter: blur(12px);
  z-index: 10;
  border-bottom: 1px solid var(--border-color);
}

.search-container {
  display: flex;
  align-items: center;
  padding: 12px 16px;
  gap: 12px;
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
}

.back-button:hover {
  background-color: var(--hover-color);
}

.search-wrapper {
  flex: 1;
  display: flex;
  align-items: center;
  background-color: var(--bg-secondary);
  border-radius: 9999px;
  padding: 10px 16px;
  position: relative;
}

.search-input {
  flex: 1;
  border: none;
  background: none;
  font-size: 15px;
  color: var(--text-primary);
  outline: none;
}

.search-input::placeholder {
  color: var(--text-secondary);
}

.clear-button {
  background: none;
  border: none;
  cursor: pointer;
  color: var(--text-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
}

.settings-button {
  background: none;
  border: none;
  cursor: pointer;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}


.explore-tabs, .search-tabs {
  display: flex;
  overflow-x: auto;
  scrollbar-width: none;
  -ms-overflow-style: none;
}

.explore-tabs::-webkit-scrollbar, .search-tabs::-webkit-scrollbar {
  display: none;
}

.tab {
  flex: 1;
  min-width: fit-content;
  height: 53px;
  background: none;
  border: none;
  color: var(--text-primary);
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  position: relative;
  transition: background-color 0.2s;
  white-space: nowrap;
  padding: 0 16px;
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

.explore-content {
  padding-bottom: 16px;
}

.news-section, .trending-section, .search-section {
  margin-bottom: 16px;
  border-bottom: 1px solid var(--border-color);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
}

h2 {
  font-size: 20px;
  font-weight: 700;
  margin: 0;
  color: var(--text-primary);
}

.more-button {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 16px;
}

.news-list {
  display: flex;
  flex-direction: column;
}

.news-item {
  display: flex;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  cursor: pointer;
}

.news-item:last-child {
  border-bottom: none;
}

.news-item:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

.news-content {
  flex: 1;
  margin-right: 12px;
}

.news-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  margin-bottom: 4px;
  font-size: 13px;
  color: var(--text-secondary);
}

.news-source {
  display: flex;
  align-items: center;
  margin-right: 4px;
}

.source-image {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  margin-right: 4px;
}

.news-time, .news-category, .news-posts {
  margin-right: 4px;
}

.news-title {
  font-size: 15px;
  font-weight: 500;
  color: var(--text-primary);
}

.news-image {
  width: 60px;
  height: 60px;
  border-radius: 12px;
  overflow: hidden;
  flex-shrink: 0;
}

.news-image img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.trending-list {
  display: flex;
  flex-direction: column;
}

.trending-item {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  cursor: pointer;
}

.trending-item:last-child {
  border-bottom: none;
}

.trending-item:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

.trending-name {
  font-size: 15px;
  font-weight: 500;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.trending-posts {
  font-size: 13px;
  color: var(--text-secondary);
}

.people-list, .tweets-list, .hashtags-list {
  display: flex;
  flex-direction: column;
}

.user-item {
  display: flex;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  cursor: pointer;
}

.user-item:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

.user-avatar {
  width: 48px;
  height: 48px;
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
  min-width: 0;
}

.user-name {
  font-weight: 700;
  font-size: 15px;
  display: flex;
  align-items: center;
  margin-bottom: 2px;
}

.verified-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  background-color: var(--primary-color);
  color: white;
  border-radius: 50%;
  font-size: 10px;
  margin-left: 4px;
}

.user-handle {
  font-size: 14px;
  color: var(--text-secondary);
  margin-bottom: 4px;
}

.user-bio {
  font-size: 14px;
  color: var(--text-primary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.follow-button {
  background-color: var(--text-primary);
  color: var(--bg-primary);
  border: none;
  border-radius: 9999px;
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.2s;
  height: fit-content;
  margin-left: 12px;
}

.follow-button:hover {
  background-color: var(--text-secondary);
}

.tweet-item {
  display: flex;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  cursor: pointer;
}

.tweet-item:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

.tweet-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  overflow: hidden;
  margin-right: 12px;
}

.tweet-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.tweet-content {
  flex: 1;
}

.tweet-header {
  display: flex;
  align-items: center;
  margin-bottom: 4px;
}

.tweet-author {
  font-weight: 700;
  margin-right: 4px;
}

.tweet-handle {
  color: var(--text-secondary);
  margin-left: 4px;
}

.tweet-text {
  margin-bottom: 12px;
  word-wrap: break-word;
}

.tweet-media {
  width: 100%;
  max-height: 300px;
  border-radius: 16px;
  overflow: hidden;
  margin-bottom: 12px;
}

.tweet-media img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.hashtag-item {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  cursor: pointer;
}

.hashtag-item:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

.hashtag-name {
  font-size: 15px;
  font-weight: 500;
  color: var(--primary-color);
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 24px 16px;
  text-align: center;
}

.empty-state p {
  font-size: 15px;
  color: var(--text-secondary);
}

@media (max-width: 768px) {
  .search-container {
    padding: 10px 12px;
  }

  .tab {
    height: 48px;
    font-size: 14px;
    padding: 0 12px;
  }

  h2 {
    font-size: 18px;
  }

  .news-title {
    font-size: 14px;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
  }

  .follow-button {
    padding: 6px 12px;
    font-size: 13px;
  }
}
</style>
