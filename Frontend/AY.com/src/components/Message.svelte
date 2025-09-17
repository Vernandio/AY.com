<script lang="ts">
  import { createEventDispatcher, onMount } from "svelte";
  import type { Chat, User, Message, ChatParticipant } from "../types/type";
  import axios from "axios";

  import MessagesList from "./MessageList.svelte";
  import MessageDetail from "./MessageDetail.svelte";
  import NewChatModal from "./modals/NewChatModal.svelte";
  import ParticipantModal from "./modals/ParticipantModal.svelte";

  export let isDarkMode: boolean = false;
  export let isMobile: boolean = false;
  export let isTablet: boolean = false;

  const dispatch = createEventDispatcher();

  // User data
  const currentUser: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  if(!currentUser){
    window.location.href = "/";
  }

  // UI state
  let chats: Chat[] = [];
  let selectedChat: Chat | null = null;
  let isLoading = true;
  let showNewChatModal = false;
  let showParticipantModal = false;

  onMount(async () => {
    await fetchChats();
  });

  async function fetchChats() {
    try {
      isLoading = true;
      if (!currentUser) return;

      const response = await axios.get(`http://localhost:8080/get-chat/${currentUser.id}`);

      if (response.data.success) {
        chats = await Promise.all(response.data.chats.map(async (chat: Chat) => {
          const participantsResponse = await axios.get(`http://localhost:8080/get-participant/${chat.id}`);
          const chatParticipants = participantsResponse.data.participants || [];

          const messagesResponse = await axios.get(`http://localhost:8080/get-message/${chat.id}`);
          const chatMessages = messagesResponse.data.messages || [];

          chatMessages.sort((a: Message, b: Message) =>
            new Date(b.sent_at).getTime() - new Date(a.sent_at).getTime()
          );

          const lastMessage = chatMessages.length > 0 ? chatMessages[0] : null;

          const participantsWithDetails = await Promise.all(chatParticipants.map(async (participant: ChatParticipant) => {
            if (participant.user_id !== currentUser.id) {
              try {
                const userResponse = await axios.get(`http://localhost:8080/get-user/${participant.user_id}`);
                return {
                  ...participant,
                  user: userResponse.data.user
                };
              } catch (error) {
                console.error("Error fetching user:", error);
                return participant;
              }
            }
            return {
              ...participant,
              user: currentUser
            };
          }));

          // For non-group chats, use the other user's name
          let chatName = chat.name;
          if (!chat.is_group) {
            const otherParticipant = participantsWithDetails.find(p => p.user_id !== currentUser.id);
            if (otherParticipant && otherParticipant.user) {
              chatName = otherParticipant.user.name;
            }
          }

          return {
            ...chat,
            name: chatName,
            participants: participantsWithDetails,
            last_message: lastMessage,
            unread_count: 0
          };
        }));

        // Sort chats by last message time
        chats.sort((a, b) => {
          const aTime = a.last_message ? new Date(a.last_message.sent_at).getTime() : 0;
          const bTime = b.last_message ? new Date(b.last_message.sent_at).getTime() : 0;
          return bTime - aTime;
        });
      }
    } catch (error) {
      console.error("Error fetching chats:", error);
    } finally {
      isLoading = false;
    }
  }

  function handleSelectChat(event: { detail: { chat: Chat } }) {
    selectedChat = event.detail.chat;
  }

  function handleOpenNewChat() {
    showNewChatModal = true;
  }

  function handleCloseNewChat() {
    showNewChatModal = false;
  }

  function handleOpenParticipantModal() {
    showParticipantModal = true;
  }

  function handleCloseParticipantModal() {
    showParticipantModal = false;
  }

  async function handleCreateChat(event: { detail: { users: string[], name: string, isGroup: boolean } }) {
    try {
      const { users, name, isGroup } = event.detail;

      const response = await axios.post("http://localhost:8080/create-chat", {
        user_id: users,
        is_group: isGroup,
        name: name
      });

      if (response.data.success) {
        await fetchChats();
        showNewChatModal = false;

        if (chats.length > 0) {
          selectedChat = chats[0];
        }
      }
    } catch (error) {
      console.error("Error creating chat:", error);
    }
  }

  async function handleAddParticipant(event: { detail: { userId: string } }) {
    if (!selectedChat) return;

    try {
      const userId = event.detail.userId;

      const response = await axios.post("http://localhost:8080/add-participant", {
        chat_id: selectedChat.id,
        user_id: userId
      });

      if (response.data.success && selectedChat) {
        const updatedChat = {...selectedChat};
        await fetchChats();
        selectedChat = chats.find(c => c.id === updatedChat.id) || null;
      }
    } catch (error) {
      console.error("Error adding participant:", error);
    }
  }

  async function handleRemoveParticipant(event: { detail: { userId: string } }) {
    if (!selectedChat) return;

    try {
      const userId = event.detail.userId;

      const response = await axios.delete(`http://localhost:8080/remove-participant/${selectedChat.id}/${userId}`);

      if (response.data.success && selectedChat) {
        const updatedChat = {...selectedChat};
        await fetchChats();
        selectedChat = chats.find(c => c.id === updatedChat.id) || null;
      }
    } catch (error) {
      console.error("Error removing participant:", error);
    }
  }

  async function handleSendMessage() {
    await fetchChats();
  }
</script>

<div class="messages-container">
  <MessagesList
    {chats}
    {selectedChat}
    {isLoading}
    {isDarkMode}
    {isMobile}
    on:selectChat={handleSelectChat}
    on:openNewChat={handleOpenNewChat}
  />

  <MessageDetail
    chat={selectedChat}
    {currentUser}
    {isDarkMode}
    {isMobile}
    {isTablet}
    on:openParticipantModal={handleOpenParticipantModal}
    on:sendMessage={handleSendMessage}
  />
</div>

{#if showNewChatModal}
  <NewChatModal
    {currentUser}
    {isDarkMode}
    on:close={handleCloseNewChat}
    on:createChat={handleCreateChat}
  />
{/if}

{#if showParticipantModal && selectedChat}
  <ParticipantModal
    chat={selectedChat}
    {currentUser}
    {isDarkMode}
    on:close={handleCloseParticipantModal}
    on:addParticipant={handleAddParticipant}
    on:removeParticipant={handleRemoveParticipant}
  />
{/if}

<style>
  .messages-container {
    display: flex;
    width: 100%;
    height: 100vh;
    background-color: var(--bg-primary);
  }

  @media (max-width: 768px) {
    .messages-container {
      flex-direction: column;
    }
  }

  /* Tablet Responsive */
  @media (max-width: 1024px) {
    .messages-container {
      height: 100vh;
    }
  }

  /* Mobile Responsive */
  @media (max-width: 768px) {
    .messages-container {
      flex-direction: row;
      height: 100vh;
      overflow: hidden;
    }
  }

  @media (max-width: 480px) {
    .messages-container {
      height: 100vh;
      position: relative;
    }
  }
</style>