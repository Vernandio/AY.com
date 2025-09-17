<script lang="ts">
  import ModalBase from "./ModalBase.svelte";

  export let ayLogo: string;
  export let closeVerificationModal: () => void;
  export let handleResend: () => void;
  export let handleVerificationSubmit: (e: Event) => void;
  export let verificationCode: string;
  let resendDisabled = false;
  let resendCooldown = 30;

    function startCooldown() {
    resendDisabled = true;
    resendCooldown = 30;

    const timer = setInterval(() => {
      resendCooldown -= 1;
      if (resendCooldown <= 0) {
        resendDisabled = false;
        clearInterval(timer);
      }
    }, 1000);
  }

  function handleResendClick() {
    handleResend();
    startCooldown();
  }
</script>

<ModalBase closeModal={closeVerificationModal} logo={ayLogo} title="We sent you a code">
  <form on:submit|preventDefault={handleVerificationSubmit}>
    <input type="text" class="form-control" placeholder="Verification Code" bind:value={verificationCode} required />
    <button type="submit" class="btn-next" id="btn-mt">Register Account</button>
    <button
      type="button"
      class="btn-resend"
      on:click={handleResendClick}
      disabled={resendDisabled}
    >
      {resendDisabled ? `Resend in ${resendCooldown}s` : "Resend Code"}
    </button>
  </form>
</ModalBase>

<style>
    .btn-resend {
    width: 100%;
    padding: 16px;
    background-color: transparent;
    color: #1d9bf0;
    font-weight: 700;
    border: 1px solid #1d9bf0;
    border-radius: 9999px;
    font-size: 15px;
    cursor: pointer;
    transition: all 0.2s;
    margin-top: 10px;
  }

  .btn-resend:hover:not(:disabled) {
    background-color: rgba(29, 155, 240, 0.1);
    color: #1a8cd8;
    border-color: #1a8cd8;
  }

  .btn-resend:disabled {
    opacity: 0.5;
    cursor: not-allowed;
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
    margin-top: 10px;
  }

  .btn-next:hover {
    background-color: #e6e9ea;
  }

  #btn-mt {
    margin-top: 10px;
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
  }
</style>