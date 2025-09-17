<script lang="ts">
  import { createEventDispatcher } from "svelte";

  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;
  export let initialDate: Date = new Date();
  import Schedule from "../../assets/Schedule.png";

  const dispatch = createEventDispatcher();
  let scheduleDate = new Date(initialDate);

  const minDate = new Date();
  minDate.setMinutes(minDate.getMinutes() + 5);
  if (scheduleDate < minDate) {
    scheduleDate = new Date(minDate);
  }

  function closeModal() {
    dispatch("close");
  }

  function confirmSchedule() {
    dispatch("confirm", scheduleDate);
  }

  function clearSchedule() {
    dispatch("clear");
    closeModal();
  }

  function setMonth(monthIndex: number) {
    const newDate = new Date(scheduleDate);
    newDate.setMonth(monthIndex);

    const daysInMonth = new Date(newDate.getFullYear(), monthIndex + 1, 0).getDate();
    if (newDate.getDate() > daysInMonth) {
      newDate.setDate(daysInMonth);
    }

    scheduleDate = newDate;
  }

  function setDay(day: number) {
    const newDate = new Date(scheduleDate);
    newDate.setDate(day);
    scheduleDate = newDate;
  }

  function setYear(year: number) {
    const newDate = new Date(scheduleDate);
    newDate.setFullYear(year);
    scheduleDate = newDate;
  }

  function setHour(hour: number, isPM: boolean) {
    const newDate = new Date(scheduleDate);
    newDate.setHours(isPM ? (hour === 12 ? 12 : hour + 12) : (hour === 12 ? 0 : hour));
    scheduleDate = newDate;
  }

  function setMinute(minute: number) {
    const newDate = new Date(scheduleDate);
    newDate.setMinutes(minute);
    scheduleDate = newDate;
  }

  function setAmPm(isPM: boolean) {
    const newDate = new Date(scheduleDate);
    const currentHour = newDate.getHours();
    const is12Hour = currentHour === 0 || currentHour === 12;

    if (isPM && currentHour < 12) {
      newDate.setHours(currentHour + 12);
    } else if (!isPM && currentHour >= 12) {
      newDate.setHours(currentHour - 12);
    }

    scheduleDate = newDate;
  }

  $: daysInMonth = new Date(scheduleDate.getFullYear(), scheduleDate.getMonth() + 1, 0).getDate();

  $: currentMonth = scheduleDate.getMonth();
  $: currentDay = scheduleDate.getDate();
  $: currentYear = scheduleDate.getFullYear();
  $: currentHour = scheduleDate.getHours() % 12 || 12;
  $: currentMinute = scheduleDate.getMinutes();
  $: isPM = scheduleDate.getHours() >= 12;

  $: previewText = scheduleDate.toLocaleDateString("en-US", {
    weekday: "short",
    month: "short",
    day: "numeric",
    year: "numeric"
  }) + " at " + scheduleDate.toLocaleTimeString("en-US", {
    hour: "numeric",
    minute: "2-digit",
    hour12: true
  });
</script>

<div class="modal-overlay" on:click={closeModal}>
  <div class="schedule-modal" class:mobile={isMobile} on:click|stopPropagation>
    <div class="schedule-modal-header">
      <button class="close-button" on:click={closeModal}>✕</button>
      <h3>Schedule</h3>
      <button class="confirm-button" on:click={confirmSchedule}>Confirm</button>
    </div>

    <div class="schedule-preview">
      <img src={Schedule || "/placeholder.svg"} alt="Schedule" class="schedule-icon {isDarkMode && "dark-theme"}" />
      <span>{previewText}</span>
    </div>

    <div class="schedule-section">
      <h4>Date</h4>
      <div class="date-selectors">
        <div class="date-selector">
          <select bind:value={currentMonth} on:change={() => setMonth(currentMonth)}>
            {#each ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"] as month, i}
              <option value={i}>{month}</option>
            {/each}
          </select>
          <span>Month</span>
        </div>
        <div class="date-selector">
          <select bind:value={currentDay} on:change={() => setDay(currentDay)}>
            {#each Array(daysInMonth).fill(0).map((_, i) => i + 1) as day}
              <option value={day}>{day}</option>
            {/each}
          </select>
          <span>Day</span>
        </div>
        <div class="date-selector">
          <select bind:value={currentYear} on:change={() => setYear(currentYear)}>
            {#each [new Date().getFullYear(), new Date().getFullYear() + 1, new Date().getFullYear() + 2] as year}
              <option value={year}>{year}</option>
            {/each}
          </select>
          <span>Year</span>
        </div>
      </div>
    </div>

    <div class="schedule-section">
      <h4>Time</h4>
      <div class="time-selectors">
        <div class="time-selector">
          <select bind:value={currentHour} on:change={() => setHour(currentHour, isPM)}>
            {#each Array(12).fill(0).map((_, i) => i + 1) as hour}
              <option value={hour}>{hour}</option>
            {/each}
          </select>
          <span>Hour</span>
        </div>
        <div class="time-selector">
          <select bind:value={currentMinute} on:change={() => setMinute(currentMinute)}>
            {#each Array(60).fill(0).map((_, i) => i) as minute}
              <option value={minute}>{minute.toString().padStart(2, "0")}</option>
            {/each}
          </select>
          <span>Minute</span>
        </div>
        <div class="time-selector">
          <select bind:value={isPM} on:change={() => setAmPm(isPM)}>
            <option value={false}>AM</option>
            <option value={true}>PM</option>
          </select>
          <span>AM/PM</span>
        </div>
      </div>
    </div>

    <div class="clear-schedule-section">
      <button class="clear-schedule-button" on:click={clearSchedule}>
        Clear schedule
      </button>
    </div>
  </div>
</div>

<style>
  .dark-theme {
    filter: invert(1);
  }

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

  .schedule-modal {
    background-color: var(--bg-primary);
    border-radius: 16px;
    width: 90%;
    max-width: 500px;
    max-height: 80vh;
    overflow-y: auto;
  }

  .schedule-modal.mobile {
    width: 100%;
    height: 100%;
    border-radius: 0;
    max-height: none;
    display: flex;
    flex-direction: column;
  }

  .schedule-modal-header {
    display: flex;
    align-items: center;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .schedule-modal-header h3 {
    flex: 1;
    text-align: center;
    margin: 0;
  }

  .close-button {
    background: none;
    border: none;
    color: var(--text-primary);
    font-size: 18px;
    cursor: pointer;
  }

  .confirm-button {
    background-color: var(--primary-color);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 6px 16px;
    font-weight: 700;
    font-size: 14px;
    cursor: pointer;
  }

  .schedule-preview {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
    color: var(--text-primary);
  }

  .schedule-icon {
    width: 16px;
    height: 16px;
  }

  .schedule-section {
    padding: 16px;
    border-bottom: 1px solid var(--border-color);
  }

  .schedule-section h4 {
    margin-bottom: 12px;
    color: var(--text-primary);
  }

  .date-selectors, .time-selectors {
    display: flex;
    gap: 12px;
  }

  .date-selector, .time-selector {
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .date-selector select, .time-selector select {
    padding: 10px;
    background-color: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 4px;
    color: var(--text-primary);
    margin-bottom: 4px;
  }

  .date-selector span, .time-selector span {
    color: var(--text-secondary);
    font-size: 12px;
  }

  .clear-schedule-section {
    padding: 16px;
    display: flex;
    justify-content: center;
    border-bottom: 1px solid var(--border-color);
  }

  .clear-schedule-button {
    color: #f4212e;
    background: none;
    border: none;
    padding: 8px 16px;
    cursor: pointer;
    font-weight: 500;
    font-size: 15px;
  }

  .clear-schedule-button:hover {
    text-decoration: underline;
  }

  @media (max-width: 768px) {
    .date-selectors, .time-selectors {
      flex-direction: column;
    }

    .schedule-modal {
      width: 100%;
      height: 100%;
      border-radius: 0;
      max-width: none;
    }
  }
</style>