import type { Component } from "svelte";
import Landing from "../pages/Landing.svelte";
import RegisterPartOne from "../pages/Register/RegisterPartOne.svelte";
import RegisterPartTwo from "../pages/Register/RegisterPartTwo.svelte";
import RegisterPartThree from "../pages/Register/RegisterPartThree.svelte";
import RegisterPartFour from "../pages/Register/RegisterPartFour.svelte";
import Login from "../pages/Login/Login.svelte";
import GoogleLogin from "../pages/Login/GoogleLogin.svelte";
import ForgottenPassword from "../pages/Home/ForgottenPassword.svelte";
import Logout from "../pages/Logout.svelte";
import HomePage from "../pages/Home/HomePage.svelte";
import AdminMain from "../pages/Admin/AdminMain.svelte";

interface RouteConfig {
  path: string;
  component: Component;
  authRequired?: boolean;
  adminOnly?: boolean;
  guestOnly?: boolean;
  exact?: boolean;
}

export const routes: RouteConfig[] = [
  { path: "/", component: Landing, exact: true },
  { path: "/register", component: RegisterPartOne, guestOnly: true },
  { path: "/register/section-2", component: RegisterPartTwo, guestOnly: true },
  { path: "/register/section-3", component: RegisterPartThree, guestOnly: true },
  { path: "/register/section-4", component: RegisterPartFour, guestOnly: true },
  { path: "/login", component: Login, guestOnly: true },
  { path: "/forgot-password", component: ForgottenPassword, guestOnly: true },
  { path: "/auth/callback", component: GoogleLogin },
  { path: "/logout", component: Logout },

  { path: "/home", component: HomePage, authRequired: true },
  { path: "/home/following", component: HomePage, authRequired: true },
  { path: "/tweet/:tweetId", component: HomePage, authRequired: true },
  { path: "/bookmarks", component: HomePage, authRequired: true },
  { path: "/messages", component: HomePage, authRequired: true },
  { path: "/messages/:chatroom", component: HomePage, authRequired: true },
  { path: "/explore", component: HomePage, authRequired: true },
  { path: "/notification", component: HomePage, authRequired: true },
  { path: "/settings", component: HomePage, authRequired: true },
  { path: "/profile/:username", component: HomePage, authRequired: true },
  { path: "/profile/:username/likes", component: HomePage, authRequired: true },
  { path: "/profile/:username/replies", component: HomePage, authRequired: true },
  { path: "/profile/:username/media", component: HomePage, authRequired: true },
  { path: "/communities", component: HomePage, authRequired: true },
  { path: "/create-community", component: HomePage, authRequired: true },
  { path: "/community/:communityId", component: HomePage, authRequired: true },
  { path: "/community/:communityId/latest", component: HomePage, authRequired: true },
  { path: "/community/:communityId/media", component: HomePage, authRequired: true },
  { path: "/community/:communityId/about", component: HomePage, authRequired: true },
  { path: "/community/:communityId/manage-members", component: HomePage, authRequired: true },  { path: "/explore", component: HomePage, authRequired: true },
  { path: "/premium", component: HomePage, authRequired: true },

  { path: "/admin", component: AdminMain, adminOnly: true },
  { path: "/admin/users", component: AdminMain, adminOnly: true },
  { path: "/admin/analytics", component: AdminMain, adminOnly: true },
  { path: "/admin/settings", component: AdminMain, adminOnly: true },
];