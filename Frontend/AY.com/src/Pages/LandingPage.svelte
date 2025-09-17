<script lang="ts">
  import { onMount } from "svelte";

  import ayLogo from "../assets/Dark_Logo_RemoveBG.png";
  import googleLogo from "../assets/Google_logo.png";
  import LandingComponent from "../components/Landing.svelte";
  import RegisterModal from "../components/modals/RegisterModal.svelte";
  import LoginModal from "../components/modals/LoginModal.svelte";
  import GoogleRegistrationModal from "../components/modals/GoogleRegistrationModal.svelte";
  import VerificationModal from "../components/modals/VerificationModal.svelte";
  import PasswordResetModal from "../components/modals/PasswordResetModal.svelte";
  import axios from "axios";
  import type { User } from "../types/type";

  const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;

  if(user !== null){
    window.location.href = "/home";
  }

  function refreshToken(refresh_token: string){
    axios.post("http://localhost:8080/refresh-jwt", { refresh_token: refresh_token })
    .then((response) => {
      if (response.data.success) {
        localStorage.removeItem("access_token");
        localStorage.setItem("access_token", response.data.access_token);
      } else {
        localStorage.removeItem("access_token");
        localStorage.removeItem("refresh_token");
        console.error("Failed to refresh token:", response.data.message);
      }
    })
    .catch((error) => {
      console.error("Error refreshing token:", error);
    });
  }

  onMount(() => {
    if(user === null) {
      let accessToken = localStorage.getItem("access_token");
      if (!accessToken) {
        const refresh_token = localStorage.getItem("refresh_token");
        if(refresh_token != null){
          refreshToken(refresh_token);
        }
      }

      accessToken = localStorage.getItem("access_token");
      if(user === null){
        if(accessToken != null){
          axios.post("http://localhost:8080/decode-jwt", { access_token: accessToken })
            .then((response) => {
              if (response.data.success) {
                if(response.data.user.is_active == false || response.data.user.is_banned == true){
                  localStorage.removeItem("access_token");
                  localStorage.removeItem("refresh_token");
                  alert("Your account is either inactive or banned. Please contact support.");
                  return;
                }
                localStorage.setItem("user", JSON.stringify(response.data.user));
                window.location.href = "/home";
              }else {
                if(response.data.message == "Token expired"){
                  const refresh_token = localStorage.getItem("refresh_token");
                  if(refresh_token != null){
                    refreshToken(refresh_token);
                  }
                }
              }
            })
            .catch((error) => {
              console.error("Error decoding JWT:", error);
            });
        }
      }
    }else{
      window.location.href = "/home";
    }
  });

  let createAccountModal = false;
  let signInModal = false;
  let verificationModal = false;
  let resetModal = false;
  let questionModal = false;
  let googleRegistModal = false;

  let name = "";
  let username = "";
  let email = "";
  let password = "";
  let confirmPassword = "";
  let gender = "";
  let dobDay = "";
  let dobMonth = "";
  let dobYear = "";
  let securityQuestion = "";
  let securityAnswer = "";
  let newsletter = false;
  let recaptchaToken = "";
  let verificationCode = "";
  let newPassword = "";
  let profileURL = "";
  let googleId = "";

  let days: number[] = [];
  let years: number[] = [];

  onMount(() => {
    days = Array.from({ length: 31 }, (_, i) => i + 1);
    const currentYear = new Date().getFullYear();
    years = Array.from({ length: 101 }, (_, i) => currentYear - i);
  });

  const openCreateAccountModal = () => {
    createAccountModal = true;
    document.body.style.overflow = "hidden";
  };

  const closeCreateAccountModal = () => {
    createAccountModal = false;
    document.body.style.overflow = "";
  };

  const openSignInModal = () => {
    signInModal = true;
    document.body.style.overflow = "hidden";
  };

  const closeSignInModal = () => {
    signInModal = false;
    document.body.style.overflow = "";
  };

  const openVerificationModal = () => {
    verificationModal = true;
    document.body.style.overflow = "";
  };

  const closeVerificationModal = () => {
    verificationModal = false;
    document.body.style.overflow = "";
  };

  const openGoogleRegistModal = () => {
    googleRegistModal = true;
    document.body.style.overflow = "";
  };

  const closeGoogleRegistModal = () => {
    googleRegistModal = false;
    document.body.style.overflow = "";
  };

  const openQuestionModal = () => {
    questionModal = true;
    document.body.style.overflow = "";
  };

  const closeQuestionModal = () => {
    questionModal = false;
    document.body.style.overflow = "";
  };

  const openResetModal = () => {
    resetModal = true;
    document.body.style.overflow = "";
  };

  const closeResetModal = () => {
    resetModal = false;
    document.body.style.overflow = "";
  };

  function reset() {
    name = "";
    username = "";
    email = "";
    password = "";
    confirmPassword = "";
    gender = "";
    dobDay = "";
    dobMonth = "";
    dobYear = "";
    securityQuestion = "";
    securityAnswer = "";
    newsletter = false;
    recaptchaToken = "";
    verificationCode = "";
    newPassword = "";
    profilePictureFile = null;
    bannerFile = null;
    profileURL = "";
    googleId = "";
  }

  let profilePictureFile: File | null = null;
  let bannerFile: File | null = null;

  function handleProfilePictureChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      profilePictureFile = input.files[0];
    } else {
      profilePictureFile = null;
    }
  }

  function handleBannerChange(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      bannerFile = input.files[0];
    } else {
      bannerFile = null;
    }
  }

  async function handleFormSubmit(e: Event, recaptchaResponse: HTMLDivElement) {
    e.preventDefault();

    if(password != confirmPassword){
      alert("Passwords do not match!");
      return;
    }

    const tokenElement = recaptchaResponse.querySelector("textarea[name=\"g-recaptcha-response\"]") as HTMLTextAreaElement;
    if (!tokenElement || !tokenElement.value) {
      alert("Please complete the CAPTCHA!");
      return;
    }
    recaptchaToken = tokenElement.value;

    const dobMonthFormatted = String(dobMonth).padStart(2, "0");
    const dobDayFormatted = String(dobDay).padStart(2, "0");
    const dateOfBirth = `${dobYear}-${dobMonthFormatted}-${dobDayFormatted}`;

    const formData = new FormData();

    formData.append("name", name);
    formData.append("username", username);
    formData.append("email", email);
    formData.append("password", password);
    formData.append("gender", gender);
    formData.append("date_of_birth", dateOfBirth);
    formData.append("security_question", securityQuestion);
    formData.append("security_answer", securityAnswer);
    formData.append("subscribe", String(newsletter));
    formData.append("recaptcha_response", recaptchaToken);
    formData.append("google_id", googleId || "");
    formData.append("profile_url", profileURL || "");

    if (profilePictureFile) {
      formData.append("profile_picture", profilePictureFile);
    }

    if (bannerFile) {
      formData.append("banner", bannerFile);
    }

    try {
      const response = await axios.post("http://localhost:8080/register", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });

      if(response.data.success == false){
        alert(response.data.message);
        return;
      }

      const tempEmail = email;
      reset();
      email = tempEmail;
      closeCreateAccountModal();
      closeGoogleRegistModal();
      openVerificationModal();
    } catch (error) {
      if (axios.isAxiosError(error)) {
          const message = `${error.response?.data?.message || "Unknown error"}. ${error.message}`;
          alert(message);
      } else {
          console.error("Unexpected error:", error);
          alert("An unexpected error occurred.");
      }
      reset();
      closeCreateAccountModal();
      closeGoogleRegistModal();
    }
  }

  async function handleLoginSubmit(e: Event, recaptchaResponse: HTMLDivElement) {
    e.preventDefault();

    const tokenElement = recaptchaResponse.querySelector("textarea[name=\"g-recaptcha-response\"]") as HTMLTextAreaElement;
    if (!tokenElement || !tokenElement.value) {
      alert("Please complete the CAPTCHA!");
      return;
    }
    recaptchaToken = tokenElement.value;

    const requestBody = {
      email,
      password,
      captcha_token: recaptchaToken,
      google_id: "",
    };

    await axios.post("http://localhost:8080/login", requestBody)
    .then((response) => {
        reset();
        alert("Login success!");
        localStorage.setItem("access_token", response.data.access_token);
        localStorage.setItem("refresh_token", response.data.refresh_token);
        console.log("Access_Token", response.data.access_token);
        console.log("Refresh_Token", response.data.refresh_token);
        closeResetModal();
        window.location.href = "/home";
    })
    .catch((error) => {
        reset();
        closeResetModal();
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
    });
  }

  async function handleVerificationSubmit(e: Event) {
    e.preventDefault();

    const requestBody = {
      email,
      verification_code: verificationCode,
    };

    try {
      axios.post("http://localhost:8080/verify", requestBody)
      .then((response) => {
        reset();
        alert("Account created successfuly.");
        closeVerificationModal();
        window.location.href = "/home";
      })
      .catch((error) => {
        const tempEmail = email;
        reset();
        email = tempEmail;
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
      });
    } catch (error) {
      alert("Verification failed");
    }
  }

  async function handleResend() {
    const requestBody = {
      email
    };

    try {
      axios.post("http://localhost:8080/resend-code", requestBody)
      .then((response) => {
        if(response.data.success){
          alert("Verify code sent successfuly.");
        }else{
          alert(`${response.data.message || "Unknown error"}.`);
        }
      })
      .catch((error) => {
        reset();
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
      });
    } catch (error) {
      alert("Verification failed");
    }
  }

  function handleForgot() {
    openQuestionModal();
    closeSignInModal();
  }

  async function handleFindSubmit(e: Event) {
    e.preventDefault();

    await axios.get(`http://localhost:8080/get-question/${email}`)
      .then((response) => {
        const tempEmail = email;
        reset();
        email = tempEmail;
        securityQuestion = response.data.question;
        closeQuestionModal();
        openResetModal();
      })
      .catch((error) => {
        reset();
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
      });
  }

  async function handleResetSubmit(e: Event) {
    e.preventDefault();

    const requestBody = {
      email,
      answer: securityAnswer,
      password: newPassword,
    };

    await axios.post("http://localhost:8080/reset-password", requestBody)
      .then((response) => {
        reset();
        alert("Successfuly reset password!");
        closeResetModal();
      })
      .catch((error) => {
        alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
      });
  }

  function loginGoogle() {
    const oauthURL = "http://localhost:8080/google";
    const windowOptions = "width=500,height=600,scrollbars=yes,resizable=yes";

    const popup = window.open(oauthURL, "Google Login", windowOptions);

    const checkPopup = setInterval(() => {
      if (!popup || popup.closed) {
        clearInterval(checkPopup);
        return;
      }

      if (popup.location.href.includes("http://localhost:4173")) {
        const url = new URL(popup.location.href);
        const error = url.searchParams.get("error");

        if (error) {
          console.error("OAuth error:", error);
          popup.close();
          clearInterval(checkPopup);
          return;
        }

        googleId = url.searchParams.get("google_id") || "";
        email = url.searchParams.get("email") || "";

        const requestBody = {
          email,
          google_id: googleId,
        };

        axios.post("http://localhost:8080/login", requestBody)
          .then((response) => {
            reset();
            localStorage.setItem("access_token", response.data.access_token);
            localStorage.setItem("refresh_token", response.data.refresh_token);
            alert("Login success!");

            const accessToken = localStorage.getItem("access_token");

            axios.post("http://localhost:8080/decode-jwt", { access_token: accessToken })
              .then((response) => {
                if (response.data.success) {
                  // userStore.set(response.data.user);
                  localStorage.setItem("user", JSON.stringify(response.data.user));
                  window.location.href = "/home";
                }
              })
              .catch((error) => {
                console.error("Error decoding JWT:", error);
              });
          })
          .catch((error) => {
            reset();
            alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
          });

        popup.close();
        closeSignInModal();
        clearInterval(checkPopup);
      }

    }, 500);
  }

  function registerGoogle() {
    const oauthURL = "http://localhost:8080/google";
    const windowOptions = "width=500,height=600,scrollbars=yes,resizable=yes";

    const popup = window.open(oauthURL, "Google Register", windowOptions);

    const checkPopup = setInterval(() => {
      if (!popup || popup.closed) {
        clearInterval(checkPopup);
        return;
      }

      if (popup.location.href.includes("http://localhost:4173")) {
        const url = new URL(popup.location.href);
        const error = url.searchParams.get("error");

        if (error) {
          popup.close();
          clearInterval(checkPopup);
          return;
        }

        googleId = url.searchParams.get("google_id") || "";
        name = url.searchParams.get("name") || "";
        email = url.searchParams.get("email") || "";
        profileURL = url.searchParams.get("picture") || "";

        axios.get(`http://localhost:8080/check-user/${email}`)
        .then((response) => {
            if(response.data.message == "Sucessfully retrieved user"){
              closeCreateAccountModal();
              closeGoogleRegistModal();
              alert("Google account registered! Please login to continue.");
              reset();
              return;
            }
        })
        .catch((error) => {
            reset();
            closeCreateAccountModal();
            closeGoogleRegistModal();
            alert(`${error.response?.data.message || "Unknown error"}. ${error.message}`);
        });

        popup.close();
        closeCreateAccountModal();
        openGoogleRegistModal();
        clearInterval(checkPopup);
      }

    }, 500);
  }
</script>

<LandingComponent
  {ayLogo}
  {googleLogo}
  {loginGoogle}
  {openCreateAccountModal}
  {openSignInModal}
/>

{#if createAccountModal}
  <RegisterModal
    {ayLogo}
    {googleLogo}
    {closeCreateAccountModal}
    {registerGoogle}
    {handleFormSubmit}
    {handleProfilePictureChange}
    {handleBannerChange}
    bind:name
    bind:username
    bind:email
    bind:password
    bind:confirmPassword
    bind:gender
    bind:dobMonth
    bind:dobDay
    bind:dobYear
    bind:securityQuestion
    bind:securityAnswer
    bind:newsletter
    {days}
    {years}
  />
{/if}

{#if signInModal}
  <LoginModal
    {ayLogo}
    {googleLogo}
    {closeSignInModal}
    {loginGoogle}
    {handleLoginSubmit}
    {handleForgot}
    bind:email
    bind:password
  />
{/if}

{#if googleRegistModal}
  <GoogleRegistrationModal
    {ayLogo}
    {closeGoogleRegistModal}
    {handleFormSubmit}
    {handleBannerChange}
    bind:name
    bind:username
    bind:email
    bind:gender
    bind:profileURL
    bind:dobMonth
    bind:dobDay
    bind:dobYear
    bind:securityQuestion
    bind:securityAnswer
    bind:newsletter
    {days}
    {years}
  />
{/if}

{#if verificationModal}
  <VerificationModal
    {ayLogo}
    {closeVerificationModal}
    {handleVerificationSubmit}
    {handleResend}
    bind:verificationCode
  />
{/if}

{#if questionModal}
  <PasswordResetModal
    {ayLogo}
    closeModal={closeQuestionModal}
    handleSubmit={handleFindSubmit}
    title="Find your X account"
    hint="Enter the email associated with your account to change your password."
    bind:email
    buttonText="Next"
    showSecurityQuestion={false}
  />
{/if}

{#if resetModal}
  <PasswordResetModal
    {ayLogo}
    closeModal={closeResetModal}
    handleSubmit={handleResetSubmit}
    title="Answer this question"
    hint={securityQuestion}
    bind:securityAnswer
    bind:newPassword
    buttonText="Reset Password"
    showSecurityQuestion={true}
  />
{/if}

<style>

  :global(*) {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
    Oxygen, Ubuntu, Cantarell, "Open Sans", "Helvetica Neue", sans-serif;
  }
</style>