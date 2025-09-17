<script lang="ts">
  import ModalBase from "./ModalBase.svelte";

  export let ayLogo: string;
  export let googleLogo: string;
  export let closeSignInModal: () => void;
  export let loginGoogle: () => void;
  export let handleLoginSubmit: (e: Event, recaptchaResponse: HTMLDivElement) => void;
  export let handleForgot: () => void;
  export let email: string;
  export let password: string;

  let recaptchaResponse: HTMLDivElement;

  function onSubmit(e: Event) {
    handleLoginSubmit(e, recaptchaResponse);
  }
</script>

<ModalBase closeModal={closeSignInModal} logo={ayLogo} title="Sign in to AY">
  <button class="btn btn-google" id="google-modal" on:click={loginGoogle}>
    <img src={googleLogo || "/placeholder.svg"} alt="Google Logo" class="icon" />
    Sign in with Google
  </button>

  <div class="divider">
    <span class="divider-text">OR</span>
  </div>

  <form on:submit|preventDefault={onSubmit}>
    <input type="text" class="form-control" placeholder="Email" bind:value={email} required />
    <input type="password" class="form-control" placeholder="Password" bind:value={password} required />
    <div class="g-recaptcha" id="login-recaptcha" data-sitekey="6LcxYCcrAAAAAN1sqnBE7crZF7DxB59ser4sHvpK" bind:this={recaptchaResponse}></div>
    <button type="submit" class="btn-next" id="btn-login">Sign in</button>
    <button type="button" class="btn-next" id="forgot-password" on:click={handleForgot}>Forgot Password</button>
  </form>
</ModalBase>

<style>
  .btn-google {
    width: 100%;
    padding: 12px 16px;
    border-radius: 9999px;
    font-size: 15px;
    font-weight: 500;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    text-decoration: none;
    border: none;
    transition: background-color 0.2s;
    background-color: #fff;
    color: #000;
    margin-bottom: 20px;
  }

  .btn-google:hover,
  .btn-google:hover .icon {
    background-color: #eadede;
  }

  .icon {
    margin-top: 2px;
    margin-right: 8px;
    width: 20px;
    height: 20px;
    background-color: #fff;
  }

  .divider {
    display: flex;
    align-items: center;
    text-align: center;
    margin: 10px 0 20px;
  }

  .divider::before,
  .divider::after {
    content: "";
    flex: 1;
    border-bottom: 1px solid #2f3336;
  }

  .divider-text {
    padding: 0 10px;
    color: #fff;
  }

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

  #login-recaptcha {
    margin-top: 20px;
    margin-bottom: 0px;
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

  #btn-login {
    margin-top: 20px;
  }

  #btn-login:hover {
    margin-top: 20px;
    background-color: #eadede;
  }

  #forgot-password {
    background-color: black;
    color: white;
    border: 1px solid white;
    margin-top: 20px;
  }

  #forgot-password:hover {
    cursor: pointer;
    background-color: black;
    color: #1d9bf0;
    border: 1px solid white;
    margin-top: 20px;
  }

  @media (max-width: 480px) {
    .form-control {
      padding: 12px;
      font-size: 15px;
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