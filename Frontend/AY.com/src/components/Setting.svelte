<script lang="ts">
import { createEventDispatcher } from "svelte";
import { onMount } from "svelte";
import type { NotificationSetting, User } from "../types/type";
import Back from "../assets/Back.png";
import axios from "axios";

export let isDarkMode: boolean = false;
export let isMobile: boolean = false;
export let isTablet: boolean = false;

const dispatch = createEventDispatcher();

const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
if(!user){
  window.location.href = "/";
}

let currentSection: "account" | "security" | "display" | "notifications" | "blocked" = "account";
let isLoading = false;

let isPrivateAccount = user?.is_private;

let fontSize = "medium";
let primaryColor = "#1DA1F2";

let blockedAccounts: User[] = [];
let isBlockedLoading = false;

async function fetchBlockedAccounts() {
  if (!user) return;

  try {
    isBlockedLoading = true;
    const response = await axios.get(`http://localhost:8080/get-block/${user.id}`);
    blockedAccounts = response.data.user || [];
    isBlockedLoading = false;
  } catch (error) {
    console.error("Error fetching blocked accounts:", error);
    isBlockedLoading = false;
  }
}

async function unblock(accountId: string) {
  if (!user) return;

  try {
    await axios.delete(`http://localhost:8080/unblock/${user.id}/${accountId}`);
    fetchBlockedAccounts();
  } catch (error) {
    console.error("Error unblocking account:", error);
    alert("Failed to unblock account. Please try again.");
  }
}

let notificationSettings: NotificationSetting;
let isNotificationLoading = false;

async function fetchNotificationSettings() {
  if (!user) return;

  try {
    isNotificationLoading = true;
    const response = await axios.get(`http://localhost:8080/get-notification-setting/${user.id}`);
    if (response.data && response.data.notification_setting) {
      notificationSettings = response.data.notification_setting;
    }
    isNotificationLoading = false;
  } catch (error) {
    console.error("Error fetching notification settings:", error);
    isNotificationLoading = false;
  }
}

async function saveNotificationSettings() {
  if (!user) return;

  try {
    isLoading = true;
    await axios.patch("http://localhost:8080/update-notification-setting", {
      user_id: user.id,
      is_like: notificationSettings.is_like,
      is_repost: notificationSettings.is_repost,
      is_follow: notificationSettings.is_follow,
      is_mention: notificationSettings.is_mention,
      is_community: notificationSettings.is_community
    });

    isLoading = false;
    alert("Notification settings saved successfully!");
  } catch (error) {
    console.error("Error saving notification settings:", error);
    isLoading = false;
    alert("Failed to save notification settings. Please try again.");
  }
}

onMount(() => {
  fetchNotificationSettings();
  fetchBlockedAccounts();
  setTimeout(() => {
    isPrivateAccount = user?.is_private;
    fontSize = ["small", "medium", "large"][Math.floor(Math.random() * 3)];
    primaryColor = ["#1DA1F2", "#794bc4", "#17bf63"][Math.floor(Math.random() * 3)];
  }, 500);
});

async function saveSettings() {
  try {
    isLoading = true;
    console.log("Saving settings...", isPrivateAccount);
    // await axios.post(`http://localhost:8080/update-user-settings/${user?.id}`, {
    //   is_private: isPrivateAccount,
    //   font_size: fontSize,
    //   primary_color: primaryColor,
    //   notification_settings: notificationSettings
    // });

    // Mock success
    setTimeout(() => {
      isLoading = false;
      alert("Settings saved successfully!");
    }, 1000);
  } catch (error) {
    console.error("Error saving settings:", error);
    isLoading = false;
    alert("Failed to save settings. Please try again.");
  }
}

async function savePrivate() {
  try {
    isLoading = true;
    let isPrivate: string;
    if(isPrivateAccount){
      isPrivate = "true";
    }else{
      isPrivate = "false";
    }
    await axios.patch(`http://localhost:8080/set-private/${user?.id}/${isPrivate}`);
    const tempUser: User= user!;
    tempUser.is_private = isPrivateAccount!;
    localStorage.removeItem("user");
    localStorage.setItem("user", JSON.stringify(tempUser));

    // Mock success
    setTimeout(() => {
      isLoading = false;
      alert("Settings saved successfully!");
    }, 1000);
  } catch (error) {
    console.error("Error saving settings:", error);
    isLoading = false;
    alert("Failed to save settings. Please try again.");
  }
}

async function deactivateAccount() {
  if (confirm("Are you sure you want to deactivate your account? This action cannot be undone.")) {
    await axios.patch(`http://localhost:8080/deactivate/${user?.id}`);

    // Mock success
    alert("Your account has been deactivated. You will be logged out.");
    localStorage.removeItem("user");
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    window.location.href = "/";
  }
}

function goBack() {
  window.history.back();
}
</script>

<div class="settings">
  <div class="settings-header">
    <div class="header-content">
      <button class="back-button" on:click={goBack}>
        <img class="back-img {isDarkMode && "dark-theme"}" src={Back} />
      </button>
      <h1>Settings</h1>
    </div>
  </div>

  <div class="settings-container">
    <div class="settings-sidebar">
      <button
        class="sidebar-item {currentSection === "account" ? "active" : ""}"
        on:click={() => currentSection = "account"}
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="sidebar-icon">
          <path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2" />
          <circle cx="12" cy="7" r="4" />
        </svg>
        <span>Your Account</span>
      </button>
      <button
        class="sidebar-item {currentSection === "security" ? "active" : ""}"
        on:click={() => currentSection = "security"}
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="sidebar-icon">
          <rect width="18" height="11" x="3" y="11" rx="2" ry="2" />
          <path d="M7 11V7a5 5 0 0 1 10 0v4" />
        </svg>
        <span>Security</span>
      </button>
      <button
        class="sidebar-item {currentSection === "display" ? "active" : ""}"
        on:click={() => currentSection = "display"}
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="sidebar-icon">
          <circle cx="12" cy="12" r="10" />
          <path d="M12 16v-4" />
          <path d="M12 8h.01" />
        </svg>
        <span>Display</span>
      </button>
      <button
        class="sidebar-item {currentSection === "notifications" ? "active" : ""}"
        on:click={() => currentSection = "notifications"}
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="sidebar-icon">
          <path d="M6 8a6 6 0 0 1 12 0c0 7 3 9 3 9H3s3-2 3-9" />
          <path d="M10.3 21a1.94 1.94 0 0 0 3.4 0" />
        </svg>
        <span>Notifications</span>
      </button>
      <button
        class="sidebar-item {currentSection === "blocked" ? "active" : ""}"
        on:click={() => currentSection = "blocked"}
      >
        <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="sidebar-icon">
          <circle cx="12" cy="12" r="10" />
          <path d="m4.93 4.93 14.14 14.14" />
        </svg>
        <span>Blocked Accounts</span>
      </button>
    </div>

    <div class="settings-content">
      {#if currentSection === "account"}
        <div class="settings-section">
          <h2>Your Account</h2>
          <p class="section-description">See information about your account, download an archive of your data, or learn about your account deactivation options.</p>

          <div class="settings-card">
            <h3>Account information</h3>
            <div class="account-info">
              <div class="info-item">
                <span class="info-label">Username</span>
                <span class="info-value">@{user?.username}</span>
              </div>
              <div class="info-item">
                <span class="info-label">Email</span>
                <span class="info-value">{user?.email}</span>
              </div>
              <div class="info-item">
                <span class="info-label">Created</span>
                <span class="info-value">{new Date(user?.created_at || "").toLocaleDateString()}</span>
              </div>
            </div>
          </div>

          <div class="settings-card danger">
            <h3>Deactivate account</h3>
            <p>This will deactivate your account. You can reactivate it at any time by logging in.</p>
            <button class="danger-button" on:click={deactivateAccount}>
              Deactivate
            </button>
          </div>
        </div>
      {:else if currentSection === "security"}
        <div class="settings-section">
          <h2>Security and Privacy</h2>
          <p class="section-description">Manage your account's security and privacy settings.</p>

          <div class="settings-card">
            <h3>Account privacy</h3>
            <div class="setting-item">
              <div class="setting-info">
                <span class="setting-label">Private account</span>
                <span class="setting-description">When your account is private, only people you approve can see your posts and your complete profile.</span>
              </div>
              <label class="toggle">
                <input type="checkbox" bind:checked={isPrivateAccount}>
                <span class="toggle-slider"></span>
              </label>
            </div>
          </div>

          <div class="settings-actions">
            <button class="primary-button" on:click={savePrivate} disabled={isLoading}>
              {isLoading ? "Saving..." : "Save changes"}
            </button>
          </div>
        </div>
      {:else if currentSection === "display"}
        <div class="settings-section">
          <h2>Display</h2>
          <p class="section-description">Manage your font size, color, and background. These settings affect all the X accounts on this browser.</p>

          <div class="settings-card">
            <h3>Font size</h3>
            <div class="font-size-options">
              <label class="radio-option">
                <input type="radio" name="fontSize" value="small" bind:group={fontSize}>
                <span class="radio-label small-text">Small</span>
              </label>
              <label class="radio-option">
                <input type="radio" name="fontSize" value="medium" bind:group={fontSize}>
                <span class="radio-label medium-text">Medium</span>
              </label>
              <label class="radio-option">
                <input type="radio" name="fontSize" value="large" bind:group={fontSize}>
                <span class="radio-label large-text">Large</span>
              </label>
            </div>
          </div>

          <div class="settings-card">
            <h3>Color</h3>
            <div class="color-options">
              <label class="color-option">
                <input type="radio" name="color" value="#1DA1F2" bind:group={primaryColor}>
                <span class="color-circle" style="background-color: #1DA1F2;"></span>
              </label>
              <label class="color-option">
                <input type="radio" name="color" value="#794bc4" bind:group={primaryColor}>
                <span class="color-circle" style="background-color: #794bc4;"></span>
              </label>
              <label class="color-option">
                <input type="radio" name="color" value="#17bf63" bind:group={primaryColor}>
                <span class="color-circle" style="background-color: #17bf63;"></span>
              </label>
              <label class="color-option">
                <input type="radio" name="color" value="#f45d22" bind:group={primaryColor}>
                <span class="color-circle" style="background-color: #f45d22;"></span>
              </label>
              <label class="color-option">
                <input type="radio" name="color" value="#e0245e" bind:group={primaryColor}>
                <span class="color-circle" style="background-color: #e0245e;"></span>
              </label>
            </div>
          </div>

          <div class="settings-actions">
            <button class="primary-button" on:click={saveSettings} disabled={isLoading}>
              {isLoading ? "Saving..." : "Save changes"}
            </button>
          </div>
        </div>
      {:else if currentSection === "notifications"}
        <div class="settings-section">
          <h2>Notifications</h2>
          <p class="section-description">Select the kinds of notifications you get about your activities, interests, and recommendations.</p>

          {#if isNotificationLoading}
            <div class="loading-state">
              <div class="loading-spinner"></div>
              <p>Loading notification settings...</p>
            </div>
          {:else}
            <div class="settings-card">
              <h3>Preferences</h3>
              <div class="setting-item">
                <div class="setting-info">
                  <span class="setting-label">Likes</span>
                  <span class="setting-description">Email me when someone likes my post</span>
                </div>
                <label class="toggle">
                  <input type="checkbox" bind:checked={notificationSettings.is_like}>
                  <span class="toggle-slider"></span>
                </label>
              </div>
              <div class="setting-item">
                <div class="setting-info">
                  <span class="setting-label">Reposts</span>
                  <span class="setting-description">Email me when someone reposts my post</span>
                </div>
                <label class="toggle">
                  <input type="checkbox" bind:checked={notificationSettings.is_repost}>
                  <span class="toggle-slider"></span>
                </label>
              </div>
              <div class="setting-item">
                <div class="setting-info">
                  <span class="setting-label">Follows</span>
                  <span class="setting-description">Email me when someone follows me</span>
                </div>
                <label class="toggle">
                  <input type="checkbox" bind:checked={notificationSettings.is_follow}>
                  <span class="toggle-slider"></span>
                </label>
              </div>
              <div class="setting-item">
                <div class="setting-info">
                  <span class="setting-label">Mentions</span>
                  <span class="setting-description">Email me when someone mentions me</span>
                </div>
                <label class="toggle">
                  <input type="checkbox" bind:checked={notificationSettings.is_mention}>
                  <span class="toggle-slider"></span>
                </label>
              </div>
              <div class="setting-item">
                <div class="setting-info">
                  <span class="setting-label">Community</span>
                  <span class="setting-description">Email me about community activity</span>
                </div>
                <label class="toggle">
                  <input type="checkbox" bind:checked={notificationSettings.is_community}>
                  <span class="toggle-slider"></span>
                </label>
              </div>
            </div>

            <div class="settings-actions">
              <button class="primary-button" on:click={saveNotificationSettings} disabled={isLoading}>
                {isLoading ? "Saving..." : "Save changes"}
              </button>
            </div>
          {/if}
        </div>
      {:else if currentSection === "blocked"}
        <div class="settings-section">
          <h2>Blocked Accounts</h2>
          <p class="section-description">When you block someone, they won't be able to follow or message you, and you won't see notifications from them.</p>

          {#if isBlockedLoading}
            <div class="loading-state">
              <div class="loading-spinner"></div>
              <p>Loading blocked accounts...</p>
            </div>
          {:else if blockedAccounts.length === 0}
            <div class="empty-state">
              <h3>You haven't blocked anyone</h3>
              <p>When you block accounts, they'll show up here.</p>
            </div>
          {:else}
            <div class="settings-card">
              <h3>Blocked accounts</h3>
              {#each blockedAccounts as account}
                <div class="blocked-account">
                  <div class="account-avatar">
                    <img src={account.profile_picture || "/placeholder.svg"} alt={account.name} />
                  </div>
                  <div class="account-info">
                    <div class="account-name">{account.name}</div>
                    <div class="account-handle">@{account.username}</div>
                  </div>
                  <button class="unblock-button" on:click={() => unblock(account.id)}>
                    Unblock
                  </button>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    </div>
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

.settings {
  width: 100%;
  background-color: var(--bg-primary);
}

.settings-header {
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
  padding: 12px 16px;
  height: 53px;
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

.back-icon {
  width: 20px;
  height: 20px;
  color: var(--text-primary);
}

h1 {
  font-size: 20px;
  font-weight: 700;
  margin: 0;
  color: var(--text-primary);
}

.settings-container {
  display: flex;
  min-height: calc(100vh - 53px);
}

.settings-sidebar {
  width: 280px;
  border-right: 1px solid var(--border-color);
  padding: 16px 0;
}

.sidebar-item {
  display: flex;
  align-items: center;
  width: 100%;
  padding: 12px 16px;
  background: none;
  border: none;
  color: var(--text-primary);
  font-size: 15px;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.2s;
}

.sidebar-item:hover {
  background-color: var(--hover-color);
}

.sidebar-item.active {
  font-weight: 700;
}

.sidebar-icon {
  width: 20px;
  height: 20px;
  margin-right: 12px;
}

.settings-content {
  flex: 1;
  padding: 16px;
}

h2 {
  font-size: 24px;
  font-weight: 700;
  margin: 0 0 8px;
  color: var(--text-primary);
}

.section-description {
  font-size: 15px;
  color: var(--text-secondary);
  margin-bottom: 24px;
}

.settings-card {
  background-color: var(--bg-secondary);
  border-radius: 16px;
  padding: 16px;
  margin-bottom: 16px;
}

.settings-card.danger {
  border: 1px solid rgba(255, 0, 0, 0.3);
}

h3 {
  font-size: 18px;
  font-weight: 700;
  margin: 0 0 16px;
  color: var(--text-primary);
}

.account-info {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.info-item {
  display: flex;
  flex-direction: column;
}

.info-label {
  font-size: 13px;
  color: var(--text-secondary);
}

.info-value {
  font-size: 15px;
  font-weight: 500;
}

.setting-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid var(--border-color);
}

.setting-item:last-child {
  border-bottom: none;
}

.setting-info {
  flex: 1;
  margin-right: 16px;
}

.setting-label {
  display: block;
  font-size: 15px;
  font-weight: 500;
  margin-bottom: 4px;
}

.setting-description {
  font-size: 13px;
  color: var(--text-secondary);
}

.toggle {
  position: relative;
  display: inline-block;
  width: 44px;
  height: 24px;
}

.toggle input {
  opacity: 0;
  width: 0;
  height: 0;
}

.toggle-slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: var(--border-color);
  transition: .4s;
  border-radius: 24px;
}

.toggle-slider:before {
  position: absolute;
  content: "";
  height: 20px;
  width: 20px;
  left: 2px;
  bottom: 2px;
  background-color: white;
  transition: .4s;
  border-radius: 50%;
}

input:checked + .toggle-slider {
  background-color: var(--primary-color);
}

input:checked + .toggle-slider:before {
  transform: translateX(20px);
}

.font-size-options {
  display: flex;
  gap: 16px;
}

.radio-option {
  display: flex;
  align-items: center;
  cursor: pointer;
}

.radio-option input {
  margin-right: 8px;
}

.small-text {
  font-size: 13px;
}

.medium-text {
  font-size: 15px;
}

.large-text {
  font-size: 17px;
}

.color-options {
  display: flex;
  gap: 16px;
}

.color-option {
  display: flex;
  align-items: center;
  cursor: pointer;
}

.color-option input {
  display: none;
}

.color-circle {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 2px solid transparent;
  transition: border-color 0.2s;
}

input:checked + .color-circle {
  border-color: var(--text-primary);
}

.settings-actions {
  margin-top: 24px;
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

.primary-button:disabled {
  background-color: var(--border-color);
  cursor: not-allowed;
}

.secondary-button {
  background-color: transparent;
  color: var(--primary-color);
  border: 1px solid var(--primary-color);
  border-radius: 9999px;
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.2s;
}

.secondary-button:hover {
  background-color: rgba(29, 161, 242, 0.1);
}

.danger-button {
  margin-top: 10px;
  background-color: transparent;
  color: #e0245e;
  border: 1px solid #e0245e;
  border-radius: 9999px;
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.2s;
}

.danger-button:hover {
  background-color: rgba(224, 36, 94, 0.1);
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px 20px;
  text-align: center;
}

.empty-state h3 {
  font-size: 20px;
  margin-bottom: 8px;
}

.empty-state p {
  font-size: 15px;
  color: var(--text-secondary);
}

.blocked-account {
  display: flex;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid var(--border-color);
}

.blocked-account:last-child {
  border-bottom: none;
}

.account-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  overflow: hidden;
  margin-right: 12px;
}

.account-avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.account-info {
  flex: 1;
}

.account-name {
  font-weight: 700;
  font-size: 15px;
}

.account-handle {
  font-size: 14px;
  color: var(--text-secondary);
}

.unblock-button {
  background-color: transparent;
  color: var(--primary-color);
  border: 1px solid var(--primary-color);
  border-radius: 9999px;
  padding: 6px 12px;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: background-color 0.2s;
}

.unblock-button:hover {
  background-color: rgba(29, 161, 242, 0.1);
}

@media (max-width: 768px) {
  .settings-container {
    flex-direction: column;
  }

  .settings-sidebar {
    width: 100%;
    border-right: none;
    border-bottom: 1px solid var(--border-color);
    padding: 8px 0;
  }

  .sidebar-item {
    padding: 10px 16px;
  }

  .settings-content {
    padding: 12px;
  }

  h2 {
    font-size: 20px;
  }

  h3 {
    font-size: 16px;
  }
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
</style>
