<script lang="ts">
  export let ayLogo: string;
  export let googleLogo: string;
  export let loginGoogle: () => void;
  export let openCreateAccountModal: () => void;
  export let openSignInModal: () => void;
</script>

<main class="container">
  <section class="logo-section">
    <img src={ayLogo || "/placeholder.svg"} alt="X Logo" class="logo" id="logo-main" />
  </section>

  <section class="content-section">
    <h1>Happening now</h1>
    <h2>Join today.</h2>

    <div class="buttons">
      <button class="btn btn-google" on:click={loginGoogle}>
        <img src={googleLogo || "/placeholder.svg"} alt="Google Logo" class="icon" />
        Sign in with Google
      </button>

      <div class="divider">
        <span class="divider-text">OR</span>
      </div>

      <button class="btn btn-create" on:click={openCreateAccountModal}>
        Create account
      </button>

      <p class="terms">
        By signing up, you agree to the <a href="#">Terms of Service</a> and
        <a href="#">Privacy Policy</a>, including
        <a href="#">Cookie Use</a>.
      </p>
    </div>

    <div class="signin-section">
      <p class="signin-text">Already have an account?</p>
      <button class="btn btn-signin" on:click={openSignInModal}>
        Sign in
      </button>
    </div>
  </section>
</main>

<style>
  .container {
    display: flex;
    flex: 1;
    height: 100vh;
    padding: 20px;
    background-color: #000;
  }

  .logo-section {
    flex: 1;
    display: flex;
    justify-content: center;
    align-items: center;
    padding: 20px;
  }

  #logo-main {
    width: 45%;
    height: 45%;
  }

  .content-section {
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    padding: 20px;
  }

  h1 {
    font-size: 64px;
    font-weight: 700;
    margin-bottom: 40px;
  }

  h2 {
    font-size: 32px;
    margin-bottom: 30px;
  }

  .buttons {
    display: flex;
    flex-direction: column;
    gap: 15px;
    max-width: 300px;
    margin-bottom: 20px;
  }

  .btn {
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
  }

  .btn-google {
    background-color: #fff;
    color: #000;
  }

  .btn-google:hover,
  .btn-google:hover .icon {
    background-color: #eadede;
  }

  .btn-create {
    background-color: #1d9bf0;
    color: #fff;
  }

  .btn-create:hover {
    background-color: #338dc9;
  }

  .btn-signin {
    background-color: transparent;
    color: #1d9bf0;
    border: 1px solid #536471;
    padding-left: 130px;
    padding-right: 130px;
  }

  .btn-signin:hover {
    background-color: rgba(29, 155, 240, 0.1);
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
    margin: 10px 0;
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

  .terms {
    font-size: 13px;
    color: #6e767d;
    margin-top: 20px;
    max-width: 300px;
  }

  .terms a {
    color: #1d9bf0;
    text-decoration: none;
  }

  .terms a:hover {
    text-decoration: underline;
  }

  .signin-section {
    margin-top: 40px;
  }

  .signin-text {
    font-size: 17px;
    margin-bottom: 20px;
    font-weight: bold;
  }

  @media (max-width: 1024px) {
    .container {
      flex-direction: column;
      padding: 10px;
    }

    button{
      height: 60px;
    }

    .logo-section {
      padding: 10px 0;
    }

    #logo-main {
      width: 40%;
      height: auto;
    }

    .content-section {
      padding: 10px;
    }

    h1 {
      font-size: 80px;
      margin-bottom: 20px;
    }

    h2 {
      font-size: 40px;
      margin-bottom: 20px;
    }

    .buttons {
      max-width: 100%;
    }

    .btn-signin {
      padding-left: 46%;
      padding-right: 46%;
    }
  }

  @media (max-width: 480px) {
    #logo-main {
      width: 40%;
    }

    h1 {
      font-size: 36px;
      margin-bottom: 15px;
    }

    h2 {
      font-size: 20px;
      margin-bottom: 15px;
    }

    .buttons {
      gap: 10px;
    }

    .btn {
      padding: 10px 14px;
      font-size: 14px;
    }

    .btn-signin {
      padding-left: 42%;
      padding-right: 42%;
    }

    .signin-text {
      font-size: 15px;
      margin-bottom: 15px;
    }
  }

  @media (max-width: 360px) {
    h1 {
      font-size: 28px;
    }

    h2 {
      font-size: 18px;
    }

    #logo-main {
      width: 50%;
    }
  }
</style>