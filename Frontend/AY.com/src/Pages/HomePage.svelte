<script lang="ts">
  import { onMount } from "svelte";
  import type { User } from "../types/type";
  import { posts, trends, suggestions } from "../data/dummyData";
  import MobileNav from "../components/MobileNav.svelte";
  import Sidebar from "../components/Sidebar.svelte";
  import Feed from "../components/Feed.svelte";
  import Trending from "../components/Trending.svelte";
  import axios from "axios";

  let isDarkMode = true;
  let isMobile = false;
  let isTablet = false;

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!user){
    window.location.href = "/";
  }else {
    axios.get(`http://localhost:8080/get-notification-setting/${user.id}`)
      .then(response => {
        if (!response.data) {
          return axios.post("http://localhost:8080/create-notification-setting", {
            user_id: user.id,
          }).then(() => {
            console.log("Default notification settings created.");
          });
        } else {
          console.log("Notification settings fetched successfully:", response.data);
        }
      })
      .catch(error => {
        axios.post("http://localhost:8080/create-notification-setting", {
          user_id: user.id,
        }).then(() => {
          console.log("Default notification settings created.");
        });
        console.error("Error fetching or creating notification settings:", error);
      });
  }

  function toggleTheme() {
    isDarkMode = !isDarkMode;
    localStorage.setItem("theme", isDarkMode ? "dark" : "light");
    document.body.classList.toggle("light-theme", !isDarkMode);
    document.body.classList.toggle("dark-theme", isDarkMode);
  }

  function checkScreenSize() {
    isMobile = window.innerWidth < 768;
    isTablet = window.innerWidth >= 768 && window.innerWidth < 1024;
  }

  onMount(() => {
    const savedTheme = localStorage.getItem("theme") || "dark";
    isDarkMode = savedTheme === "dark";
    document.body.classList.toggle("light-theme", !isDarkMode);
    document.body.classList.toggle("dark-theme", isDarkMode);

    checkScreenSize();
    window.addEventListener("resize", checkScreenSize);

    return () => {
      window.removeEventListener("resize", checkScreenSize);
    };
  });
</script>

<div class="app-container {isDarkMode ? "dark-theme" : "light-theme"}">
  {#if isMobile}
    <MobileNav {isDarkMode} {toggleTheme} />
  {:else}
    <Sidebar {isDarkMode} {toggleTheme} />
  {/if}

  <main class="main-content">
    <Feed {isMobile} {isTablet} {posts} {isDarkMode} />
  </main>

  {#if !isMobile && !isTablet}
    <aside class="right-sidebar">
      <Trending {trends} {suggestions} {isDarkMode} />
    </aside>
  {/if}
</div>

<style>
  :global(body) {
    margin: 0;
    padding: 0;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
    transition: background-color 0.3s ease, color 0.3s ease;
  }

  :global(body.dark-theme) {
    background-color: #000;
    color: #fff;
  }

  :global(body.light-theme) {
    background-color: #fff;
    color: #000;
  }

  .app-container {
    display: flex;
    min-height: 100vh;
    width: 100%;
  }

  .main-content {
    flex: 1;
    border-left: 1px solid var(--border-color);
    border-right: 1px solid var(--border-color);
    min-width: 0;
  }

  .right-sidebar {
    width: 350px;
    padding: 0 16px;
  }

  :global(:root) {
    --primary-color: #1d9bf0;
    --hover-color: rgba(29, 155, 240, 0.1);
  }

  :global(.dark-theme) {
    --bg-primary: #000;
    --bg-secondary: #16181c;
    --text-primary: #fff;
    --text-secondary: #71767b;
    --border-color: #2f3336;
  }

  :global(.light-theme) {
    --bg-primary: #fff;
    --bg-secondary: #f7f9fa;
    --text-primary: #0f1419;
    --text-secondary: #536471;
    --border-color: #eff3f4;
  }

  @media (max-width: 1024px) {
    .right-sidebar {
      width: 290px;
    }
  }

  @media (max-width: 767px) {
    .app-container {
      flex-direction: column;
    }

    .main-content {
      border-left: none;
      border-right: none;
    }
  }
</style>