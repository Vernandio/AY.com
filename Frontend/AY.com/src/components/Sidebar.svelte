<script lang="ts">
  export let isDarkMode: boolean;
  export let toggleTheme: () => void;
  export let isMobile: boolean = false;

  import Home from "../assets/Home.png";
  import Search from "../assets/Search.png";
  import Notification from "../assets/Notification.png";
  import Message from "../assets/Message.png";
  import Bookmark from "../assets/Bookmark.png";
  import Community from "../assets/Community.png";
  import Premium from "../assets/Light_Logo_RemoveBG.png";
  import Profile from "../assets/Profile.png";
  import Settings from "../assets/Settings.png";
  import Verified from "../assets/Verified.png";
  import Placeholder from "../assets/Profile.png";
  import type { User } from "../types/type";
  import CreateThread from "./modals/CreateThread.svelte";

  const navItems = [
    { name: "Home", icon: Home },
    { name: "Explore", icon: Search },
    { name: "Notification", icon: Notification },
    { name: "Message", icon: Message },
    { name: "Bookmark", icon: Bookmark },
    { name: "Communities", icon: Community },
    { name: "Premium", icon: Premium },
    { name: "Profile", icon: Profile },
    { name: "Settings", icon: Settings }
  ];

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!user){
    window.location.href = "/";
  }

  let showPopup = false;

  function showLogoutPopup() {
    showPopup = !showPopup;
  }

  function logout() {
    localStorage.removeItem("user");
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    window.location.href = "/";
  }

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
  let currentPath: string = "";

  onMount(() => {
    currentPath = window.location.pathname.substring(1).toLowerCase();
  });
</script>

<aside class="sidebar">
  <div class="logo">
    <img src={Premium} class="logo-icon {isDarkMode && "dark-theme"}">
  </div>

  <nav class="nav-menu">
    {#each navItems as item}
      <a href={item.name === "Profile" ? `/profile/${user!.id}` : `/${item.name.toLowerCase()}`} class="nav-item">
        <img class="icon {isDarkMode && "dark-theme"}" src={item.icon} />
        <span class="label {currentPath === item.name.toLowerCase() ? "active" : ""}">{item.name}</span>
      </a>
    {/each}
  </nav>

  <button class="post-button" on:click={openComposeModal}>Post</button>

  <div class="user-profile">
    <button on:click={showLogoutPopup}>
      <div class="avatar">
        <img src={user?.profile_picture || Placeholder} alt="User avatar" />
      </div>
      <div class="user-info">
        <div class="user-lock">
          <div class="user-name {!isDarkMode && "black"}">{user?.name}</div>
          {#if user?.is_verified}
            <img class="verified-badge" src={Verified} />
          {/if}
        </div>
        <div class="user-handle">@{user?.username}</div>
      </div>
    </button>
    <button class="theme-toggle" on:click={toggleTheme}>
      {isDarkMode ? "☀️" : "🌙"}
    </button>
  </div>

  {#if showPopup}
    <div class="popup show">
      <div>Are you sure you want to log out?</div>
      <button on:click={logout}>Logout</button>
    </div>
  {/if}
</aside>

<CreateThread
    isOpen={showComposeModal}
    {isDarkMode}
    onClose={closeComposeModal}
    onPostCreated={handlePostCreated}
    isMobile={false}
/>

<style>
  .active {
    font-weight: 600;
  }

  .black{
    color: black;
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
    margin-top: 3px;
  }

  .user-profile button {
    display: flex;
    color: white;
    border: none;
    background: none;
  }

  .dark-theme{
    filter: invert(1);
  }

  .user-lock{
    display: flex;
    flex-direction: row;
  }

  .sidebar {
    width: 275px;
    height: 100vh;
    padding: 0 12px;
    display: flex;
    flex-direction: column;
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
  }

  .logo {
    margin-top: 10px;
  }

  .logo-icon {
    width: 60px;
    height: 60px;
    fill: var(--text-primary);
  }

  .nav-menu {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .nav-item {
    display: flex;
    align-items: center;
    padding: 12px;
    border-radius: 9999px;
    text-decoration: none;
    color: var(--text-primary);
    font-size: 18px;
    font-weight: 400;
    transition: background-color 0.2s;
  }

  .nav-item:hover {
    background-color: var(--hover-color);
  }

  .icon {
    height: 25px;
    margin-right: 12px;
    display: flex;
    align-items: center;
  }

  .post-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 10px 0;
    font-size: 15px;
    font-weight: 700;
    margin-top: 16px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .post-button:hover {
    background-color: #1a8cd8;
  }

  .user-profile {
    margin-top: 30px;
    margin-bottom: 12px;
    display: flex;
    padding: 10px;
    border-radius: 9999px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .user-profile:hover {
    background-color: var(--hover-color);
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

  .user-info {
    display: flex;
    flex-direction: column;
    justify-content: center;
  }

  .user-name {
    font-weight: 700;
    font-size: 15px;
  }

  .user-handle {
    color: var(--text-secondary);
    font-size: 15px;
  }

  .theme-toggle {
    margin-left: auto;
    background: none;
    border: none;
    font-size: 20px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .popup {
    position: fixed;
    top: 82%;
    left: 9%;
    transform: translate(-50%, -50%);
    background: rgba(0, 0, 0);
    color: white;
    padding: 20px;
    border-radius: 10px;
    display: none;
    z-index: 1000;
  }

  .popup.show {
    display: block;
  }

  .popup button {
    margin-top: 10px;
    background-color: #ff4d4d;
    color: white;
    padding: 10px;
    border: none;
    border-radius: 5px;
    cursor: pointer;
  }

  .popup button:hover {
    background-color: #ff3333;
  }
</style>