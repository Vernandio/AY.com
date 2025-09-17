<script lang="ts">
  import ModalBase from "./ModalBase.svelte";

  export let ayLogo: string;
  export let closeModal: () => void;
  export let handleSubmit: (e: Event) => void;
  export let title: string;
  export let hint: string;
  export let buttonText: string;
  export let showSecurityQuestion: boolean;

  export let email: string = "";
  export let securityAnswer: string = "";
  export let newPassword: string = "";
</script>

<ModalBase {closeModal} logo={ayLogo} {title}>
  <div class="form-hint">
    {hint}
  </div>

  <form on:submit|preventDefault={handleSubmit}>
    {#if !showSecurityQuestion}
      <input type="text" class="form-control" placeholder="Email" bind:value={email} required />
    {:else}
      <input type="text" class="form-control" placeholder="Security Answer" bind:value={securityAnswer} required />
      <input type="password" class="form-control" placeholder="New Password" bind:value={newPassword} required />
    {/if}
    <button type="submit" class="btn-next" id="btn-mt">{buttonText}</button>
  </form>
</ModalBase>

<style>
  .form-hint {
    font-size: 14px;
    color: #71767b;
    margin-top: 8px;
    margin-bottom: 16px;
    line-height: 1.4;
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