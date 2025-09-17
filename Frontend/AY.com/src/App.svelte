<script lang="ts">
	import CommunityDetail from "./components/CommunityDetail.svelte";
  import { Router, Route } from "svelte-routing";
  import HomePage from "./Pages/HomePage.svelte";
  import LandingPage from "./Pages/LandingPage.svelte";
  import DetailPage from "./Pages/DetailPage.svelte";
  import BookmarkPage from "./Pages/BookmarkPage.svelte";
  import NotificationPage from "./Pages/NotificationPage.svelte";
  import MessagePage from "./Pages/MessagePage.svelte";
  import CommunityPage from "./Pages/CommunityPage.svelte";
  import ProfilePage from "./Pages/ProfilePage.svelte";
  import SettingPage from "./Pages/SettingPage.svelte";
  import PremiumPage from "./Pages/PremiumPage.svelte";
  import ExplorePage from "./Pages/ExplorePage.svelte";
  import CommunityDetailPage from "./Pages/CommunityDetailPage.svelte";
  import AdminPage from "./Pages/AdminPage.svelte";
</script>

<main>
  <Router>
    <Route path="/">
      <LandingPage />
    </Route>
    <Route path="/*">
      <LandingPage />
    </Route>
    <Route path="/home">
      <HomePage />
    </Route>
    <Route path="/bookmark">
      <BookmarkPage />
    </Route>
    <Route path="/notification">
      <NotificationPage />
    </Route>
    <Route path="/message">
      <MessagePage />
    </Route>
    <Route path="/communities">
      <CommunityPage />
    </Route>
    <Route path="/community/:communityid">
      <CommunityDetailPage />
    </Route>
    <Route path="/profile/:userid">
      <ProfilePage />
    </Route>
    <Route path="/settings">
      <SettingPage />
    </Route>
    <Route path="/premium">
      <PremiumPage />
    </Route>
    <Route path="/explore">
      <ExplorePage />
    </Route>
    <Route path="/thread/:threadid">
      <DetailPage />
    </Route>
    <Route path="/admin">
      <AdminPage />
    </Route>
  </Router>
</main>

<style>
  main {
    padding: 0;
    margin: 0;
    height: 100%;
  }
</style>
