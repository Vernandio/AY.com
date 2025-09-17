<script lang="ts">
  import { onMount } from "svelte";
  import axios from "axios";
  import type { User } from "../../types/type";

  export let isOpen: boolean = false;
  export let user: User | null = null;
  export let isDarkMode: boolean = false;
  export let onClose: () => void;
  export let onProfileUpdated: () => void;

  let name: string = "";
  let username: string = "";
  let email: string = "";
  let password: string = "";
  let newPassword: string = "";
  let confirmPassword: string = "";
  let gender: string = "";
  let bio: string = "";
  let dobDay: string = "";
  let dobMonth: string = "";
  let dobYear: string = "";
  let securityQuestion: string = "";
  let securityAnswer: string = "";

  let profilePictureFile: File | null = null;
  let bannerFile: File | null = null;
  let profilePicturePreview: string | null = null;
  let bannerPreview: string | null = null;

  let isLoading: boolean = false;
  let errorMessage: string = "";
  let successMessage: string = "";

  let days: number[] = [];
  let years: number[] = [];

  onMount(() => {
    if (user) {
      name = user.name || "";
      username = user.username || "";
      email = user.email || "";
      gender = user.gender || "";
      bio = user.bio || "";

      if (user.date_of_birth) {
        const dob = new Date(user.date_of_birth);
        dobDay = dob.getDate().toString();
        dobMonth = (dob.getMonth() + 1).toString();
        dobYear = dob.getFullYear().toString();
      }

      profilePicturePreview = user.profile_picture || null;
      bannerPreview = user.banner || null;
    }

    days = Array.from({ length: 31 }, (_, i) => i + 1);
    const currentYear = new Date().getFullYear();
    years = Array.from({ length: 101 }, (_, i) => currentYear - i);
  });

  function handleProfilePictureChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      profilePictureFile = input.files[0];

      const reader = new FileReader();
      reader.onload = (e) => {
        profilePicturePreview = e.target?.result as string;
      };
      reader.readAsDataURL(profilePictureFile);
    }
  }

  function handleBannerChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      bannerFile = input.files[0];

      const reader = new FileReader();
      reader.onload = (e) => {
        bannerPreview = e.target?.result as string;
      };
      reader.readAsDataURL(bannerFile);
    }
  }

  async function handleSubmit() {
    if (!user) return;

    if (newPassword && newPassword !== confirmPassword) {
      errorMessage = "New passwords don't match";
      return;
    }

    isLoading = true;
    errorMessage = "";
    successMessage = "";

    try {
      const formData = new FormData();

      formData.append("user_id", user.id);
      formData.append("name", name);
      formData.append("username", username);
      formData.append("email", email);
      formData.append("security_question", securityQuestion);
      formData.append("security_answer", securityAnswer);

      if (password && newPassword) {
        formData.append("old_password", password);
        formData.append("new_password", newPassword);
      }

      formData.append("gender", gender);
      formData.append("bio", bio);

      if (dobDay && dobMonth && dobYear) {
        const dobMonthFormatted = String(dobMonth).padStart(2, "0");
        const dobDayFormatted = String(dobDay).padStart(2, "0");
        const dateOfBirth = `${dobYear}-${dobMonthFormatted}-${dobDayFormatted}`;
        formData.append("date_of_birth", dateOfBirth);
      }

      if (profilePictureFile) {
        formData.append("profile_picture", profilePictureFile);
      }

      if (bannerFile) {
        formData.append("banner", bannerFile);
      }

      for (const [key, value] of formData.entries()) {
        console.log(`${key}:`, value);
      }

      const response = await axios.patch("http://localhost:8080/edit-profile", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });

      successMessage = "Profile updated successfully!";

      // if (response.data.user) {
      //   localStorage.setItem('user', JSON.stringify(response.data.user));
      // }

      onProfileUpdated();

      setTimeout(() => {
        onClose();
      }, 1500);

    } catch (error) {
      if (axios.isAxiosError(error)) {
        errorMessage = `${error.response?.data?.message || "Unknown error"}. ${error.message}`;
      } else {
        errorMessage = "An unexpected error occurred.";
        console.error("Unexpected error:", error);
      }
    } finally {
      isLoading = false;
    }
  }
</script>

{#if isOpen}
  <div class="modal-overlay" on:click={onClose}>
    <div class="modal-content" on:click|stopPropagation>
      <div class="modal-header">
        <div class="header-actions">
          <button class="close-button" on:click={onClose}>✕</button>
          <h2>Edit profile</h2>
          <button
            class="save-button"
            on:click={handleSubmit}
            disabled={isLoading}
          >
            {isLoading ? "Saving..." : "Save"}
          </button>
        </div>
      </div>

      <div class="modal-body">
        {#if errorMessage}
          <div class="error-message">{errorMessage}</div>
        {/if}

        {#if successMessage}
          <div class="success-message">{successMessage}</div>
        {/if}

        <div class="banner-container">
          {#if bannerPreview}
            <img src={bannerPreview || "/placeholder.svg"} alt="Banner preview" class="banner-preview" />
          {:else}
            <div class="banner-placeholder"></div>
          {/if}
          <label class="upload-banner-label">
            <input
              type="file"
              accept="image/*"
              on:change={handleBannerChange}
              class="hidden-input"
            />
            <div class="upload-icon">📷</div>
          </label>

          <div class="profile-picture-container">
            {#if profilePicturePreview}
              <img src={profilePicturePreview || "/placeholder.svg"} alt="Profile picture preview" class="profile-picture-preview" />
            {:else}
              <div class="profile-picture-placeholder"></div>
            {/if}
            <label class="upload-profile-label">
              <input
                type="file"
                accept="image/*"
                on:change={handleProfilePictureChange}
                class="hidden-input"
              />
              <div class="upload-icon">📷</div>
            </label>
          </div>
        </div>

        <div class="form-section">
          <div class="form-group">
            <label for="name">Name</label>
            <input
              type="text"
              id="name"
              class="form-control"
              bind:value={name}
              maxlength="50"
            />
            <div class="character-count">{name.length}/50</div>
          </div>

          <div class="form-group">
            <label for="username">Username</label>
            <input
              type="text"
              id="username"
              class="form-control"
              bind:value={username}
              maxlength="15"
            />
            <div class="character-count">{username.length}/15</div>
          </div>

          <div class="form-group">
            <label for="bio">Bio</label>
            <textarea
              id="bio"
              class="form-control"
              bind:value={bio}
              maxlength="160"
              rows="3"
            ></textarea>
            <div class="character-count">{bio.length}/160</div>
          </div>

          <div class="form-group">
            <label for="email">Email</label>
            <input
              type="email"
              id="email"
              class="form-control"
              bind:value={email}
            />
          </div>

          <div class="form-group">
            <label for="gender">Gender</label>
            <select id="gender" class="form-control" bind:value={gender}>
              <option value="" disabled>Select gender</option>
              <option value="male">Male</option>
              <option value="female">Female</option>
            </select>
          </div>

          <div class="form-group">
            <label>Date of Birth</label>
            <div class="date-selects">
              <select bind:value={dobMonth}>
                <option value="" disabled>Month</option>
                {#each [
                  "January", "February", "March", "April", "May", "June",
                  "July", "August", "September", "October", "November", "December"
                ] as month, i}
                  <option value={i + 1}>{month}</option>
                {/each}
              </select>

              <select bind:value={dobDay}>
                <option value="" disabled>Day</option>
                {#each days as day}
                  <option value={day}>{day}</option>
                {/each}
              </select>

              <select bind:value={dobYear}>
                <option value="" disabled>Year</option>
                {#each years as year}
                  <option value={year}>{year}</option>
                {/each}
              </select>
            </div>
          </div>


          <div class="form-group">
            <select class="form-control" bind:value={securityQuestion} required>
                <option value="" disabled selected>Select a security question</option>
                <option value="What was the name of your first pet?">What was the name of your first pet?</option>
                <option value="What city were you born in?">What city were you born in?</option>
                <option value="What is your favorite video game?">What is your favorite video game?</option>
                <option value="What was the name of your first school?">What was the name of your first school?</option>
                <option value="What was your childhood nickname?">What was your childhood nickname?</option>
              </select>
          </div>

          <div class="form-group">
            <input type="text" class="form-control" placeholder="Security Question Answer" bind:value={securityAnswer} required />
          </div>

          <div class="password-section">
            <h3>Change Password</h3>
            <div class="form-group">
              <label for="current-password">Current Password</label>
              <input
                type="password"
                id="current-password"
                class="form-control"
                bind:value={password}
              />
            </div>

            <div class="form-group">
              <label for="new-password">New Password</label>
              <input
                type="password"
                id="new-password"
                class="form-control"
                bind:value={newPassword}
              />
            </div>

            <div class="form-group">
              <label for="confirm-password">Confirm New Password</label>
              <input
                type="password"
                id="confirm-password"
                class="form-control"
                bind:value={confirmPassword}
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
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

  .modal-content {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 600px;
    max-width: 90vw;
    max-height: 90vh;
    overflow-y: auto;
    color: var(--text-primary);
  }

  .modal-header {
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    z-index: 10;
  }

  .header-actions {
    display: flex;
    align-items: center;
  }

  .close-button {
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
    margin-right: 20px;
  }

  .close-button:hover {
    background-color: var(--hover-color);
  }

  h2 {
    flex: 1;
    font-size: 20px;
    font-weight: 700;
    margin: 0;
  }

  .save-button {
    background-color: var(--text-primary);
    color: var(--bg-primary);
    border: none;
    border-radius: 9999px;
    padding: 8px 16px;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
  }

  .save-button:hover {
    opacity: 0.9;
  }

  .save-button:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .modal-body {
    padding: 0 0 20px 0;
  }

  .error-message {
    background-color: rgba(255, 0, 0, 0.1);
    color: #ff4d4d;
    padding: 12px 16px;
    margin: 10px 16px;
    border-radius: 4px;
    font-size: 14px;
  }

  .success-message {
    background-color: rgba(0, 255, 0, 0.1);
    color: #4caf50;
    padding: 12px 16px;
    margin: 10px 16px;
    border-radius: 4px;
    font-size: 14px;
  }

  .banner-container {
    position: relative;
    width: 100%;
    height: 200px;
    background-color: var(--bg-secondary);
    margin-bottom: 60px;
  }

  .banner-preview {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .banner-placeholder {
    width: 100%;
    height: 100%;
    background-color: var(--bg-secondary);
  }

  .profile-picture-container {
    position: absolute;
    bottom: -40px;
    left: 16px;
    width: 112px;
    height: 112px;
    border-radius: 50%;
    border: 4px solid var(--bg-primary);
    overflow: hidden;
    background-color: var(--bg-secondary);
  }

  .profile-picture-preview {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .profile-picture-placeholder {
    width: 100%;
    height: 100%;
    background-color: var(--bg-secondary);
  }

  .upload-banner-label, .upload-profile-label {
    position: absolute;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    background-color: rgba(0, 0, 0, 0.5);
    transition: background-color 0.2s;
    height: 100%;
  }

  .upload-banner-label {
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    opacity: 0;
  }

  .upload-banner-label:hover {
    opacity: 1;
  }

  .upload-profile-label {
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    opacity: 0;
  }

  .upload-profile-label:hover {
    opacity: 1;
  }

  .upload-icon {
    font-size: 24px;
    color: white;
  }

  .hidden-input {
    display: none;
  }

  .form-section {
    padding-top: 40px;
  }

  .form-group {
    margin: 20px 16px;
  }

  label {
    display: block;
    font-size: 15px;
    font-weight: 500;
    margin-bottom: 8px;
  }

  .form-control {
    width: 100%;
    padding: 12px;
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 16px;
  }

  .form-control:focus {
    border-color: var(--primary-color);
    outline: none;
  }

  textarea.form-control {
    resize: vertical;
    min-height: 80px;
  }

  .character-count {
    text-align: right;
    font-size: 13px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .date-selects {
    display: flex;
    gap: 10px;
  }

  .date-selects select {
    flex: 1;
    padding: 12px;
    background-color: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-radius: 4px;
    color: var(--text-primary);
    font-size: 16px;
  }

  .password-section {
    margin: 30px 16px;
    padding-top: 20px;
    border-top: 1px solid var(--border-color);
  }

  .password-section h3 {
    font-size: 18px;
    margin-bottom: 16px;
  }

  @media (max-width: 768px) {
    .modal-content {
      width: 100%;
      height: 100%;
      max-width: 100%;
      max-height: 100%;
      border-radius: 0;
    }

    .date-selects {
      flex-direction: column;
      gap: 10px;
    }
  }
</style>