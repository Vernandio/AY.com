<script lang="ts">
import { createEventDispatcher } from "svelte";
import type { User, Notification, NotificationSetting} from "../types/type";
import Like from "../assets/Like.png";
import Repost from "../assets/Repost.png";
import Follow from "../assets/Follow.png";
import Community from "../assets/Community.png";
import Mention from "../assets/Mention.png";
import axios from "axios";

export let isDarkMode: boolean = false;
export let isMobile: boolean = false;
export let isTablet: boolean = false;

const dispatch = createEventDispatcher();

const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
if(!user){
  window.location.href = "/";
}

let notifications: Notification[] = [];
let filteredNotifications: Notification[] = [];
let currentTab: "all" | "verified" | "mentions" = "all";
let isLoading = true;
let notificationSetting: NotificationSetting; 

fetchNotifications();
fetchNotificationSetting();

async function fetchNotificationSetting() {
  try {
    isLoading = true;
    console.log("Fetching notifications for user:", user?.id);
    const response = await axios.get(`http://localhost:8080/get-notification-setting/${user?.id}`);
    notificationSetting = response.data.notification_setting;
  } catch (error) {
    console.error("Error fetching notifications:", error);
  }
  isLoading = false;
}

async function fetchNotifications() {
  try {
    isLoading = true;
    console.log("Fetching notifications for user:", user?.id);
    const response = await axios.get(`http://localhost:8080/get-notification/${user?.id}`);
    console.log("Notifications:", response.data.notification);
    notifications = response.data.notification;
    filterNotifications();
  } catch (error) {
    console.error("Error fetching notifications:", error);
  }
  isLoading = false;
}

function filterNotifications() {
  if (currentTab === "all") {
    notifications.filter(notification => {
      if (notificationSetting.is_like && notification.type === "like") {
        filteredNotifications = [...filteredNotifications, notification];
      }
      if (notificationSetting.is_repost && notification.type === "repost") {
        filteredNotifications = [...filteredNotifications, notification];
      }
      if (notificationSetting.is_follow && notification.type === "follow") {
        filteredNotifications = [...filteredNotifications, notification];
      }
      if (notificationSetting.is_mention && notification.type === "mention") {
        filteredNotifications = [...filteredNotifications, notification];
      }
      if (notificationSetting.is_community && notification.type === "community") {
        filteredNotifications = [...filteredNotifications, notification];
      }
    });
  } else if (currentTab === "mentions") {
    if(!notificationSetting.is_mention) {
      filteredNotifications = [];
      return;
    }
    filteredNotifications = notifications.filter(notification =>
      notification.type === "mention" || notification.content.toLowerCase().includes("mentioned you")
    );
  }
}

function changeTab(tab: "all" | "mentions") {
  currentTab = tab;
  filterNotifications();
}

function formatDate(dateString: string): string {
  if (!dateString) return "";

  const date = new Date(dateString);
  const now = new Date();
  const diff = now.getTime() - date.getTime();

  const days = Math.floor(diff / (1000 * 60 * 60 * 24));
  const hours = Math.floor(diff / (1000 * 60 * 60));
  const minutes = Math.floor(diff / (1000 * 60));

  if (days > 0) {
    return days === 1 ? "yesterday" : `${days}d`;
  } else if (hours > 0) {
    return `${hours}h`;
  } else if (minutes > 0) {
    return `${minutes}m`;
  } else {
    return "just now";
  }
}

function handleNotificationClick(notification: Notification) {
  if (notification.type === "like" || notification.type === "repost") {
    window.location.href = "/thread/" + notification.item_id;
  } else if (notification.type === "follow" || notification.type === "mention") {
    window.location.href = "/profile/" + notification.item_id;
  }else if (notification.type === "community") {
    window.location.href = "/community/" + notification.item_id;
  }
}
</script>

<div class="notifications">
  <div class="notifications-header">
    <div class="header-content">
      <h1>Notifications</h1>
    </div>
    <div class="tabs">
      <button
        class="tab {currentTab === "all" ? "active" : ""}"
        on:click={() => changeTab("all")}
      >
        All
      </button>
      <button
        class="tab {currentTab === "mentions" ? "active" : ""}"
        on:click={() => changeTab("mentions")}
      >
        Mentions
      </button>
    </div>
  </div>

  <div class="notifications-list">
    {#if isLoading}
      <div class="loading">
        <div class="loading-spinner"></div>
        <p>Loading notifications...</p>
      </div>
    {:else if filteredNotifications.length === 0}
      <div class="empty-state">
        <h2>
          {#if currentTab === "all"}
            No notifications yet
          {:else}
            No mentions yet
          {/if}
        </h2>
        <p>
          {#if currentTab === "all"}
            When you get notifications, they'll show up here.
          {:else}
            When someone mentions you, you'll see it here.
          {/if}
        </p>
      </div>
    {:else}
      {#each filteredNotifications as notification}
        <div class="notification-item" on:click={() => handleNotificationClick(notification)}>
          <div class="notification-icon {notification.type || "default"}">
            {#if notification.type === "mention"}
              <img class="back-img {isDarkMode && "dark-theme"}" src={Mention} />
            {:else if notification.type === "like"}
              <img class="back-img {isDarkMode && "dark-theme"}" src={Like} />
            {:else if notification.type === "repost"}
              <img class="back-img {isDarkMode && "dark-theme"}" src={Repost} />
            {:else if notification.type === "follow"}
              <img class="back-img {isDarkMode && "dark-theme"}" src={Follow} />
            {:else}
              <img class="back-img {isDarkMode && "dark-theme"}" src={Community} />
            {/if}
          </div>

          <div class="notification-content">
            <div class="notification-details">
              <div class="notification-text">{notification.content}</div>
              <div class="notification-time">{formatDate(notification.sent_at)}</div>
            </div>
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

.notifications {
  width: 100%;
  background-color: var(--bg-primary);
}

.notifications-header {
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

.settings-button:hover {
  background-color: var(--hover-color);
}

.settings-icon {
  width: 20px;
  height: 20px;
  color: var(--text-primary);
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

.notifications-list {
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

.notification-item {
  display: flex;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  transition: background-color 0.2s;
  cursor: pointer;
}

.notification-item:hover {
  background-color: rgba(255, 255, 255, 0.03);
}

.notification-icon {
  width: 32px;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  margin-right: 12px;
  padding-top: 4px;
}

.notification-icon.reply svg {
  color: var(--primary-color);
}

.notification-icon.poll svg {
  color: var(--primary-color);
}

.notification-icon.post svg {
  color: #794bc4;
}

.notification-icon.login svg {
  color: #f91880;
}

.notification-content {
  flex: 1;
  display: flex;
}

.user-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  overflow: hidden;
  margin-right: 12px;
}

.user-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.notification-details {
  flex: 1;
}

.notification-header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  margin-bottom: 4px;
}

.user-name {
  font-weight: 700;
  margin-right: 4px;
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
  margin-right: 4px;
}

.user-handle, .notification-time {
  color: var(--text-secondary);
  margin-right: 4px;
}

.notification-text, .reply-text, .poll-text, .post-text {
  color: var(--text-primary);
  word-wrap: break-word;
  margin-bottom: 4px;
}

.reply-text, .poll-text, .post-text {
  color: var(--text-secondary);
}

.notification-actions {
  margin-left: auto;
}

.more-button {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  padding: 0;
  font-size: 16px;
}

.more-button:hover {
  color: var(--primary-color);
}

.poll-details, .login-details {
  flex: 1;
}

@media (max-width: 768px) {
  .header-content {
    padding: 10px 12px;
    height: 48px;
  }

  h1 {
    font-size: 18px;
  }

  .tab {
    height: 48px;
    font-size: 14px;
  }

  .notification-item {
    padding: 10px 12px;
  }

  .notification-icon {
    width: 28px;
  }

  .user-avatar {
    width: 36px;
    height: 36px;
  }
}
</style>
