<script lang="ts">
  import { onMount } from "svelte";
  import axios from "axios";
  import { fade } from "svelte/transition";
  import type { User, Community, PremiumRequest, ReportRequest, Category } from '../types/type';
  import Users from "../assets/Profile.png";
  import NewsLetter from "../assets/newsletter.png";
  import CommunityPic from "../assets/Community.png";
  import Premium from "../assets/premium.png";
  import Report from "../assets/report.png";
  import CategoryPic from "../assets/category.png";

  let currentUser: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
  let activeTab: "users" | "newsletters" | "communities" | "premium" | "reports" | "categories" = "users";
  let isLoading = true;
  let users: User[] = [];
  let communities: Community[] = [];
  let premiumRequests: PremiumRequest[] = [];
  let reportRequests: ReportRequest[] = [];
  let threadCategories: Category[] = [];
  let communityCategories: Category[] = [];

  let newsletterContent = "";
  let isSendingNewsletter = false;
  let newsletterSent = false;

  let newCategoryTitle = "";
  let newCategoryType: "thread" | "community" = "thread";
  let editingCategory: Category | null = null;
  let originalCategoryTitle = ""; 

  let currentPage = 1;
  let itemsPerPage = 10;
  let totalPages = 1;

  let searchQuery = "";
  let statusFilter: "all" | "pending" | "approved" | "rejected" = "all";

  let toast = { message: "", type: "success", visible: false };

  onMount(async () => {
    const user: User | null = localStorage.getItem("user") ? JSON.parse(localStorage.getItem("user")!) : null;
    if(!user){
      window.location.href = "/";
    } else if(user?.is_admin === false) {
      window.location.href = "/home";
    } else {
      currentUser = user;
      await loadUsers();
    }
  });

  async function loadUsers() {
    try {
      isLoading = true;
      const response = await axios.get("http://localhost:8080/get-all-user");
      users = response.data.users || [];
      calculatePagination(users.length);
      isLoading = false;
    } catch (error) {
      console.error("Error loading users:", error);
      isLoading = false;
    }
  }

  async function loadCommunities() {
    try {
      isLoading = true;
      const response = await axios.get("http://localhost:8080/get-all-communities");
      communities = response.data.communities || [];
      console.log("Communities loaded:", communities);
      calculatePagination(communities.length);
      isLoading = false;
    } catch (error) {
      console.error("Error loading communities:", error);
      isLoading = false;
    }
  }

  async function loadPremiumRequests() {
    try {
      isLoading = true;
      const response = await axios.get("http://localhost:8080/get-premium-request");
      const premiumWithUsers = await Promise.all((response.data.requests || []).map(async (premium: PremiumRequest) => {
        try {
          const userResponse = await axios.get(`http://localhost:8080/get-user/${premium.user_id}`);
          
          return {
            ...premium,
            user: userResponse.data.user
          };
        } catch (error) {
          console.error(`Error fetching users for premium ${premium.id}:`, error);
          return premium;
        }
      }));
      premiumRequests = premiumWithUsers;
      console.log("Premium requests loaded:", premiumRequests);
      calculatePagination(premiumRequests.length);
      isLoading = false;
    } catch (error) {
      console.error("Error loading premium requests:", error);
      isLoading = false;
    }
  }

  async function loadReportRequests() {
    try {
      isLoading = true;
      const response = await axios.get("http://localhost:8080/get-report-request");
      const reportsWithUsers = await Promise.all((response.data.requests || []).map(async (report: ReportRequest) => {
        try {
          const reporterResponse = await axios.get(`http://localhost:8080/get-user/${report.reporter_id}`);
          const reportedResponse = await axios.get(`http://localhost:8080/get-user/${report.reported_id}`);
          
          return {
            ...report,
            reporter: reporterResponse.data.user,
            reported: reportedResponse.data.user
          };
        } catch (error) {
          console.error(`Error fetching users for report ${report.id}:`, error);
          return report;
        }
      }));
      
      reportRequests = reportsWithUsers;
      calculatePagination(reportRequests.length);
      isLoading = false;
    } catch (error) {
      console.error("Error loading report requests:", error);
      isLoading = false;
    }
  }

  async function loadCategories() {
    try {
      isLoading = true;
    
      const threadResponse = await axios.get("http://localhost:8080/get-thread-categories");
      const threadCategoriesData = threadResponse.data.categories || [];
      threadCategories = threadCategoriesData
      .filter((cat: string) => cat && cat.trim() !== "")
      .map((cat: string) => ({ title: cat }));

      console.log("Thread categories loaded:", threadCategories);
     
      const communityResponse = await axios.get("http://localhost:8080/get-community-categories");
      const communityCategoriesData = communityResponse.data.categories || [];
      communityCategories = communityCategoriesData
      .filter((cat: string) => cat && cat.trim() !== "")
      .map((cat: string) => ({ title: cat }));

      console.log("Community categories loaded:", communityCategories);
    
      calculatePagination(threadCategories.length + communityCategories.length);
      isLoading = false;
    } catch (error) {
      console.error("Error loading categories:", error);
      threadCategories = [];
      communityCategories = [];
      isLoading = false;
    }
  }

  async function toggleUserBan(user: User) {
    try {
      if (user.is_banned) {
        await axios.patch(`http://localhost:8080/unban-user/${user.id}`);
      } else {
        await axios.patch(`http://localhost:8080/ban-user/${user.id}`);
      }
      
      user.is_banned = !user.is_banned;
      users = [...users];
      
      showToast(`User ${user.username} has been ${user.is_banned ? 'banned' : 'unbanned'}`);
    } catch (error) {
      console.error("Error toggling user ban:", error);
      showToast("Error updating user status", "error");
    }
  }

  async function sendNewsletter(event: Event) {
    event.preventDefault();
    if (!newsletterContent.trim()) {
      showToast("Please provide both subject and content", "error");
      return;
    }
    
    try {
      isSendingNewsletter = true;
      
      await axios.post("http://localhost:8080/newsletter", {
        message: newsletterContent
      });
      
      newsletterContent = "";
      newsletterSent = true;
      
      setTimeout(() => {
        newsletterSent = false;
      }, 5000);
      
      showToast("Newsletter sent successfully");
    } catch (error) {
      console.error("Error sending newsletter:", error);
      showToast("Error sending newsletter", "error");
    } finally {
      isSendingNewsletter = false;
    }
  }

  async function handlePremiumRequest(request: PremiumRequest, approve: boolean) {
    try {
      await axios.patch("http://localhost:8080/update-premium-request", {
        id: request.id,
        status: approve ? "Approved" : "Rejected"
      });
      
      request.status = approve ? "Approved" : "Rejected";
      premiumRequests = [...premiumRequests];

      if (approve) {
        await axios.patch(`http://localhost:8080/verify-user/${request.user_id}`);
      }
      
      showToast(`Premium request ${approve ? 'Approved' : 'Rejected'}`);
    } catch (error) {
      console.error("Error handling premium request:", error);
      showToast("Error updating request", "error");
    }
  }

  async function handleReportRequest(report: ReportRequest, approve: boolean) {
    try {
      await axios.patch("http://localhost:8080/update-report-request", {
        id: report.id,
        status: approve ? "Approved" : "Rejected"
      });
      
      report.status = approve ? "Approved" : "Rejected";
      reportRequests = [...reportRequests];
      
      if (approve) {
        await axios.patch(`http://localhost:8080/ban-user/${report.reported_id}`);
      }
      
      showToast(`Report ${approve ? 'Approved' : 'Rejected'}`);
    } catch (error) {
      console.error("Error handling report:", error);
      showToast("Error updating report", "error");
    }
  }

  async function createCategory() {
    if (!newCategoryTitle.trim()) {
      showToast("Please enter a category title", "error");
      return;
    }
    
    try {
      await axios.post(`http://localhost:8080/create-${newCategoryType}-category`, {
        category: newCategoryTitle
      });
      
      await loadCategories();
      
      newCategoryTitle = "";
      showToast("Category created successfully");
    } catch (error) {
      console.error("Error creating category:", error);
      showToast("Error creating category", "error");
    }
  }

  async function updateCategory() {
    if (!editingCategory || !editingCategory.title.trim()) {
      showToast("Please enter a category title", "error");
      return;
    }
  
    try {
      const isThreadCategory = threadCategories.some(cat => cat.title === originalCategoryTitle);
      const categoryType = isThreadCategory ? "thread" : "community";
    
      await axios.patch(`http://localhost:8080/update-${categoryType}-category`, {
        old_category: originalCategoryTitle, 
        new_category: editingCategory.title
      });
    
      await loadCategories();
    
      editingCategory = null;
      originalCategoryTitle = "";
      showToast("Category updated successfully");
    } catch (error) {
      console.error("Error updating category:", error);
      showToast("Error updating category", "error");
    }
  }

  async function deleteCategory(category: Category, type: "thread" | "community") {
    try {
      await axios.delete(`http://localhost:8080/delete-${type}-category/${category.title}`);
      
      await loadCategories();
      
      showToast("Category deleted successfully");
    } catch (error) {
      console.error("Error deleting category:", error);
      showToast("Error deleting category", "error");
    }
  }

  async function approveCommunity(community: Community) {
    try {
      await axios.patch(`http://localhost:8080/approve-community/${community.id}`);
      
      community.review = true;
      communities = [...communities];
      
      showToast(`Community ${community.name} Approved`);
    } catch (error) {
      console.error("Error approving community:", error);
      showToast("Error approving community", "error");
    }
  }

  async function rejectCommunity(community: Community) {
    try {
      await axios.patch(`http://localhost:8080/reject-community/${community.id}`);
      
      community.review = false;
      communities = [...communities];
    
      showToast(`Community ${community.name} Rejected`);
    } catch (error) {
      console.error("Error rejecting community:", error);
      showToast("Error rejecting community", "error");
    }
  }

  function calculatePagination(totalItems: number) {
    totalPages = Math.ceil(totalItems / itemsPerPage);
    if (currentPage > totalPages) {
      currentPage = Math.max(1, totalPages);
    }
  }

  function changePage(page: number) {
    currentPage = page;
  }

  function changeTab(tab: typeof activeTab) {
    activeTab = tab;
    currentPage = 1;
    searchQuery = "";
    statusFilter = "all";
    
    switch (tab) {
      case "users":
        loadUsers();
        break;
      case "communities":
        loadCommunities();
        break;
      case "premium":
        loadPremiumRequests();
        break;
      case "reports":
        loadReportRequests();
        break;
      case "categories":
        loadCategories();
        break;
    }
  }

  function filterItems<T>(items: T[], query: string, filterFn: (item: T, query: string) => boolean): T[] {
    if (!query.trim() && statusFilter === "all") return items;
    
    return items.filter(item => {
      const matchesQuery = !query.trim() || filterFn(item, query.toLowerCase());
      const matchesStatus = statusFilter === "all" || (item as any).status === statusFilter;
      
      return matchesQuery && matchesStatus;
    });
  }

  function paginateItems<T>(items: T[]): T[] {
    const startIndex = (currentPage - 1) * itemsPerPage;
    const endIndex = startIndex + itemsPerPage;
    return items.slice(startIndex, endIndex);
  }
  
  function showToast(message: string, type: "success" | "error" = "success") {
    toast = { message, type, visible: true };
    
    setTimeout(() => {
      toast.visible = false;
    }, 3000);
  }

  $: filteredUsers = filterItems(users, searchQuery, (user, query) => 
    user.name.toLowerCase().includes(query) || 
    user.username.toLowerCase().includes(query) || 
    user.email.toLowerCase().includes(query)
  );

  $: filteredCommunities = filterItems(communities, searchQuery, (community, query) => 
    community.name.toLowerCase().includes(query) || 
    community.description.toLowerCase().includes(query)
  );

  $: filteredPremiumRequests = filterItems(premiumRequests, searchQuery, (request, query) => 
    request.reason.toLowerCase().includes(query)
  );

  $: filteredReportRequests = filterItems(reportRequests, searchQuery, (report, query) => 
    (report.reporter?.name || "").toLowerCase().includes(query) || 
    (report.reported?.name || "").toLowerCase().includes(query) || 
    report.reason.toLowerCase().includes(query)
  );

  $: filteredCategories = filterItems(
    [...threadCategories, ...communityCategories], 
    searchQuery, 
    (category, query) => category.title.toLowerCase().includes(query)
  );

  $: paginatedUsers = paginateItems(filteredUsers);
  $: paginatedCommunities = paginateItems(filteredCommunities);
  $: paginatedPremiumRequests = paginateItems(filteredPremiumRequests);
  $: paginatedReportRequests = paginateItems(filteredReportRequests);
  $: paginatedCategories = paginateItems(filteredCategories);
</script>

<div class="admin-dashboard">
  <div class="admin-sidebar">
    <div class="admin-logo" onclick={() => window.location.href = "/"}>
      <div class="logo-container">
        <div class="logo-icon">AY</div>
        <h1>Admin Panel</h1>
      </div>
    </div>
    
    <nav class="admin-nav">
      <button 
        class="nav-item {activeTab === 'users' ? 'active' : ''}" 
        onclick={() => changeTab('users')}
      >
        <div class="nav-icon">
          <img src={Users} alt="User" class="invert"/>
        </div>
        <span class="nav-text">Users</span>
        <div class="nav-indicator"></div>
      </button>
      
      <button 
        class="nav-item {activeTab === 'newsletters' ? 'active' : ''}" 
        onclick={() => changeTab('newsletters')}
      >
        <div class="nav-icon">
          <img src={NewsLetter} alt="NewsLetter" class="invert"/>
        </div>
        <span class="nav-text">Newsletters</span>
        <div class="nav-indicator"></div>
      </button>
      
      <button 
        class="nav-item {activeTab === 'communities' ? 'active' : ''}" 
        onclick={() => changeTab('communities')}
      >
        <div class="nav-icon">
          <img src={CommunityPic} alt="Community" class="invert"/>
        </div>
        <span class="nav-text">Communities</span>
        <div class="nav-indicator"></div>
      </button>
      
      <button 
        class="nav-item {activeTab === 'premium' ? 'active' : ''}" 
        onclick={() => changeTab('premium')}
      >
        <div class="nav-icon">
          <img src={Premium} alt="Premium" class="invert"/>
        </div>
        <span class="nav-text">Premium</span>
        <div class="nav-indicator"></div>
      </button>
      
      <button 
        class="nav-item {activeTab === 'reports' ? 'active' : ''}" 
        onclick={() => changeTab('reports')}
      >
        <div class="nav-icon">
          <img src={Report} alt="Report" class="invert"/>
        </div>
        <span class="nav-text">Reports</span>
        <div class="nav-indicator"></div>
      </button>
      
      <button 
        class="nav-item {activeTab === 'categories' ? 'active' : ''}" 
        onclick={() => changeTab('categories')}
      >
        <div class="nav-icon">
          <img src={CategoryPic} alt="Category" class="invert"/>
        </div>
        <span class="nav-text">Categories</span>
        <div class="nav-indicator"></div>
      </button>
    </nav>
    
    <div class="admin-user">
      <div class="user-avatar">
        <img src={currentUser?.profile_picture} alt="Admin" />
      </div>
      <div class="user-info">
        <div class="user-name">{currentUser?.name || 'Admin'}</div>
        <div class="user-role">Administrator</div>
      </div>
    </div>
  </div>
  
  <div class="admin-main">
    <div class="admin-header">
      <div class="header-content">
        <div class="header-title">
          <h2>{activeTab.charAt(0).toUpperCase() + activeTab.slice(1)}</h2>
          <div class="header-subtitle">Manage your platform</div>
        </div>
      </div>
    </div>
    
    <div class="admin-content">
      {#if isLoading}
        <div class="loading-state">
          <div class="loading-spinner"></div>
          <p>Loading data...</p>
        </div>
      {:else}
        {#if activeTab === 'users'}
          <div class="content-card">
            <div class="card-header">
              <h3>User Management</h3>
              <div class="stats-row">
                <div class="stat-item">
                  <span class="stat-value">{users.length}</span>
                  <span class="stat-label">Total Users</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{users.filter(u => u.is_banned).length}</span>
                  <span class="stat-label">Banned</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{users.filter(u => u.is_verified).length}</span>
                  <span class="stat-label">Verified</span>
                </div>
              </div>
            </div>
            
            <div class="table-wrapper">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>User</th>
                    <th>Email</th>
                    <th>Joined</th>
                    <th>Status</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {#if paginatedUsers.length === 0}
                    <tr>
                      <td colspan="5" class="empty-state">No users found</td>
                    </tr>
                  {:else}
                    {#each paginatedUsers as user}
                      <tr class="table-row">
                        <td class="user-cell">
                          <div class="user-info">
                            <div class="user-avatar">
                              <img src={user.profile_picture} alt={user.name} />
                            </div>
                            <div class="user-details">
                              <div class="user-name">
                                {user.name}
                                {#if user.is_verified}
                                  <span class="verified-badge">✓</span>
                                {/if}
                              </div>
                              <div class="user-handle">@{user.username}</div>
                            </div>
                          </div>
                        </td>
                        <td class="email-cell">{user.email}</td>
                        <td class="date-cell">{new Date(user.created_at).toLocaleDateString()}</td>
                        <td>
                          <span class="status-badge {user.is_banned ? 'banned' : 'active'}">
                            {user.is_banned ? 'Banned' : 'Active'}
                          </span>
                        </td>
                        <td>
                          <button 
                            class="action-btn {user.is_banned ? 'unban' : 'ban'}"
                            onclick={() => toggleUserBan(user)}
                          >
                            {user.is_banned ? 'Unban' : 'Ban'}
                          </button>
                        </td>
                      </tr>
                    {/each}
                  {/if}
                </tbody>
              </table>
            </div>
            
            {#if filteredUsers.length > itemsPerPage}
              <div class="pagination">
                <button 
                  class="pagination-btn" 
                  disabled={currentPage === 1}
                  onclick={() => changePage(currentPage - 1)}
                >
                  Previous
                </button>
                
                {#each Array(Math.min(totalPages, 5)) as _, i}
                  {@const page = i + 1}
                  <button 
                    class="pagination-btn {currentPage === page ? 'active' : ''}"
                    onclick={() => changePage(page)}
                  >
                    {page}
                  </button>
                {/each}
                
                <button 
                  class="pagination-btn" 
                  disabled={currentPage === totalPages}
                  onclick={() => changePage(currentPage + 1)}
                >
                  Next
                </button>
              </div>
            {/if}
          </div>
        {:else if activeTab === 'newsletters'}
          <div class="content-card">
            <div class="card-header">
              <h3>Newsletter Management</h3>
              <p>Send newsletters to all users</p>
            </div>
            
            <form class="newsletter-form" onsubmit={sendNewsletter}>
              <div class="form-group">
                <label for="content">Content</label>
                <textarea 
                  id="content" 
                  placeholder="Newsletter content..." 
                  rows="10" 
                  bind:value={newsletterContent}
                  class="form-textarea"
                ></textarea>
              </div>
              
              <div class="form-actions">
                <button 
                  class="primary-btn" 
                  type="submit"
                  disabled={isSendingNewsletter || !newsletterContent.trim()}
                >
                  {isSendingNewsletter ? 'Sending...' : 'Send Newsletter'}
                </button>
              </div>
              
              {#if newsletterSent}
                <div class="success-message" transition:fade>
                  Newsletter sent successfully!
                </div>
              {/if}
            </form>
          </div>
        {:else if activeTab === 'communities'}
          <div class="content-card">
            <div class="card-header">
              <h3>Community Management</h3>
              <div class="stats-row">
                <div class="stat-item">
                  <span class="stat-value">{communities.length}</span>
                  <span class="stat-label">Total Communities</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{communities.filter(c => !c.review).length}</span>
                  <span class="stat-label">Under Review</span>
                </div>
              </div>
            </div>
            
            <div class="table-wrapper">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>Community</th>
                    <th>Categories</th>
                    <th>Created</th>
                    <th>Status</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {#if paginatedCommunities.length === 0}
                    <tr>
                      <td colspan="4" class="empty-state">No communities found</td>
                    </tr>
                  {:else}
                    {#each paginatedCommunities as community}
                      <tr class="table-row">
                        <td>
                          <div class="community-info">
                            <div class="community-icon">
                              <img src={community.icon} alt={community.name} />
                            </div>
                            <div class="community-details">
                              <div class="community-name">{community.name}</div>
                              <div class="community-description">{community.description.substring(0, 50)}...</div>
                            </div>
                          </div>
                        </td>
                        <td>
                          <div class="categories-list">
                            {#each community.categories.slice(0, 2) as category}
                              <span class="category-tag">{category}</span>
                            {/each}
                            {#if community.categories.length > 2}
                              <span class="category-more">+{community.categories.length - 2}</span>
                            {/if}
                          </div>
                        </td>
                        <td class="date-cell">{new Date(community.created_at).toLocaleDateString()}</td>
                        <td>
                          <span class="status-badge {!community.review ? 'pending' : 'active'}">
                            {!community.review ? 'Under Review' : 'Active'}
                          </span>
                        </td>
                        <td>
                          {#if !community.review}
                            <div class="action-group">
                              <button 
                                class="action-btn approve"
                                onclick={() => approveCommunity(community)}
                              >
                                Approve
                              </button>
                              <button 
                                class="action-btn reject"
                                onclick={() => rejectCommunity(community)}
                              >
                                Reject
                              </button>
                            </div>
                          {:else}
                            <span class="action-completed">Approved</span>
                          {/if}
                        </td>
                      </tr>
                    {/each}
                  {/if}
                </tbody>
              </table>
            </div>
          </div>
        {:else if activeTab === 'premium'}
          <div class="content-card">
            <div class="card-header">
              <h3>Premium Requests</h3>
              <div class="stats-row">
                <div class="stat-item">
                  <span class="stat-value">{premiumRequests.filter(r => r.status === 'Pending').length}</span>
                  <span class="stat-label">Pending</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{premiumRequests.filter(r => r.status === 'Approved').length}</span>
                  <span class="stat-label">Approved</span>
                </div>
              </div>
            </div>
            
            <div class="table-wrapper">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>User ID</th>
                    <th>Reason</th>
                    <th>Status</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {#if paginatedPremiumRequests.length === 0}
                    <tr>
                      <td colspan="5" class="empty-state">No premium requests found</td>
                    </tr>
                  {:else}
                    {#each paginatedPremiumRequests as request}
                      <tr class="table-row">
                        <td class="reason-cell">
                          {#if request.user}
                            <div class="user-info">
                              <div class="user-avatar">
                                <img src={request.user.profile_picture} alt={request.user.name} />
                              </div>
                              <div class="user-details">
                                <div class="user-name">{request.user.name}</div>
                                <div class="user-handle">@{request.user.username}</div>
                              </div>
                            </div>
                          {:else}
                            <span class="unknown-user">Unknown user</span>
                          {/if}
                        <td class="reason-cell">{request.reason}</td>
                        <td>
                          <span class="status-badge {request.status}">
                            {request.status.charAt(0).toUpperCase() + request.status.slice(1)}
                          </span>
                        </td>
                        <td>
                          {#if request.status === 'Pending'}
                            <div class="action-group">
                              <button 
                                class="action-btn approve"
                                onclick={() => handlePremiumRequest(request, true)}
                              >
                                Approve
                              </button>
                              <button 
                                class="action-btn reject"
                                onclick={() => handlePremiumRequest(request, false)}
                              >
                                Reject
                              </button>
                            </div>
                          {:else}
                            <span class="action-completed">
                              {request.status === 'Approved' ? 'Approved' : 'Rejected'}
                            </span>
                          {/if}
                        </td>
                      </tr>
                    {/each}
                  {/if}
                </tbody>
              </table>
            </div>
          </div>
        {:else if activeTab === 'reports'}
          <div class="content-card">
            <div class="card-header">
              <h3>Report Management</h3>
              <div class="stats-row">
                <div class="stat-item">
                  <span class="stat-value">{reportRequests.filter(r => r.status === 'Pending').length}</span>
                  <span class="stat-label">Pending</span>
                </div>
                <div class="stat-item">
                  <span class="stat-value">{reportRequests.filter(r => r.status === 'Approved').length}</span>
                  <span class="stat-label">Resolved</span>
                </div>
              </div>
            </div>
            
            <div class="table-wrapper">
              <table class="data-table">
                <thead>
                  <tr>
                    <th>Reporter</th>
                    <th>Reported User</th>
                    <th>Reason</th>
                    <th>Status</th>
                    <th>Actions</th>
                  </tr>
                </thead>
                <tbody>
                  {#if paginatedReportRequests.length === 0}
                    <tr>
                      <td colspan="5" class="empty-state">No reports found</td>
                    </tr>
                  {:else}
                    {#each paginatedReportRequests as report}
                      <tr class="table-row">
                        <td class="user-cell">
                          {#if report.reporter}
                            <div class="user-info">
                              <div class="user-avatar">
                                <img src={report.reporter.profile_picture} alt={report.reporter.name} />
                              </div>
                              <div class="user-details">
                                <div class="user-name">{report.reporter.name}</div>
                                <div class="user-handle">@{report.reporter.username}</div>
                              </div>
                            </div>
                          {:else}
                            <span class="unknown-user">Unknown user</span>
                          {/if}
                        </td>
                        <td class="user-cell">
                          {#if report.reported}
                            <div class="user-info">
                              <div class="user-avatar">
                                <img src={report.reported.profile_picture} alt={report.reported.name} />
                              </div>
                              <div class="user-details">
                                <div class="user-name">{report.reported.name}</div>
                                <div class="user-handle">@{report.reported.username}</div>
                              </div>
                            </div>
                          {:else}
                            <span class="unknown-user">Unknown user</span>
                          {/if}
                        </td>
                        <td class="reason-cell">{report.reason}</td>
                        <td>
                          <span class="status-badge {report.status}">
                            {report.status.charAt(0).toUpperCase() + report.status.slice(1)}
                          </span>
                        </td>
                        <td>
                          {#if report.status === 'Pending'}
                            <div class="action-group">
                              <button 
                                class="action-btn approve"
                                onclick={() => handleReportRequest(report, true)}
                              >
                                Approve
                              </button>
                              <button 
                                class="action-btn reject"
                                onclick={() => handleReportRequest(report, false)}
                              >
                                Reject
                              </button>
                            </div>
                          {:else}
                            <span class="action-completed">
                              {report.status === 'Approved' ? 'Resolved' : 'Dismissed'}
                            </span>
                          {/if}
                        </td>
                      </tr>
                    {/each}
                  {/if}
                </tbody>
              </table>
            </div>
          </div>
        {:else if activeTab === 'categories'}
          <div class="content-card">
            <div class="card-header">
              <h3>Category Management</h3>
              <p>Manage thread and community categories</p>
            </div>
            
            <div class="category-form">
              <div class="form-row">
                <div class="form-group">
                  <label for="category-title">Category Title</label>
                  <input 
                    type="text" 
                    id="category-title" 
                    placeholder="Enter category title" 
                    bind:value={newCategoryTitle}
                    class="form-input"
                  />
                </div>
                
                <div class="form-group">
                  <label>Category Type</label>
                  <div class="radio-group">
                    <label class="radio-label">
                      <input 
                        type="radio" 
                        name="category-type" 
                        value="thread" 
                        bind:group={newCategoryType}
                      />
                      <span>Thread</span>
                    </label>
                    <label class="radio-label">
                      <input 
                        type="radio" 
                        name="category-type" 
                        value="community" 
                        bind:group={newCategoryType}
                      />
                      <span>Community</span>
                    </label>
                  </div>
                </div>
                
                <button 
                  class="primary-btn" 
                  onclick={createCategory}
                  disabled={!newCategoryTitle.trim()}
                >
                  Create Category
                </button>
              </div>
            </div>
            
            {#if editingCategory}
              <div class="category-form edit-form">
                <div class="form-row">
                  <div class="form-group">
                    <label for="edit-category-title">Category Title</label>
                    <input 
                      type="text" 
                      id="edit-category-title" 
                      placeholder="Enter category title" 
                      bind:value={editingCategory.title}
                      class="form-input"
                    />
                  </div>
                  
                  <div class="form-actions">
                    <button 
                      class="primary-btn" 
                      onclick={updateCategory}
                      disabled={!editingCategory.title.trim()}
                    >
                      Update
                    </button>
                    <button 
                      class="secondary-btn" 
                      onclick={() => editingCategory = null}
                    >
                      Cancel
                    </button>
                  </div>
                </div>
              </div>
            {/if}
            
            <div class="categories-section">
              <div class="category-type-section">
                <h4>Thread Categories</h4>
                <div class="categories-grid">
                  {#if threadCategories.length === 0}
                    <div class="empty-categories">No thread categories found</div>
                  {:else}
                    {#each threadCategories as category}
                      <div class="category-card">
                        <div class="category-title">{category.title}</div>
                        <div class="category-actions">
                          <button 
                            class="action-btn edit"
                            onclick={() => {
                              editingCategory = {...category};
                              originalCategoryTitle = category.title;
                            }}
                          >
                            Edit
                          </button>
                          <button 
                            class="action-btn delete"
                            onclick={() => deleteCategory(category, 'thread')}
                          >
                            Delete
                          </button>
                        </div>
                      </div>
                    {/each}
                  {/if}
                </div>
              </div>
              
              <div class="category-type-section">
                <h4>Community Categories</h4>
                <div class="categories-grid">
                  {#if communityCategories.length === 0}
                    <div class="empty-categories">No community categories found</div>
                  {:else}
                    {#each communityCategories as category}
                      <div class="category-card">
                        <div class="category-title">{category.title}</div>
                        <div class="category-actions">
                          <button 
                            class="action-btn edit"
                            onclick={() => {
                              editingCategory = {...category};
                              originalCategoryTitle = category.title;
                            }}
                          >
                            Edit
                          </button>
                          <button 
                            class="action-btn delete"
                            onclick={() => deleteCategory(category, 'community')}
                          >
                            Delete
                          </button>
                        </div>
                      </div>
                    {/each}
                  {/if}
                </div>
              </div>
            </div>
          </div>
        {/if}
      {/if}
    </div>
  </div>
</div>

{#if toast.visible}
  <div class="toast {toast.type}" transition:fade>
    <div class="toast-content">
      <div class="toast-icon">
        {#if toast.type === 'success'}
          ✓
        {:else}
          ✕
        {/if}
      </div>
      <span>{toast.message}</span>
    </div>
  </div>
{/if}

<style>
  .invert{
    width: 24px;
    height: 24px;
    filter: invert(1);
  }

  :root {
    --bg-primary: #000000;
    --bg-secondary: #16181c;
    --bg-tertiary: #1c1f23;
    --bg-card: #16181c;
    --text-primary: #e7e9ea;
    --text-secondary: #71767b;
    --border-color: #2f3336;
    --hover-color: rgba(231, 233, 234, 0.1);
    --primary-color: #1d9bf0;
    --success-color: #00ba7c;
    --error-color: #f4212e;
    --warning-color: #ffad1f;
    --gradient-primary: linear-gradient(135deg, #1d9bf0 0%, #1a8cd8 100%);
  }

  .admin-dashboard {
    display: flex;
    height: 100vh;
    background-color: var(--bg-primary);
    color: var(--text-primary);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
  }

  .admin-sidebar {
    width: 280px;
    background: var(--bg-secondary);
    border-right: 1px solid var(--border-color);
    display: flex;
    flex-direction: column;
    position: relative;
    overflow: hidden;
  }

  .admin-sidebar::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 1px;
    background: var(--gradient-primary);
  }

  .admin-logo {
    cursor: pointer;
    padding: 20px;
    border-bottom: 1px solid var(--border-color);
  }

  .logo-container {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .logo-icon {
    width: 32px;
    height: 32px;
    background: var(--gradient-primary);
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 18px;
    font-weight: bold;
  }

  .admin-logo h1 {
    font-size: 20px;
    font-weight: 800;
    margin: 0;
    background: var(--gradient-primary);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .admin-nav {
    flex: 1;
    padding: 20px 0;
  }

  .nav-item {
    display: flex;
    align-items: center;
    width: 100%;
    padding: 16px 20px;
    margin: 4px 0;
    background: none;
    border: none;
    color: var(--text-primary);
    cursor: pointer;
    transition: all 0.3s ease;
    text-align: left;
    border-radius: 0;
    font-size: 18px;
    font-weight: 500;
    position: relative;
    overflow: hidden;
  }

  .nav-item::before {
    content: '';
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    width: 4px;
    background: var(--primary-color);
    transform: scaleY(0);
    transition: transform 0.3s ease;
  }

  .nav-item:hover {
    background: var(--hover-color);
    transform: translateX(4px);
  }

  .nav-item.active {
    background: rgba(29, 155, 240, 0.1);
    color: var(--primary-color);
    font-weight: 700;
  }

  .nav-item.active::before {
    transform: scaleY(1);
  }

  .nav-icon {
    margin-right: 16px;
    width: 26px;
    height: 26px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .nav-text {
    flex: 1;
  }

  .nav-indicator {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--primary-color);
    opacity: 0;
    transition: opacity 0.3s ease;
  }

  .nav-item.active .nav-indicator {
    opacity: 1;
  }

  .admin-user {
    padding: 20px;
    border-top: 1px solid var(--border-color);
    display: flex;
    align-items: center;
    gap: 12px;
    background: var(--bg-tertiary);
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    border: 2px solid var(--primary-color);
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-info {
    flex: 1;
  }

  .user-name {
    font-weight: 700;
    font-size: 14px;
  }

  .user-role {
    font-size: 12px;
    color: var(--text-secondary);
  }

  .admin-main {
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .admin-header {
    background: var(--bg-primary);
    border-bottom: 1px solid var(--border-color);
    backdrop-filter: blur(12px);
    position: sticky;
    top: 0;
    z-index: 10;
  }

  .header-content {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;
  }

  .header-title h2 {
    font-size: 24px;
    font-weight: 800;
    margin: 0;
    background: var(--gradient-primary);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .header-subtitle {
    font-size: 14px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .search-controls {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .search-box {
    position: relative;
    display: flex;
    align-items: center;
  }

  .status-filter {
    padding: 12px 16px;
    border: 1px solid var(--border-color);
    border-radius: 9999px;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 15px;
    cursor: pointer;
    outline: none;
  }

  .admin-content {
    flex: 1;
    padding: 24px;
    overflow-y: auto;
    background: var(--bg-primary);
  }

  .content-card {
    background: var(--bg-card);
    border: 1px solid var(--border-color);
    border-radius: 16px;
    overflow: hidden;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  }

  .card-header {
    padding: 24px;
    border-bottom: 1px solid var(--border-color);
    background: var(--bg-tertiary);
  }

  .card-header h3 {
    font-size: 20px;
    font-weight: 800;
    margin: 0 0 8px 0;
  }

  .card-header p {
    color: var(--text-secondary);
    margin: 0;
    font-size: 14px;
  }

  .stats-row {
    display: flex;
    gap: 24px;
    margin-top: 16px;
  }

  .stat-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 12px 16px;
    background: var(--bg-secondary);
    border-radius: 12px;
    border: 1px solid var(--border-color);
  }

  .stat-value {
    font-size: 24px;
    font-weight: 800;
    color: var(--primary-color);
  }

  .stat-label {
    font-size: 12px;
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 80px 0;
    color: var(--text-secondary);
  }

  .loading-spinner {
    width: 40px;
    height: 40px;
    border: 3px solid var(--border-color);
    border-top-color: var(--primary-color);
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 16px;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .table-wrapper {
    overflow-x: auto;
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
  }

  .data-table th {
    background: var(--bg-tertiary);
    padding: 16px 20px;
    text-align: left;
    font-weight: 700;
    font-size: 14px;
    color: var(--text-primary);
    border-bottom: 1px solid var(--border-color);
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .data-table td {
    padding: 16px 20px;
    border-bottom: 1px solid var(--border-color);
    font-size: 14px;
  }

  .table-row {
    transition: background-color 0.2s ease;
  }

  .table-row:hover {
    background: var(--hover-color);
  }

  .empty-state {
    text-align: center;
    color: var(--text-secondary);
    font-style: italic;
    padding: 60px 20px;
  }

  .user-cell {
    min-width: 200px;
  }

  .user-info {
    display: flex;
    align-items: center;
  }

  .user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    overflow: hidden;
    margin-right: 12px;
    flex-shrink: 0;
    border: 2px solid var(--border-color);
  }

  .user-avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .user-details {
    min-width: 0;
  }

  .user-name {
    font-weight: 700;
    display: flex;
    align-items: center;
    color: var(--text-primary);
  }

  .user-handle {
    color: var(--text-secondary);
    font-size: 13px;
  }

  .verified-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 16px;
    height: 16px;
    background: var(--primary-color);
    color: white;
    border-radius: 50%;
    font-size: 10px;
    margin-left: 4px;
  }

  .unknown-user {
    color: var(--text-secondary);
    font-style: italic;
  }

  .email-cell {
    color: var(--text-secondary);
    font-size: 13px;
  }

  .date-cell {
    color: var(--text-secondary);
    font-size: 13px;
  }

  .reason-cell {
    max-width: 200px;
    word-wrap: break-word;
    color: var(--text-primary);
  }

  .community-info {
    display: flex;
    align-items: center;
    min-width: 250px;
  }

  .community-icon {
    width: 40px;
    height: 40px;
    border-radius: 8px;
    overflow: hidden;
    margin-right: 12px;
    border: 1px solid var(--border-color);
  }

  .community-icon img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .community-details {
    min-width: 0;
  }

  .community-name {
    font-weight: 700;
    margin-bottom: 4px;
    color: var(--text-primary);
  }

  .community-description {
    color: var(--text-secondary);
    font-size: 13px;
  }

  .categories-list {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .category-tag {
    background: var(--bg-tertiary);
    color: var(--text-primary);
    padding: 4px 8px;
    border-radius: 12px;
    font-size: 11px;
    border: 1px solid var(--border-color);
  }

  .category-more {
    color: var(--text-secondary);
    font-size: 11px;
    padding: 4px 8px;
  }

  .documents {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .doc-link {
    color: var(--primary-color);
    text-decoration: none;
    font-size: 13px;
    padding: 4px 8px;
    border-radius: 6px;
    border: 1px solid var(--primary-color);
    transition: all 0.2s ease;
  }

  .doc-link:hover {
    background: rgba(29, 155, 240, 0.1);
  }

  .status-badge {
    padding: 6px 12px;
    border-radius: 9999px;
    font-size: 11px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .status-badge.active {
    background: var(--success-color);
    color: white;
  }

  .status-badge.banned {
    background: var(--error-color);
    color: white;
  }

  .status-badge.pending {
    background: var(--warning-color);
    color: white;
  }

  .status-badge.approved {
    background: var(--success-color);
    color: white;
  }

  .status-badge.rejected {
    background: var(--error-color);
    color: white;
  }

  .action-btn {
    padding: 8px 16px;
    border: none;
    border-radius: 9999px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
    transition: all 0.2s ease;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .action-btn.ban {
    background: var(--error-color);
    color: white;
  }

  .action-btn.unban {
    background: var(--success-color);
    color: white;
  }

  .action-btn.approve {
    background: var(--success-color);
    color: white;
  }

  .action-btn.reject {
    background: var(--error-color);
    color: white;
  }

  .action-btn.edit {
    background: var(--primary-color);
    color: white;
  }

  .action-btn.delete {
    background: var(--error-color);
    color: white;
  }

  .action-btn:hover:not(:disabled) {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  }

  .action-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .action-group {
    display: flex;
    gap: 8px;
  }

  .action-completed {
    color: var(--text-secondary);
    font-style: italic;
    font-size: 13px;
  }

  .pagination {
    display: flex;
    justify-content: center;
    align-items: center;
    gap: 8px;
    padding: 24px;
    border-top: 1px solid var(--border-color);
    background: var(--bg-tertiary);
  }

  .pagination-btn {
    padding: 10px 16px;
    border: 1px solid var(--border-color);
    border-radius: 9999px;
    background: var(--bg-secondary);
    color: var(--text-primary);
    cursor: pointer;
    transition: all 0.2s ease;
    font-size: 14px;
    font-weight: 600;
  }

  .pagination-btn:hover:not(:disabled) {
    background: var(--hover-color);
    transform: translateY(-1px);
  }

  .pagination-btn.active {
    background: var(--primary-color);
    color: white;
    border-color: var(--primary-color);
  }

  .pagination-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .newsletter-form,
  .category-form {
    padding: 24px;
  }

  .form-group {
    margin-bottom: 20px;
  }

  .form-row {
    display: flex;
    align-items: end;
    gap: 16px;
    flex-wrap: wrap;
  }

  .form-group label {
    display: block;
    margin-bottom: 8px;
    font-weight: 700;
    color: var(--text-primary);
    font-size: 14px;
  }

  .form-input,
  .form-textarea {
    width: 100%;
    padding: 12px 16px;
    border: 1px solid var(--border-color);
    border-radius: 12px;
    background: var(--bg-secondary);
    color: var(--text-primary);
    font-size: 15px;
    font-family: inherit;
    outline: none;
    transition: all 0.3s ease;
  }

  .form-input:focus,
  .form-textarea:focus {
    border-color: var(--primary-color);
    box-shadow: 0 0 0 2px rgba(29, 155, 240, 0.2);
  }

  .form-textarea {
    resize: vertical;
    min-height: 120px;
  }

  .radio-group {
    display: flex;
    gap: 16px;
  }

  .radio-label {
    display: flex;
    align-items: center;
    cursor: pointer;
    color: var(--text-primary);
    font-weight: 500;
  }

  .radio-label input[type="radio"] {
    margin-right: 8px;
    accent-color: var(--primary-color);
  }

  .primary-btn {
    background: var(--gradient-primary);
    color: white;
    border: none;
    border-radius: 9999px;
    padding: 12px 24px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    transition: all 0.2s ease;
    text-transform: uppercase;
    letter-spacing: 0.5px;
  }

  .primary-btn:hover:not(:disabled) {
    transform: translateY(-2px);
    box-shadow: 0 8px 25px rgba(29, 155, 240, 0.3);
  }

  .primary-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .secondary-btn {
    background: var(--bg-secondary);
    color: var(--text-primary);
    border: 1px solid var(--border-color);
    border-radius: 9999px;
    padding: 12px 24px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    transition: all 0.2s ease;
  }

  .secondary-btn:hover {
    background: var(--hover-color);
  }

  .form-actions {
    display: flex;
    gap: 12px;
    margin-top: 20px;
  }

  .edit-form {
    border: 2px solid var(--primary-color);
    margin-top: 20px;
    border-radius: 16px;
  }

  .categories-section {
    padding: 24px;
    border-top: 1px solid var(--border-color);
  }

  .category-type-section {
    margin-bottom: 32px;
  }

  .category-type-section h4 {
    margin: 0 0 16px 0;
    font-size: 18px;
    font-weight: 700;
    color: var(--text-primary);
  }

  .categories-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    gap: 16px;
  }

  .category-card {
    background: var(--bg-secondary);
    border: 1px solid var(--border-color);
    border-radius: 12px;
    padding: 16px;
    transition: all 0.2s ease;
  }

  .category-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    border-color: var(--primary-color);
  }

  .category-title {
    font-weight: 700;
    margin-bottom: 12px;
    color: var(--text-primary);
  }

  .category-actions {
    display: flex;
    gap: 8px;
  }

  .empty-categories {
    text-align: center;
    color: var(--text-secondary);
    font-style: italic;
    padding: 40px;
    border: 2px dashed var(--border-color);
    border-radius: 12px;
  }

  .success-message {
    margin-top: 16px;
    padding: 16px 20px;
    background: var(--success-color);
    color: white;
    border-radius: 12px;
    text-align: center;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
  }

  .success-message::before {
    content: '✓';
    font-weight: bold;
  }

  .toast {
    position: fixed;
    top: 24px;
    right: 24px;
    border-radius: 12px;
    z-index: 1000;
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
    backdrop-filter: blur(12px);
    border: 1px solid var(--border-color);
  }

  .toast.success {
    background: rgba(0, 186, 124, 0.9);
  }

  .toast.error {
    background: rgba(244, 33, 46, 0.9);
  }

  .toast-content {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 16px 20px;
    color: white;
    font-weight: 600;
  }

  .toast-icon {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.2);
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 12px;
    font-weight: bold;
  }

  @media (max-width: 1200px) {
    .admin-sidebar {
      width: 240px;
    }

    .search-box input {
      width: 250px;
    }

    .stats-row {
      flex-wrap: wrap;
    }
  }

  @media (max-width: 768px) {
    .admin-dashboard {
      flex-direction: column;
    }

    .admin-sidebar {
      width: 100%;
      height: auto;
      border-right: none;
      border-bottom: 1px solid var(--border-color);
    }

    .admin-nav {
      display: flex;
      overflow-x: auto;
      padding: 8px;
      gap: 8px;
    }

    .nav-item {
      white-space: nowrap;
      min-width: 120px;
      font-size: 16px;
      padding: 12px 16px;
    }

    .nav-item:hover {
      transform: none;
    }

    .nav-icon {
      width: 20px;
      height: 20px;
      margin-right: 8px;
    }

    .header-content {
      flex-direction: column;
      align-items: stretch;
      gap: 16px;
    }

    .search-controls {
      flex-direction: column;
      align-items: stretch;
    }

    .search-box input {
      width: 100%;
    }

    .data-table {
      font-size: 13px;
    }

    .data-table th,
    .data-table td {
      padding: 12px 8px;
    }

    .user-info {
      flex-direction: column;
      align-items: flex-start;
    }

    .user-avatar {
      margin-right: 0;
      margin-bottom: 8px;
    }

    .action-group {
      flex-direction: column;
      gap: 4px;
    }

    .form-row {
      flex-direction: column;
      align-items: stretch;
    }

    .pagination {
      flex-wrap: wrap;
      gap: 4px;
    }

    .admin-content {
      padding: 16px;
    }

    .categories-grid {
      grid-template-columns: 1fr;
    }

    .stats-row {
      flex-direction: column;
    }

    .toast {
      left: 16px;
      right: 16px;
      top: 16px;
    }
  }

  @media (max-width: 480px) {
    .nav-item {
      font-size: 14px;
      padding: 10px 12px;
    }

    .nav-icon {
      width: 18px;
      height: 18px;
      margin-right: 6px;
    }

    .header-title h2 {
      font-size: 20px;
    }

    .data-table th,
    .data-table td {
      padding: 8px 4px;
      font-size: 12px;
    }

    .action-btn {
      padding: 6px 12px;
      font-size: 11px;
    }

    .user-avatar {
      width: 32px;
      height: 32px;
    }

    .card-header {
      padding: 16px;
    }

    .newsletter-form,
    .category-form {
      padding: 16px;
    }
  }
  
  .user-id-cell {
    font-family: monospace;
    color: var(--text-secondary);
    font-size: 13px;
  }
</style>
