<script lang="ts">
  import ModalBase from "./ModalBase.svelte";

  export let ayLogo: string;
  export let closeGoogleRegistModal: () => void;
  export let handleFormSubmit: (e: Event, recaptchaResponse: HTMLDivElement) => void;
  export let handleBannerChange: (e: Event) => void;

  export let name: string;
  export let username: string;
  export let email: string;
  export let gender: string;
  export let profileURL: string;
  export let dobDay: string;
  export let dobMonth: string;
  export let dobYear: string;
  export let securityQuestion: string;
  export let securityAnswer: string;
  export let newsletter: boolean;

  export let days: number[];
  export let years: number[];

  let recaptchaResponse: HTMLDivElement;
  let bannerInput: HTMLInputElement;

  function onSubmit(e: Event) {
    handleFormSubmit(e, recaptchaResponse);
  }
</script>

<ModalBase closeModal={closeGoogleRegistModal} logo={ayLogo} title="Fill the additional fields">
  <form on:submit|preventDefault={onSubmit}>
    <input type="text" class="form-control" placeholder="Name" bind:value={name} required disabled />
    <input type="text" class="form-control" placeholder="Username" bind:value={username} required />
    <input type="email" class="form-control" placeholder="Email" bind:value={email} required disabled />

    <select class="form-control" bind:value={gender} required>
      <option value="" disabled selected>Select gender</option>
      <option value="male">Male</option>
      <option value="female">Female</option>
    </select>

    <label class="form-label">Profile Picture</label>
    {#if profileURL}
      <div class="profile-preview">
        <img src={profileURL} alt={profileURL} />
      </div>
    {/if}

    <label class="form-label">Banner Image</label>
    <input
      type="file"
      class="form-control"
      accept="image/*"
      bind:this={bannerInput}
      on:change={handleBannerChange}
    />

    <label class="form-label">Date of Birth</label>
    <div class="form-hint">
      This will not be shown publicly. Confirm your own age, even if this account is for a business, a pet, or something else.
    </div>

    <div class="date-selects">
      <select bind:value={dobMonth} required>
        <option value="" disabled selected>Month</option>
        {#each [
          "January", "February", "March", "April", "May", "June",
          "July", "August", "September", "October", "November", "December"
        ] as month, i}
          <option value={i + 1}>{month}</option>
        {/each}
      </select>

      <select bind:value={dobDay} required>
        <option value="" disabled selected>Day</option>
        {#each days as day}
          <option value={day}>{day}</option>
        {/each}
      </select>

      <select bind:value={dobYear} required>
        <option value="" disabled selected>Year</option>
        {#each years as year}
          <option value={year}>{year}</option>
        {/each}
      </select>
    </div>

    <select class="form-control" bind:value={securityQuestion} required>
      <option value="" disabled selected>Select a security question</option>
      <option value="What was the name of your first pet?">What was the name of your first pet?</option>
      <option value="What city were you born in?">What city were you born in?</option>
      <option value="What is your favorite video game?">What is your favorite video game?</option>
      <option value="What was the name of your first school?">What was the name of your first school?</option>
      <option value="What was your childhood nickname?">What was your childhood nickname?</option>
    </select>

    <input type="text" class="form-control" placeholder="Security Question Answer" bind:value={securityAnswer} required />

    <div class="form-group form-check">
      <input type="checkbox" id="subscribeNewsletter" bind:checked={newsletter} />
      <label for="subscribeNewsletter">Subscribe to newsletter</label>
    </div>

    <div class="g-recaptcha" data-sitekey="6LcxYCcrAAAAAN1sqnBE7crZF7DxB59ser4sHvpK" bind:this={recaptchaResponse}></div>
    <button type="submit" class="btn-next">Next</button>
  </form>
</ModalBase>

<style>
  .form-control {
    width: 100%;
    padding: 16px;
    background-color: #000;
    border: 1px solid #333;
    border-radius: 4px;
    color: #fff;
    font-size: 17px;
    transition: border-color 0.2s;
    margin-top: 10px;
  }

  .form-control:focus {
    border-color: #1d9bf0;
    outline: none;
  }

  .form-control:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .form-label {
    display: block;
    font-size: 15px;
    margin-top: 10px;
  }

  .form-hint {
    font-size: 14px;
    color: #71767b;
    margin-top: 8px;
    line-height: 1.4;
  }

  .profile-preview {
    margin-top: 10px;
    width: 100px;
    height: 100px;
    border-radius: 50%;
    overflow: hidden;
  }

  .profile-preview img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .date-selects {
    margin-top: 10px;
    display: flex;
    gap: 12px;
  }

  .date-selects select {
    flex: 1;
    padding: 12px;
    background-color: #000;
    border: 1px solid #333;
    border-radius: 4px;
    color: #fff;
    font-size: 15px;
    appearance: none;
    background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='16' height='16' fill='%23fff' viewBox='0 0 16 16'%3E%3Cpath d='M7.247 11.14 2.451 5.658C1.885 5.013 2.345 4 3.204 4h9.592a1 1 0 0 1 .753 1.659l-4.796 5.48a1 1 0 0 1-1.506 0z'/%3E%3C/svg%3E");
    background-repeat: no-repeat;
    background-position: calc(100% - 12px) center;
    padding-right: 32px;
  }

  .date-selects select:focus {
    border-color: #1d9bf0;
    outline: none;
  }

  .form-group {
    margin-bottom: 10px;
  }

  .form-check {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 15px;
  }

  #subscribeNewsletter {
    margin-top: 0;
    margin-bottom: 0;
  }

  .g-recaptcha {
    margin-top: 15px;
    margin-bottom: 10px;
  }

  .btn-next {
    width: 100%;
    padding: 16px;
    background-color: #eff3f4;
    color: #000;
    font-weight: 700;
    border: none;
    border-radius: 9999px;
    font-size: 15px;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .btn-next:hover {
    background-color: #e6e9ea;
  }

  @media (max-width: 480px) {
    .form-control {
      padding: 12px;
      font-size: 15px;
    }

    .date-selects {
      flex-direction: column;
      gap: 8px;
    }

    .date-selects select {
      width: 100%;
    }

    .btn-next {
      padding: 12px;
      font-size: 14px;
    }

    .g-recaptcha {
      transform: scale(0.85);
      transform-origin: 0 0;
    }
  }

  @media (max-width: 360px) {
    .g-recaptcha {
      transform: scale(0.77);
      transform-origin: 0 0;
    }
  }
</style>

<svelte:head>
  <script src="https://www.google.com/recaptcha/api.js" async defer></script>
</svelte:head>