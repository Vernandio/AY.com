<script lang="ts">
  export let isDarkMode: boolean;
  export let toggleTheme: () => void;

  import Home from "../assets/Home.png";
  import Search from "../assets/Search.png";
  import Notification from "../assets/Notification.png";
  import Message from "../assets/Message.png";
  import Community from "../assets/Community.png";
  import Premium from "../assets/Light_Logo_RemoveBG.png";
  import Add from "../assets/Feather_Add.png";
  import Placeholder from "../assets/Profile.png";
  import CreateThread from "./modals/CreateThread.svelte";

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!user){
    window.location.href = "/";
  }

  const navItems = [
    { name: "Home", icon: Home },
    { name: "Explore", icon: Search },
    { name: "Notifications", icon: Notification },
    { name: "Messages", icon: Message },
    { name: "Communities", icon: Community },
    { name: "Premium", icon: Premium },
  ];

  let showComposeModal = false;

  function openComposeModal() {
    showComposeModal = true;
  }

  function closeComposeModal() {
    showComposeModal = false;
  }

  function handlePostCreated() {
    const event = new CustomEvent("post-created");
    window.dispatchEvent(event);
  }

  import { onMount } from "svelte";
  import type { User } from "../types/type";
  let currentPath: string = "";

  onMount(() => {
    currentPath = window.location.pathname.substring(1).toLowerCase();
  });

  function navigateProfile(){
    window.location.href = `/profile/${user?.id}`;
  }
</script>

<div class="mobile-nav">
  <div class="mobile-header">
    <div class="avatar" on:click={navigateProfile}>
      <img src={user?.profile_picture || Placeholder} alt="User avatar" />
    </div>
    <div class="logo">
      <img src={Premium} class="logo-icon {isDarkMode && "dark-theme"}">
    </div>
    <button class="theme-toggle" on:click={toggleTheme}>
      {isDarkMode ? "☀️" : "🌙"}
    </button>
  </div>

  {#if currentPath === "home"}
    <div class="mobile-tabs">
      <button class="mobile-tab active">For you</button>
      <button class="mobile-tab">Following</button>
    </div>
  {/if}

  <div class="mobile-bottom-nav">
    {#each navItems as item}
      <a href="#{item.name.toLowerCase()}" class="nav-item">
        <img class="bottom-nav-item {isDarkMode && "dark-theme"}" src={item.icon} />
      </a>
    {/each}
  </div>

  <button class="mobile-post-button" on:click={openComposeModal}>
    <img class="bottom-nav-item {isDarkMode && "dark-theme"}" style="height: 45px;" src={Add} />
  </button>
</div>

<CreateThread
    isOpen={showComposeModal}
    {isDarkMode}
    onClose={closeComposeModal}
    onPostCreated={handlePostCreated}
    isMobile={true}
/>

<style>
  .dark-theme{
    filter: invert(1);
  }

  .bottom-nav-item{
    height: 35px;
  }

  .mobile-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .avatar {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    overflow: hidden;
  }

  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .logo-icon {
    width: 28px;
    height: 28px;
    fill: var(--text-primary);
  }

  .theme-toggle {
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
  }

  .mobile-tabs {
    display: flex;
    border-bottom: 1px solid var(--border-color);
  }

  .mobile-tab {
    flex: 1;
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 15px;
    font-weight: 500;
    padding: 16px 0;
    cursor: pointer;
    position: relative;
  }

  .mobile-tab.active::after {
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

  .mobile-bottom-nav {
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    display: flex;
    justify-content: space-around;
    background-color: var(--bg-primary);
    border-top: 1px solid var(--border-color);
    padding: 10px 0;
    z-index: 100;
  }

  .bottom-nav-item {
    font-size: 20px;
    color: var(--text-primary);
    text-decoration: none;
    padding: 8px 16px;
    border-radius: 8px;
    transition: background-color 0.2s;
  }

  .bottom-nav-item:hover {
    background-color: var(--hover-color);
  }

  .mobile-post-button {
    position: fixed;
    bottom: 70px;
    right: 20px;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    background-color: var(--primary-color);
    color: white;
    border: none;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.3);
    z-index: 100;
  }
</style>