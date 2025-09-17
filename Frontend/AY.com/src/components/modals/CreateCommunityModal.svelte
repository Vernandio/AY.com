<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import axios from "axios";
  import type { User } from "../../types/type";

  export let isOpen: boolean = false;
  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;

  const dispatch = createEventDispatcher();

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if (!user) {
    window.location.href = "/";
  }

  let name: string = "";
  let description: string = "";
  let categories: string[] = [""];
  let rules: string = "";

  let iconFile: File | null = null;
  let bannerFile: File | null = null;
  let iconPreview: string | null = null;
  let bannerPreview: string | null = null;

  let isLoading: boolean = false;
  let errorMessage: string = "";
  let successMessage: string = "";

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
    } catch (error) {
      console.error("Error fetching categories:", error);
    }
  });

  function handleIconChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      iconFile = input.files[0];

      const reader = new FileReader();
      reader.onload = (e) => {
        iconPreview = e.target?.result as string;
      };
      reader.readAsDataURL(iconFile);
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

  function addCategory() {
    if (categories.length < 5) {
      categories = [...categories, ""];
    }
  }

  function removeCategory(index: number) {
    categories = categories.filter((_, i) => i !== index);
  }

  function removeIcon() {
    iconFile = null;
    iconPreview = null;
  }

  function removeBanner() {
    bannerFile = null;
    bannerPreview = null;
  }

  function close() {
    dispatch("close");
  }

  async function handleSubmit() {
    if (!name.trim()) {
      errorMessage = "Community name is required";
      return;
    }

    if (!description.trim()) {
      errorMessage = "Community description is required";
      return;
    }

    if (!rules.trim()) {
      errorMessage = "Rules is required";
      return;
    }

    if (!iconFile) {
      errorMessage = "Community icon is required";
      return;
    }

    if (!bannerFile) {
      errorMessage = "Community banner is required";
      return;
    }

    const validCategories = categories.filter(cat => cat.trim() !== "");
    if (validCategories.length === 0) {
      errorMessage = "At least one category is required";
      return;
    }

    isLoading = true;
    errorMessage = "";
    successMessage = "";

    try {
      const formData = new FormData();

      formData.append("user_id", user!.id);
      formData.append("name", name);
      formData.append("description", description);
      formData.append("categories", JSON.stringify(validCategories));
      formData.append("rules", rules);

      if (iconFile) {
        formData.append("icon", iconFile);
      }

      if (bannerFile) {
        formData.append("banner", bannerFile);
      }

      const response = await axios.post("http://localhost:8080/create-community", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });

      successMessage = "Community created successfully!";

      setTimeout(() => {
        close();
      }, 2000);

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
<div class="modal-overlay" on:click={close}>
  <div class="modal-content" on:click|stopPropagation>
    <div class="modal-header">
      <div class="header-actions">
        <button class="close-button" on:click={close}>✕</button>
        <h2>Create Community</h2>
        <button
          class="save-button"
          on:click={handleSubmit}
          disabled={isLoading}
        >
          {isLoading ? "Creating..." : "Create"}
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
          <div class="banner-placeholder">
            <span>Add a banner image</span>
          </div>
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
        {#if bannerPreview}
          <button class="remove-image banner-remove" on:click={removeBanner}>✕</button>
        {/if}

        <div class="icon-container">
          {#if iconPreview}
            <img src={iconPreview || "/placeholder.svg"} alt="Icon preview" class="icon-preview" />
          {:else}
            <div class="icon-placeholder">
              <span>Icon</span>
            </div>
          {/if}
          <label class="upload-icon-label">
            <input
              type="file"
              accept="image/*"
              on:change={handleIconChange}
              class="hidden-input"
            />
            <div class="upload-icon">📷</div>
          </label>
          {#if iconPreview}
            <button class="remove-image icon-remove" on:click={removeIcon}>✕</button>
          {/if}
        </div>
      </div>

      <div class="form-section">
        <div class="form-group">
          <label for="name">Community Name <span class="required">*</span></label>
          <input
            type="text"
            id="name"
            class="form-control"
            bind:value={name}
            maxlength="50"
            placeholder="Enter community name"
          />
          <div class="character-count">{name.length}/50</div>
        </div>

        <div class="form-group">
          <label for="description">Description <span class="required">*</span></label>
          <textarea
            id="description"
            class="form-control"
            bind:value={description}
            maxlength="300"
            rows="3"
            placeholder="What is your community about?"
          ></textarea>
          <div class="character-count">{description.length}/300</div>
        </div>

        <div class="form-group">
          <label>Categories <span class="required">*</span></label>
          <p class="form-hint">Select up to 5 categories that best describe your community</p>

          {#each categories as category, index}
            <div class="category-item">
              <select bind:value={categories[index]} class="form-control">
                <option value="">Select a category</option>
                {#each categoryOptions as option}
                  <option value={option}>{option}</option>
                {/each}
              </select>

              {#if index > 0}
                <button class="remove-button" on:click={() => removeCategory(index)}>✕</button>
              {/if}
            </div>
          {/each}

          {#if categories.length < 5}
            <button class="add-button" on:click={addCategory}>
              + Add Category
            </button>
          {/if}
        </div>

        <div class="form-group">
          <label>Community Rules <span class="required">*</span></label>
          <p class="form-hint">Create rules to set clear expectations for community members</p>

          <div class="rule-item">
            <input
              type="text"
              class="form-control"
              bind:value={rules}
              placeholder="Rules"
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
  background-color: var(--primary-color);
  color: white;
  border: none;
  border-radius: 9999px;
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 700;
  cursor: pointer;
}

.save-button:hover:not(:disabled) {
  background-color: #1a8cd8;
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
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}

.icon-container {
  position: absolute;
  bottom: -40px;
  left: 16px;
  width: 80px;
  height: 80px;
  border-radius: 16px;
  border: 4px solid var(--bg-primary);
  overflow: hidden;
  background-color: var(--bg-secondary);
}

.icon-preview {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.icon-placeholder {
  width: 100%;
  height: 100%;
  background-color: var(--bg-secondary);
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
  font-size: 12px;
}

.upload-banner-label, .upload-icon-label {
  position: absolute;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  background-color: rgba(0, 0, 0, 0.5);
  transition: background-color 0.2s;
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

.upload-icon-label {
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  opacity: 0;
}

.upload-icon-label:hover {
  opacity: 1;
}

.upload-icon {
  font-size: 24px;
  color: white;
}

.hidden-input {
  display: none;
}

.remove-image {
  position: absolute;
  background-color: rgba(0, 0, 0, 0.7);
  color: white;
  border: none;
  border-radius: 50%;
  width: 30px;
  height: 30px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  font-size: 14px;
  z-index: 5;
}

.banner-remove {
  top: 10px;
  right: 10px;
}

.icon-remove {
  top: 5px;
  right: 5px;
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

.required {
  color: #ff4d4d;
}

.form-hint {
  font-size: 13px;
  color: var(--text-secondary);
  margin-top: -4px;
  margin-bottom: 12px;
}

.form-control {
  width: 100%;
  padding: 12px;
  background-color: var(--bg-primary);
  border: 1px solid var(--border-color);
  border-radius: 4px;
  color: var(--text-primary);
  font-size: 16px;
  margin-bottom: 8px;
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

.category-item, .rule-item {
  display: flex;
  align-items: center;
  margin-bottom: 8px;
}

.remove-button {
  background: none;
  border: none;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 16px;
  padding: 0 0 0 8px;
  margin-left: 8px;
}

.remove-button:hover {
  color: #ff4d4d;
}

.add-button {
  background: none;
  border: none;
  color: var(--primary-color);
  cursor: pointer;
  font-size: 14px;
  padding: 8px 0;
  margin-top: 8px;
}

.add-button:hover {
  text-decoration: underline;
}

@media (max-width: 768px) {
  .modal-content {
    width: 100%;
    height: 100%;
    max-width: 100%;
    max-height: 100%;
    border-radius: 0;
  }

  .icon-container {
    width: 64px;
    height: 64px;
  }
}
</style>