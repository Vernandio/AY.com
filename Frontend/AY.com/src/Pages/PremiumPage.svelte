<script lang="ts">
  import axios from "axios";
  import { onMount } from "svelte";
  import type { User } from "../types/type";
  import Back from "../assets/Back.png";
  import Verified from "../assets/Verified.png";

  export const isDarkMode: boolean = false;

  const currentUser: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!currentUser){
    window.location.href = "/";
  }

  const isLoading = false;
  let isSubmitting = false;
  let isSuccess = false;
  let errorMessage = "";

  let identityNumber = "";
  let verificationReason = "";
  let faceImage: File | null = null;
  let faceImagePreview = "";

  let isPremiumUser = false;
  let applicationStatus = "";

  onMount(async () => {
    if (currentUser) {
      isPremiumUser = currentUser.is_verified || false;
    }
  });

  function handleFileChange(event: Event) {
    const target = event.target as HTMLInputElement;
    if (target.files && target.files[0]) {
      faceImage = target.files[0];

      const reader = new FileReader();
      reader.onload = (e) => {
        faceImagePreview = e.target?.result as string;
      };
      reader.readAsDataURL(faceImage);
    }
  }

  async function handleSubmit() {
    if (!currentUser) return;

    if (!identityNumber) {
      errorMessage = "Please enter your national identity card number";
      return;
    }

    if (!verificationReason) {
      errorMessage = "Please provide a reason for verification";
      return;
    }

    if (!faceImage) {
      errorMessage = "Please upload your face image for verification";
      return;
    }

    try{
      const formData = new FormData();
      formData.append("file", faceImage);
      const response = await axios.post("http://localhost:8080/face-detection", formData, {
        headers: {
          "Content-Type": "multipart/form-data"
        }
      });
      if(response.data.message === "Face"){
        try {
          isSubmitting = true;
          errorMessage = '';

          const formData = new FormData();
          formData.append('user_id', currentUser.id);
          formData.append('reason', verificationReason);
          formData.append('identity_number', identityNumber);
          formData.append('face', faceImage);

          await axios.post('http://localhost:8080/create-premium-request', formData, {
            headers: {
              'Content-Type': 'multipart/form-data'
            }
          });

          isSuccess = true;
          applicationStatus = 'pending';
        } catch (error) {
          console.error("Error submitting verification request:", error);
        }
        alert("Face detected. Proceeding with verification. Waiting for approval.");
      }else{
        alert("Face not detected. Please try again.");
      }
    }catch(error) {
      console.log("Error in face detection:", error);
    }

    isSubmitting = false;
    reset();
  }

  function goBack() {
    window.history.back();
  }

  function reset(){
    identityNumber = "";
    verificationReason = "";
    faceImage = null;
    faceImagePreview = "";
  }
</script>

<div class="premium-page">
  <div class="header">
    <button class="back-button" on:click={goBack}>
      <img class="back-img dark-theme" src={Back || "/placeholder.svg"} alt="Back" />
    </button>
    <h1>Premium</h1>
  </div>

  <div class="content">
    {#if isPremiumUser}
      <div class="premium-status">
        <div class="status-icon verified">
          <img src={Verified || "/placeholder.svg"} alt="Verified" />
        </div>
        <h2>You're verified!</h2>
        <p>Thank you for being a premium member. Enjoy your ad-free experience and increased recognition.</p>
      </div>
    {:else if applicationStatus === "pending"}
      <div class="premium-status">
        <div class="status-icon pending">
          <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="12" r="10" />
            <polyline points="12 6 12 12 16 14" />
          </svg>
        </div>
        <h2>Verification in progress</h2>
        <p>Your verification request is being reviewed. We'll notify you once it's approved.</p>
      </div>
    {:else if applicationStatus === "rejected"}
      <div class="premium-status">
        <div class="status-icon rejected">
          <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="12" cy="12" r="10" />
            <line x1="15" y1="9" x2="9" y2="15" />
            <line x1="9" y1="9" x2="15" y2="15" />
          </svg>
        </div>
        <h2>Verification rejected</h2>
        <p>Unfortunately, your verification request was not approved. You can apply again with updated information.</p>

        <button class="apply-button" on:click={() => applicationStatus = ""}>
          Apply Again
        </button>
      </div>
    {:else}
      <div class="premium-info">
        <h2>Become Verified</h2>
        <p>Join our premium membership program and enjoy these benefits:</p>

        <div class="benefits">
          <div class="benefit-item">
            <div class="benefit-icon">
              <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M22 11.08V12a10 10 0 1 1-5.93-9.14" />
                <polyline points="22 4 12 14.01 9 11.01" />
              </svg>
            </div>
            <div class="benefit-text">
              <h3>Blue Checkmark</h3>
              <p>Get a verified badge next to your name for increased recognition</p>
            </div>
          </div>

          <div class="benefit-item">
            <div class="benefit-icon">
              <svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="12" r="10" />
                <line x1="4.93" y1="4.93" x2="19.07" y2="19.07" />
              </svg>
            </div>
            <div class="benefit-text">
              <h3>Ad-Free Experience</h3>
              <p>Enjoy browsing without any advertisements</p>
            </div>
          </div>

        </div>

        <div class="application-form">
          <h3>Verification Application</h3>

          {#if errorMessage}
            <div class="error-message">
              {errorMessage}
            </div>
          {/if}

          {#if isSuccess}
            <div class="success-message">
              Your verification request has been submitted successfully! We'll review your application and notify you of the result.
            </div>
          {:else}
            <form on:submit|preventDefault={handleSubmit}>
              <div class="form-group">
                <label for="identity-number">National Identity Card Number</label>
                <input
                  type="text"
                  id="identity-number"
                  bind:value={identityNumber}
                  placeholder="Enter your ID number"
                  disabled={isSubmitting}
                />
              </div>

              <div class="form-group">
                <label for="verification-reason">Reason for Verification</label>
                <textarea
                  id="verification-reason"
                  bind:value={verificationReason}
                  placeholder="Why do you want to be verified? (e.g., public figure, organization, etc.)"
                  rows="4"
                  disabled={isSubmitting}
                ></textarea>
              </div>

              <div class="form-group">
                <label for="face-image">Upload Face Image</label>
                <div class="file-upload">
                  <input
                    type="file"
                    id="face-image"
                    accept="image/*"
                    on:change={handleFileChange}
                    disabled={isSubmitting}
                  />
                  <div class="upload-button">
                    <span>Choose File</span>
                  </div>
                  <div class="file-name">
                    {faceImage ? faceImage.name : "No file chosen"}
                  </div>
                </div>

                {#if faceImagePreview}
                  <div class="image-preview">
                    <img src={faceImagePreview || "/placeholder.svg"} alt="Face preview" />
                  </div>
                {/if}
              </div>

              <button
                type="submit"
                class="submit-button"
                disabled={isSubmitting}
              >
                {isSubmitting ? "Submitting..." : "Submit Application"}
              </button>
            </form>
          {/if}
        </div>
      </div>
    {/if}
  </div>
</div>

<style>

  .premium-page {
    width: 100%;
    background-color: var(--bg-primary);
    min-height: 100vh;
    background-color: black;
  }

  .header {
    display: flex;
    align-items: center;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border-color);
    position: sticky;
    top: 0;
    background-color: var(--bg-primary);
    backdrop-filter: blur(12px);
    z-index: 10;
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

  .back-img {
    width: 20px;
    height: 20px;
    color: var(--text-primary);
  }

  .dark-theme {
    filter: invert(1);
  }

  h1 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
    color: var(--text-primary);
  }

  .content {
    padding: 20px;
    max-width: 600px;
    margin: 0 auto;
  }

  .premium-info h2 {
    font-size: 24px;
    margin-bottom: 16px;
    color: var(--text-primary);
  }

  .premium-info > p {
    font-size: 16px;
    color: var(--text-secondary);
    margin-bottom: 24px;
    line-height: 1.5;
  }

  .benefits {
    margin-bottom: 32px;
  }

  .benefit-item {
    display: flex;
    margin-bottom: 20px;
    padding: 16px;
    border-radius: 12px;
    background-color: var(--bg-secondary);
    transition: transform 0.2s;
  }

  .benefit-item:hover {
    transform: translateY(-2px);
  }

  .benefit-icon {
    margin-right: 16px;
    color: var(--primary-color);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .benefit-text h3 {
    font-size: 18px;
    margin: 0 0 8px 0;
    color: var(--text-primary);
  }

  .benefit-text p {
    font-size: 14px;
    margin: 0;
    color: var(--text-secondary);
    line-height: 1.4;
  }

  .application-form {
    background-color: var(--bg-secondary);
    border-radius: 16px;
    padding: 24px;
    margin-top: 24px;
  }

  .application-form h3 {
    font-size: 20px;
    margin: 0 0 20px 0;
    color: var(--text-primary);
  }

  .form-group {
    margin-bottom: 20px;
  }

  .form-group label {
    display: block;
    font-size: 14px;
    font-weight: 500;
    margin-bottom: 8px;
    color: var(--text-primary);
  }

  .form-group input[type="text"],
  .form-group textarea {
    width: 100%;
    padding: 12px;
    border-radius: 8px;
    border: 1px solid var(--border-color);
    background-color: var(--bg-primary);
    color: var(--text-primary);
    font-size: 14px;
    transition: border-color 0.2s;
  }

  .form-group input[type="text"]:focus,
  .form-group textarea:focus {
    border-color: var(--primary-color);
    outline: none;
  }

  .file-upload {
    display: flex;
    align-items: center;
    margin-bottom: 12px;
    position: relative;
  }

  .file-upload input[type="file"] {
    position: absolute;
    width: 0.1px;
    height: 0.1px;
    opacity: 0;
    overflow: hidden;
    z-index: -1;
  }

  .upload-button {
    display: inline-block;
    padding: 10px 16px;
    background-color: var(--primary-color);
    color: white;
    border-radius: 8px;
    cursor: pointer;
    font-size: 14px;
    font-weight: 500;
    transition: background-color 0.2s;
  }

  .upload-button:hover {
    background-color: #1a8cd8;
  }

  .file-name {
    margin-left: 12px;
    font-size: 14px;
    color: var(--text-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 200px;
  }

  .image-preview {
    margin-top: 12px;
    width: 120px;
    height: 120px;
    border-radius: 8px;
    overflow: hidden;
    border: 1px solid var(--border-color);
  }

  .image-preview img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .submit-button {
    width: 100%;
    padding: 12px;
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    font-size: 16px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .submit-button:hover {
    background-color: #1a8cd8;
  }

  .submit-button:disabled {
    background-color: #6e9fc7;
    cursor: not-allowed;
  }

  .error-message {
    background-color: rgba(255, 0, 0, 0.1);
    color: #ff3333;
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 16px;
    font-size: 14px;
  }

  .success-message {
    background-color: rgba(0, 255, 0, 0.1);
    color: #00cc00;
    padding: 12px;
    border-radius: 8px;
    margin-bottom: 16px;
    font-size: 14px;
    line-height: 1.5;
  }

  .premium-status {
    text-align: center;
    padding: 40px 20px;
  }

  .status-icon {
    width: 64px;
    height: 64px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    margin: 0 auto 20px;
  }

  .status-icon.verified {
    background-color: rgba(29, 161, 242, 0.1);
  }

  .status-icon.verified img {
    width: 32px;
    height: 32px;
  }

  .status-icon.pending {
    background-color: rgba(255, 173, 31, 0.1);
    color: #ffad1f;
  }

  .status-icon.rejected {
    background-color: rgba(255, 77, 77, 0.1);
    color: #ff4d4d;
  }

  .premium-status h2 {
    font-size: 24px;
    margin-bottom: 12px;
    color: var(--text-primary);
  }

  .premium-status p {
    font-size: 16px;
    color: var(--text-secondary);
    margin-bottom: 24px;
    line-height: 1.5;
    max-width: 400px;
    margin-left: auto;
    margin-right: auto;
  }

  .apply-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 10px 20px;
    font-size: 16px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .apply-button:hover {
    background-color: #1a8cd8;
  }

  @media (max-width: 768px) {
    .content {
      padding: 16px;
    }

    .application-form {
      padding: 16px;
    }

    .benefit-item {
      padding: 12px;
    }
  }

  @media (max-width: 480px) {
    .file-upload {
      flex-direction: column;
      align-items: flex-start;
    }

    .file-name {
      margin-left: 0;
      margin-top: 8px;
      max-width: 100%;
    }

    .benefit-item {
      flex-direction: column;
    }

    .benefit-icon {
      margin-right: 0;
      margin-bottom: 12px;
    }
  }
</style>
