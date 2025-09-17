<script lang="ts">
  import type { Suggestion, Thread } from "../types/type";
  import Search from "../assets/Search.png";
  import { onMount } from "svelte";
  import axios from "axios";

  export let suggestions: Suggestion[];
  export let isDarkMode: boolean;

  interface HashtagCount {
    [key: string]: number;
  }

  interface Trend {
    category: string;
    time: string;
    topic: string;
    posts: number;
    tag: string;
  }

  let trendingHashtags: Trend[] = [];
  let isLoading: boolean = false;

  onMount(async () => {
    await fetchTrendingHashtags();
  });

  async function fetchTrendingHashtags() {
    try {
      isLoading = true;
      const response = await axios.get("http://localhost:8080/get-thread");
      const threads = response.data.thread || [];

      const hashtagCounts = extractHashtags(threads);

      trendingHashtags = convertToTrends(hashtagCounts).slice(0, 5);

      isLoading = false;
    } catch (error) {
      console.error("Error fetching trending hashtags:", error);
      isLoading = false;
    }
  }

  function extractHashtags(threads: Thread[]): HashtagCount {
    const hashtagCounts: HashtagCount = {};

    threads.forEach(thread => {
      if (!thread.content) return;

      const hashtags = thread.content.match(/#[\w\u0590-\u05ff]+/g) || [];

      hashtags.forEach((hashtag) => {
        if (hashtagCounts[hashtag]) {
          hashtagCounts[hashtag]++;
        } else {
          hashtagCounts[hashtag] = 1;
        }
      });
    });

    return hashtagCounts;
  }

  function convertToTrends(hashtagCounts: HashtagCount) {
    return Object.entries(hashtagCounts)
      .map(([hashtag, count]) => ({
        category: "Trending",
        time: "Now",
        topic: hashtag,
        posts: count,
        tag: hashtag.substring(1)
      }))
      .sort((a, b) => b.posts - a.posts);
  }

  function navigateToHashtag(tag: string) {
    window.location.href = `/explore/${tag}`;
  }

  function goPremium(){
    window.location.href = "/premium";
  }
</script>

<div class="trending-container">
  <div class="search-container">
    <div class="search-input">
      <img class="search-icon {isDarkMode && "dark-theme"}" src={Search} alt="Search" />
      <input type="text" placeholder="Search" />
    </div>
  </div>

  <div class="premium-card">
    <h2>Subscribe to Premium</h2>
    <p>Subscribe to unlock new features and if eligible, receive a share of revenue.</p>
    <button class="subscribe-button" on:click={goPremium}>Subscribe</button>
  </div>

  <div class="trending-section">
    <h2>What's happening</h2>

    {#if isLoading}
      <div class="loading-trends">
        <div class="loading-spinner"></div>
        <p>Loading trends...</p>
      </div>
    {:else if trendingHashtags.length === 0}
      <div class="no-trends">
        <p>No trending topics yet</p>
      </div>
    {:else}
      {#each trendingHashtags as trend}
        <div class="trending-item" on:click={() => navigateToHashtag(trend.tag)}>
          <div class="trending-category">{trend.category} · {trend.time}</div>
          <div class="trending-topic">{trend.topic}</div>
          <div class="trending-posts">{trend.posts} {trend.posts === 1 ? "post" : "posts"}</div>
        </div>
      {/each}
    {/if}
  </div>

  <div class="who-to-follow">
    <h2>Who to follow</h2>

    {#each suggestions as suggestion}
      <div class="suggestion-item">
        <div class="suggestion-avatar">
          <img src={suggestion.avatar || "/placeholder.svg"} alt={suggestion.name} />
        </div>
        <div class="suggestion-info">
          <div class="suggestion-name">{suggestion.name}</div>
          <div class="suggestion-handle">@{suggestion.handle}</div>
        </div>
        <button class="follow-button">Follow</button>
      </div>
    {/each}

    <a href="#more" class="show-more">Show more</a>
  </div>
</div>

<style>
  .dark-theme{
    filter: invert(1);
  }

  .trending-container {
    padding-top: 12px;
    position: fixed;
  }

  .search-container {
    position: sticky;
    top: 0;
    padding: 4px 0;
    z-index: 10;
    background-color: var(--bg-primary);
  }

  .search-input {
    position: relative;
    margin-bottom: 12px;
  }

  .search-icon {
    width: 16px;
    height: 16px;
    position: absolute;
    left: 12px;
    top: 50%;
    transform: translateY(-50%);
    color: var(--text-secondary);
  }

  input[type="text"] {
    width: 100%;
    padding: 12px 12px 12px 40px;
    border-radius: 9999px;
    border: none;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 15px;
    outline: none;
  }

  input[type="text"]::placeholder {
    color: var(--text-secondary);
  }

  .premium-card, .trending-section, .who-to-follow {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 16px;
    margin-bottom: 16px;
  }

  h2 {
    font-size: 20px;
    font-weight: 800;
    margin-bottom: 16px;
  }

  .premium-card p {
    font-size: 15px;
    margin-bottom: 16px;
    color: var(--text-primary);
  }

  .subscribe-button {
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

  .subscribe-button:hover {
    background-color: #1a8cd8;
  }

  .trending-item {
    cursor: pointer;
    padding: 12px 0;
    border-bottom: 1px solid var(--border-color);
  }

  .trending-item:hover {
    background: rgb(53, 52, 52);
  }

  .trending-item:last-child {
    border-bottom: none;
  }

  .trending-category, .trending-posts {
    font-size: 13px;
    color: var(--text-secondary);
  }

  .trending-topic {
    font-size: 15px;
    font-weight: 700;
    margin: 4px 0;
  }

  .show-more {
    display: block;
    color: var(--primary-color);
    font-size: 15px;
    margin-top: 16px;
    text-decoration: none;
  }

  .suggestion-item {
    display: flex;
    align-items: center;
    padding: 12px 0;
    border-bottom: 1px solid var(--border-color);
  }

  .suggestion-item:last-child {
    border-bottom: none;
  }

  .suggestion-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
  }

  .suggestion-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .suggestion-info {
    flex: 1;
  }

  .suggestion-name {
    font-weight: 700;
    font-size: 15px;
  }

  .suggestion-handle {
    color: var(--text-secondary);
    font-size: 15px;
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
  }
</style>