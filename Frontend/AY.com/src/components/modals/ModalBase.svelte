<script lang="ts">
  export let closeModal: () => void;
  export let logo: string;
  export let title: string;
</script>

<div class="modal-overlay active">
  <div class="modal" on:click|stopPropagation>
    <button class="modal-close" on:click={closeModal}>✕</button>
    <div class="modal-logo">
      <img src={logo || "/placeholder.svg"} alt="X Logo" class="logo" />
    </div>
    <h2 class="modal-title">{title}</h2>

    <slot />
  </div>
</div>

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
    visibility: visible;
    opacity: 1;
  }

  .modal {
    background-color: #000;
    width: 500px;
    max-width: 90%;
    border-radius: 16px;
    padding: 32px;
    position: relative;
    max-height: 90vh;
    overflow-y: auto;
  }

  .modal-close {
    position: absolute;
    top: 16px;
    left: 16px;
    background: none;
    border: none;
    color: #fff;
    font-size: 20px;
    cursor: pointer;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .modal-close:hover {
    background-color: rgba(255, 255, 255, 0.1);
  }

  .modal-logo {
    display: flex;
    justify-content: center;
    margin-bottom: 20px;
  }

  .logo {
    width: 15%;
    height: 15%;
  }

  .modal-title {
    font-size: 31px;
    font-weight: 700;
    margin-bottom: 20px;
    text-align: center;
  }

  @media (max-width: 768px) {
    .modal {
      width: 90%;
      padding: 24px;
    }
  }

  @media (max-width: 480px) {
    .modal {
      padding: 16px;
    }

    .modal-title {
      font-size: 24px;
      margin-bottom: 15px;
    }
  }

  @media (max-width: 360px) {
    .modal-close {
      top: 10px;
      left: 10px;
    }
  }
</style>