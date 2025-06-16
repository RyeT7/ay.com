<script lang="ts">
  import { ArrowLeft } from "@lucide/svelte";
  import { Shield, Monitor, User, UserX, Bell } from "lucide-svelte";
  const securitySettings = $state({
    accountPrivacy: "public",
  });

  const displaySettings = $state({
    fontSize: "medium",
    fontColor: "default",
  });

  const notificationSettings = $state({
    likes: true,
    reposts: true,
    follows: true,
    mentions: true,
    community: true,
  });

  let blockedAccounts = $state([
    {
      id: "1",
      name: "Blocked User 1",
      username: "blockeduser1",
      profilePicture: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
      blockedDate: "2024-12-15",
    },
    {
      id: "2",
      name: "Spam Account",
      username: "spamaccount",
      profilePicture: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
      blockedDate: "2024-12-10",
    },
    {
      id: "3",
      name: "Toxic User",
      username: "toxicuser",
      profilePicture: "https://mheomhxohnjvdnehxwat.supabase.co/storage/v1/object/public/aycom/default/defaultprofilepicture.jpg",
      blockedDate: "2024-12-08",
    },
  ]);

  let activeTab = $state("security");
  let showDeactivateConfirm = $state(false);  const tabs = [
    { id: "security", label: "Security", mobileLabel: "Security", icon: Shield },
    { id: "display", label: "Display", mobileLabel: "Display", icon: Monitor },
    { id: "account", label: "Your Account", mobileLabel: "Account", icon: User },
    { id: "blocked", label: "Blocked Accounts", mobileLabel: "Blocked", icon: UserX },
    { id: "notifications", label: "Notification Preferences", mobileLabel: "Notifs", icon: Bell },
  ];
  function handlePrivacyChange(privacy: string) {
    securitySettings.accountPrivacy = privacy;
  }

  function handleFontSizeChange(size: string) {
    displaySettings.fontSize = size;
  }

  function handleFontColorChange(color: string) {
    displaySettings.fontColor = color;
  }

  function handleNotificationToggle(type: string) {
    notificationSettings[type as keyof typeof notificationSettings] = !notificationSettings[type as keyof typeof notificationSettings];
  }

  function handleUnblockUser(userId: string) {
    blockedAccounts = blockedAccounts.filter(account => account.id !== userId);
  }

  function handleDeactivateAccount() {
    showDeactivateConfirm = true;
  }

  function confirmDeactivate() {
    showDeactivateConfirm = false;
  }

  function cancelDeactivate() {
    showDeactivateConfirm = false;
  }
</script>

<div class="settings-page">
  <div class="container">
    <header class="main-header">
        <div class="header-content">
            <button type="button" class="tweet-back" onclick={() => history.back()}>
                <ArrowLeft />
                <h1>Settings</h1>
            </button>
        </div>
    </header>

    <div class="settings-content">
      <div class="settings-sidebar">        <nav class="settings-nav">
          {#each tabs as tab (tab.id)}            <button
              type="button"
              class="settings-tab"
              class:active={activeTab === tab.id}
              onclick={() => activeTab = tab.id}
            >
            <tab.icon class="tab-icon" size={20} />
              <span class="tab-text tab-text-desktop">{tab.label}</span>
              <span class="tab-text tab-text-mobile">{tab.mobileLabel}</span>
            </button>
          {/each}
        </nav>
      </div>

      <div class="settings-main">
        {#if activeTab === "security"}
          <div class="settings-section">
            <h2>Security Settings</h2>
            <p class="section-description">Control who can view your content and interact with your account.</p>

            <div class="setting-item">
              <div class="setting-header">
                <h3>Account Privacy</h3>
                <p>Choose who can see your posts and profile information.</p>
              </div>
              <div class="privacy-options">
                <label class="privacy-option">
                  <input
                    type="radio"
                    name="privacy"
                    value="public"
                    checked={securitySettings.accountPrivacy === "public"}
                    onchange={() => handlePrivacyChange("public")}
                  />
                  <div class="radio-content">
                    <h4>Public</h4>
                    <p>Anyone can see your posts and profile</p>
                  </div>
                </label>
                <label class="privacy-option">
                  <input
                    type="radio"
                    name="privacy"
                    value="private"
                    checked={securitySettings.accountPrivacy === "private"}
                    onchange={() => handlePrivacyChange("private")}
                  />
                  <div class="radio-content">
                    <h4>Private</h4>
                    <p>Only followers can see your posts</p>
                  </div>
                </label>
              </div>
            </div>
          </div>
        {:else if activeTab === "display"}
          <div class="settings-section">
            <h2>Display Settings</h2>
            <p class="section-description">Customize your viewing experience with font size and color preferences.</p>

            <div class="setting-item">
              <div class="setting-header">
                <h3>Font Size</h3>
                <p>Choose the text size that works best for you.</p>
              </div>
              <div class="font-size-options">
                {#each ["small", "medium", "large"] as size (size)}
                  <button
                    type="button"
                    class="font-option"
                    class:active={displaySettings.fontSize === size}
                    onclick={() => handleFontSizeChange(size)}
                  >
                    <span class="font-preview" class:small={size === "small"} class:medium={size === "medium"} class:large={size === "large"}>
                      Aa
                    </span>
                    <span class="font-label">{size.charAt(0).toUpperCase() + size.slice(1)}</span>
                  </button>
                {/each}
              </div>
            </div>
            <div class="setting-item">
              <div class="setting-header">
                <h3>Font Color</h3>
                <p>Select your preferred text color theme.</p>
              </div>
              <div class="color-options">
                {#each [
                  { id: "default", label: "Default", colorClass: "color-default" },
                  { id: "blue", label: "Blue", colorClass: "color-blue" },
                  { id: "green", label: "Green", colorClass: "color-green" },
                  { id: "red", label: "Red", colorClass: "color-red" }
                ] as colorOption (colorOption.id)}
                  <button
                    type="button"
                    class="color-option"
                    class:active={displaySettings.fontColor === colorOption.id}
                    onclick={() => handleFontColorChange(colorOption.id)}
                  >
                    <div class="color-preview {colorOption.colorClass}"></div>
                    <span>{colorOption.label}</span>
                  </button>
                {/each}
              </div>
            </div>
          </div>
        {:else if activeTab === "account"}
          <div class="settings-section">
            <h2>Your Account</h2>
            <p class="section-description">Manage your account settings and preferences.</p>
            <div class="setting-item danger-zone">
              <div class="setting-header">
                <h3>Deactivate Account</h3>
                <p>This will deactivate your account. You can reactivate it anytime by logging back in.</p>
              </div>
              <button type="button" class="deactivate-btn" onclick={handleDeactivateAccount}>
                Deactivate Account
              </button>
            </div>
          </div>

        {:else if activeTab === "blocked"}
          <div class="settings-section">
            <h2>Blocked Accounts</h2>
            <p class="section-description">Manage accounts you have blocked. You can unblock them at any time.</p>
            <div class="blocked-accounts-list">
              {#if blockedAccounts.length === 0}
                <div class="empty-state">
                  <UserX size={48} color="var(--tertiary-color)" />
                  <h3>No blocked accounts</h3>
                  <p>You haven't blocked anyone yet.</p>
                </div>
              {:else}
                {#each blockedAccounts as account (account.id)}
                  <div class="blocked-account-item">
                    <div class="account-info">
                      <img src={account.profilePicture} alt="" class="account-avatar" />
                      <div class="account-details">
                        <h4>{account.name}</h4>
                        <p>@{account.username}</p>
                        <span class="blocked-date">Blocked on {new Date(account.blockedDate).toLocaleDateString()}</span>
                      </div>
                    </div>
                    <button
                      type="button"
                      class="unblock-btn"
                      onclick={() => handleUnblockUser(account.id)}
                    >
                      Unblock
                    </button>
                  </div>
                {/each}
              {/if}
            </div>
          </div>

        {:else if activeTab === "notifications"}
          <div class="settings-section">
            <h2>Notification Preferences</h2>
            <p class="section-description">Choose which notifications you want to receive.</p>
              <div class="notification-settings">
              {#each [
                { key: "likes", label: "Likes", description: "When someone likes your posts" },
                { key: "reposts", label: "Reposts", description: "When someone reposts your content" },
                { key: "follows", label: "Follows", description: "When someone follows you" },
                { key: "mentions", label: "Mentions", description: "When someone mentions you in a post" },
                { key: "community", label: "Community", description: "Updates from communities you've joined" }
              ] as notification (notification.key)}
                <div class="notification-item">
                  <div class="notification-info">
                    <h4>{notification.label}</h4>
                    <p>{notification.description}</p>
                  </div>
                  <label class="toggle-switch">
                    <input
                      type="checkbox"
                      checked={notificationSettings[notification.key as keyof typeof notificationSettings]}
                      onchange={() => handleNotificationToggle(notification.key)}
                    />
                    <span class="toggle-slider"></span>
                  </label>
                </div>
              {/each}
            </div>
          </div>
        {/if}
      </div>
    </div>
  </div>
</div>

{#if showDeactivateConfirm}
  <div class="modal-overlay">
    <div class="confirm-modal">
      <h3>Deactivate Account</h3>
      <p>Are you sure you want to deactivate your account? You can reactivate it by logging back in.</p>
      <div class="modal-actions">
        <button type="button" class="cancel-btn" onclick={cancelDeactivate}>Cancel</button>
        <button type="button" class="confirm-btn" onclick={confirmDeactivate}>Deactivate</button>
      </div>
    </div>
  </div>
{/if}

<style>  .settings-page {
    min-height: 100vh;
    background-color: var(--primary-color);
    color: var(--contrast-color);
    width: 100%;
    overflow-x: hidden;
  }

  .settings-page * {
    box-sizing: border-box;
  }
  .container {
    margin: 0 auto;
    border-left: 1px solid var(--secondary-color);
    border-right: 1px solid var(--secondary-color);
    height: 100vh;
    overflow-y: auto;
    max-width: 100vw;
  }

  @media screen and (max-width: 768px) {
    .container {
      border-left: none;
      border-right: none;
      width: 100%;
      max-width: 100vw;
      overflow-x: hidden;
    }
  }
  .main-header {
    position: sticky;
    top: 0;
    background-color: var(--primary-color);
    backdrop-filter: blur(12px);
    border-bottom: 1px solid var(--secondary-color);
    padding: 12px 16px;
    z-index: 10;
  }

  .header-content {
    display: flex;
    align-items: center;
    gap: 16px;
  }

  .tweet-back {
    background: transparent;
    border: none;
    display: flex;
    align-items: center;
    gap: 16px;
    color: var(--contrast-color);
    cursor: pointer;
    padding: 0;
  }

  .tweet-back h1 {
    font-size: 20px;
    font-weight: 700;
    margin: 0;
  }

  @media screen and (max-width: 768px) {
    .tweet-back h1 {
      font-size: 18px;
    }
  }
  .settings-content {
    display: grid;
    grid-template-columns: 250px 1fr;
    min-height: calc(100vh - 73px);
    width: 100%;
    overflow-x: hidden;
  }
  @media screen and (max-width: 768px) {
    .settings-content {
      grid-template-columns: 1fr;
      grid-template-rows: auto 1fr;
      width: 100%;
      max-width: 100vw;
      overflow-x: hidden;
      gap: 0;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .settings-content {
      grid-template-columns: 200px 1fr;
    }
  }
  .settings-sidebar {
    border-right: 1px solid var(--secondary-color);
    padding: 0;
  }
  @media screen and (max-width: 768px) {
    .settings-sidebar {
      border-right: none;
      border-bottom: 1px solid var(--secondary-color);
      background-color: var(--primary-color);
      position: relative;
      overflow-x: auto;
      overflow-y: hidden;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .settings-sidebar {
      padding: 0;
    }
  }
  .settings-nav {
    display: flex;
    flex-direction: column;
  }
  @media screen and (max-width: 768px) {
    .settings-nav {
      flex-direction: row;
      overflow-x: auto;
      overflow-y: hidden;
      scrollbar-width: none;
      -ms-overflow-style: none;
      padding: 0 8px;
      scroll-behavior: smooth;
      gap: 0;
      -webkit-overflow-scrolling: touch;
      display: flex;
      flex-wrap: nowrap;
    }

    .settings-nav::-webkit-scrollbar {
      display: none;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .settings-nav {
      flex-direction: column;
    }
  }
  .settings-tab {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 16px 20px;
    background: transparent;
    border: none;
    color: var(--contrast-color);
    cursor: pointer;
    transition: background-color 0.2s;
    border-bottom: 1px solid var(--secondary-color);
    text-align: left;
    font-size: 15px;
  }
  @media screen and (max-width: 768px) {
    .settings-tab {
      flex-direction: column;
      gap: 6px;
      padding: 16px 12px;
      border-bottom: none;
      border-right: 1px solid var(--secondary-color);
      white-space: nowrap;
      min-width: 90px;
      max-width: 100px;
      flex-shrink: 0;
      text-align: center;
      justify-content: center;
      height: 70px;
      flex: none;
    }

    .settings-tab:first-child {
      margin-left: 8px;
    }

    .settings-tab:last-child {
      border-right: none;
      margin-right: 8px;
    }

    .tab-text {
      font-size: 12px;
      text-align: center;
      line-height: 1.3;
      word-break: break-word;
      hyphens: auto;
    }

    .tab-text-desktop {
      display: none;
    }

    .tab-text-mobile {
      display: block;
    }

    .tab-icon {
      width: 20px;
      height: 20px;
      flex-shrink: 0;
    }
  }
  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .settings-tab {
      padding: 14px 16px;
      font-size: 14px;
    }

    .tab-text {
      font-size: 14px;
    }

    .tab-text-desktop {
      display: block;
    }

    .tab-text-mobile {
      display: none;
    }

    .tab-icon {
      width: 20px;
      height: 20px;
    }
  }
  @media screen and (min-width: 1025px) {
    .tab-text-desktop {
      display: block;
    }

    .tab-text-mobile {
      display: none;
    }

    .tab-icon {
      width: 20px;
      height: 20px;
    }
  }

  .settings-tab:hover {
    background-color: var(--secondary-color);
  }

  .settings-tab.active {
    background-color: var(--secondary-color);
    color: var(--blue);
    font-weight: 600;
  }  .settings-main {
    padding: 24px;
    overflow-y: auto;
    overflow-x: hidden;
    width: 100%;
    min-width: 0;
    max-width: 100%;
  }

  @media screen and (max-width: 768px) {
    .settings-main {
      padding: 16px;
      width: 100%;
      max-width: 100vw;
      overflow-x: hidden;
      box-sizing: border-box;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .settings-main {
      padding: 20px;
    }
  }  .settings-section h2 {
    font-size: 24px;
    font-weight: 700;
    margin: 0 0 8px 0;
  }

  @media screen and (max-width: 768px) {
    .settings-section h2 {
      font-size: 20px;
    }
  }

  .section-description {
    color: var(--tertiary-color);
    margin: 0 0 32px 0;
    font-size: 16px;
  }

  @media screen and (max-width: 768px) {
    .section-description {
      font-size: 14px;
      margin: 0 0 24px 0;
    }
  }  .setting-item {
    margin-bottom: 32px;
    padding-bottom: 32px;
    border-bottom: 1px solid var(--secondary-color);
    width: 100%;
    max-width: 100%;
    overflow-x: hidden;
  }

  .setting-item:last-child {
    border-bottom: none;
  }

  @media screen and (max-width: 768px) {
    .setting-item {
      margin-bottom: 24px;
      padding-bottom: 24px;
      width: 100%;
      max-width: 100%;
    }
  }

  .setting-header h3 {
    font-size: 18px;
    font-weight: 600;
    margin: 0 0 4px 0;
  }

  .setting-header p {
    color: var(--tertiary-color);
    margin: 0 0 16px 0;
  }

  @media screen and (max-width: 768px) {
    .setting-header h3 {
      font-size: 16px;
    }

    .setting-header p {
      font-size: 14px;
      margin: 0 0 12px 0;
    }
  }
  .privacy-options {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .privacy-option {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 16px;
    border: 1px solid var(--secondary-color);
    border-radius: 8px;
    cursor: pointer;
    transition: border-color 0.2s;
  }

  @media screen and (max-width: 768px) {
    .privacy-option {
      padding: 12px;
      gap: 8px;
    }
  }

  .privacy-option:hover {
    border-color: var(--blue);
  }

  .privacy-option input[type="radio"] {
    margin-top: 4px;
    accent-color: var(--blue);
  }

  .radio-content h4 {
    margin: 0 0 4px 0;
    font-size: 16px;
    font-weight: 600;
  }

  .radio-content p {
    margin: 0;
    color: var(--tertiary-color);
    font-size: 14px;
  }

  @media screen and (max-width: 768px) {
    .radio-content h4 {
      font-size: 14px;
    }

    .radio-content p {
      font-size: 12px;
    }
  }
  .font-size-options {
    display: flex;
    gap: 16px;
    width: 100%;
    overflow-x: hidden;
    flex-wrap: wrap;
  }

  @media screen and (max-width: 768px) {
    .font-size-options {
      flex-direction: column;
      gap: 12px;
      width: 100%;
      max-width: 100%;
      flex-wrap: nowrap;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .font-size-options {
      gap: 12px;
    }
  }
  .font-option {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 16px;
    border: 1px solid var(--secondary-color);
    border-radius: 8px;
    background: transparent;
    color: var(--contrast-color);
    cursor: pointer;
    transition: all 0.2s;
    min-width: 80px;
  }

  @media screen and (max-width: 768px) {
    .font-option {
      flex-direction: row;
      justify-content: flex-start;
      text-align: left;
      padding: 12px;
      min-width: unset;
      width: 100%;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .font-option {
      min-width: 70px;
      padding: 12px;
    }
  }

  .font-option:hover {
    border-color: var(--blue);
  }

  .font-option.active {
    border-color: var(--blue);
    background-color: rgba(29, 155, 240, 0.1);
  }

  .font-preview {
    font-weight: 600;
  }

  .font-preview.small {
    font-size: 16px;
  }

  .font-preview.medium {
    font-size: 20px;
  }

  .font-preview.large {
    font-size: 24px;
  }

  .font-label {
    font-size: 14px;
  }  .color-options {
    display: flex;
    gap: 16px;
    width: 100%;
    overflow-x: hidden;
    flex-wrap: wrap;
  }

  @media screen and (max-width: 768px) {
    .color-options {
      display: grid;
      grid-template-columns: repeat(2, 1fr);
      gap: 12px;
      width: 100%;
      max-width: 100%;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .color-options {
      gap: 12px;
    }
  }
  .color-option {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 16px;
    border: 1px solid var(--secondary-color);
    border-radius: 8px;
    background: transparent;
    color: var(--contrast-color);
    cursor: pointer;
    transition: all 0.2s;
    min-width: 80px;
  }

  @media screen and (max-width: 768px) {
    .color-option {
      min-width: 70px;
      padding: 12px;
      gap: 6px;
    }
  }

  @media screen and (min-width: 769px) and (max-width: 1024px) {
    .color-option {
      min-width: 70px;
      padding: 12px;
    }
  }

  .color-option:hover {
    border-color: var(--blue);
  }

  .color-option.active {
    border-color: var(--blue);
    background-color: rgba(29, 155, 240, 0.1);
  }
  .color-preview {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    border: 2px solid var(--secondary-color);
  }

  @media screen and (max-width: 768px) {
    .color-preview {
      width: 24px;
      height: 24px;
    }
  }

  .color-preview.color-default {
    background-color: var(--contrast-color);
  }

  .color-preview.color-blue {
    background-color: #1d9bf0;
  }

  .color-preview.color-green {
    background-color: #00ba7c;
  }

  .color-preview.color-red {
    background-color: #f91880;
  }
  .danger-zone {
    border: 1px solid var(--red);
    border-radius: 8px;
    padding: 24px;
    background-color: rgba(255, 0, 0, 0.05);
  }

  @media screen and (max-width: 768px) {
    .danger-zone {
      padding: 16px;
    }
  }

  .deactivate-btn {
    background-color: var(--red);
    color: white;
    border: none;
    padding: 12px 24px;
    border-radius: 8px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  @media screen and (max-width: 768px) {
    .deactivate-btn {
      width: 100%;
      padding: 14px 24px;
    }
  }

  .deactivate-btn:hover {
    background-color: #dc2626;
  }

  .blocked-accounts-list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 48px 24px;
    text-align: center;
  }

  .empty-state h3 {
    margin: 16px 0 8px 0;
    font-size: 20px;
    font-weight: 600;
  }

  .empty-state p {
    color: var(--tertiary-color);
    margin: 0;
  }
  .blocked-account-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    border: 1px solid var(--secondary-color);
    border-radius: 8px;
    gap: 12px;
  }

  @media screen and (max-width: 768px) {
    .blocked-account-item {
      flex-direction: column;
      align-items: flex-start;
      gap: 16px;
      padding: 16px;
    }
  }

  .account-info {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  @media screen and (max-width: 768px) {
    .account-info {
      width: 100%;
    }
  }

  .account-avatar {
    width: 48px;
    height: 48px;
    border-radius: 50%;
    object-fit: cover;
  }

  @media screen and (max-width: 768px) {
    .account-avatar {
      width: 40px;
      height: 40px;
    }
  }
  .account-details h4 {
    margin: 0 0 4px 0;
    font-size: 16px;
    font-weight: 600;
  }

  .account-details p {
    margin: 0 0 4px 0;
    color: var(--tertiary-color);
    font-size: 14px;
  }

  .blocked-date {
    color: var(--tertiary-color);
    font-size: 12px;
  }

  @media screen and (max-width: 768px) {
    .account-details h4 {
      font-size: 14px;
    }

    .account-details p {
      font-size: 12px;
    }

    .blocked-date {
      font-size: 11px;
    }
  }

  .unblock-btn {
    background-color: var(--blue);
    color: white;
    border: none;
    padding: 8px 16px;
    border-radius: 6px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  @media screen and (max-width: 768px) {
    .unblock-btn {
      width: 100%;
      padding: 10px 16px;
    }
  }

  .unblock-btn:hover {
    background-color: var(--blue-hover);
  }

  .notification-settings {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }
  .notification-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px;
    border: 1px solid var(--secondary-color);
    border-radius: 8px;
    gap: 16px;
  }

  @media screen and (max-width: 768px) {
    .notification-item {
      flex-direction: column;
      align-items: flex-start;
      gap: 16px;
      padding: 16px;
    }

    .notification-item .toggle-switch {
      align-self: flex-end;
    }
  }

  .notification-info h4 {
    margin: 0 0 4px 0;
    font-size: 16px;
    font-weight: 600;
  }

  .notification-info p {
    margin: 0;
    color: var(--tertiary-color);
    font-size: 14px;
  }

  @media screen and (max-width: 768px) {
    .notification-info h4 {
      font-size: 14px;
    }

    .notification-info p {
      font-size: 12px;
    }
  }

  .toggle-switch {
    position: relative;
    display: inline-block;
    width: 48px;
    height: 24px;
  }

  .toggle-switch input {
    opacity: 0;
    width: 0;
    height: 0;
  }

  .toggle-slider {
    position: absolute;
    cursor: pointer;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: var(--tertiary-color);
    transition: 0.2s;
    border-radius: 24px;
  }

  .toggle-slider:before {
    position: absolute;
    content: "";
    height: 18px;
    width: 18px;
    left: 3px;
    bottom: 3px;
    background-color: white;
    transition: 0.2s;
    border-radius: 50%;
  }

  .toggle-switch input:checked + .toggle-slider {
    background-color: var(--blue);
  }

  .toggle-switch input:checked + .toggle-slider:before {
    transform: translateX(24px);
  }
  .modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    padding: 16px;
  }

  .confirm-modal {
    background-color: var(--primary-color);
    border: 1px solid var(--secondary-color);
    border-radius: 12px;
    padding: 24px;
    max-width: 400px;
    width: 100%;
    text-align: center;
    box-sizing: border-box;
  }

  @media screen and (max-width: 768px) {
    .confirm-modal {
      padding: 20px;
      border-radius: 8px;
      max-width: 100%;
      margin: 0;
    }
  }

  .confirm-modal h3 {
    margin: 0 0 12px 0;
    font-size: 20px;
    font-weight: 700;
  }

  .confirm-modal p {
    margin: 0 0 24px 0;
    color: var(--tertiary-color);
  }

  @media screen and (max-width: 768px) {
    .confirm-modal h3 {
      font-size: 18px;
    }

    .confirm-modal p {
      font-size: 14px;
      margin: 0 0 20px 0;
    }
  }

  .modal-actions {
    display: flex;
    gap: 12px;
    justify-content: center;
  }

  @media screen and (max-width: 768px) {
    .modal-actions {
      flex-direction: column;
      gap: 8px;
    }
  }

  .cancel-btn {
    background-color: transparent;
    color: var(--contrast-color);
    border: 1px solid var(--secondary-color);
    padding: 10px 20px;
    border-radius: 6px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  .cancel-btn:hover {
    background-color: var(--secondary-color);
  }

  .confirm-btn {
    background-color: var(--red);
    color: white;
    border: none;
    padding: 10px 20px;
    border-radius: 6px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s;
  }
  @media screen and (max-width: 480px) {
    .settings-tab {
      min-width: 80px;
      max-width: 90px;
      padding: 14px 8px;
      flex: none;
    }

    .tab-text {
      font-size: 11px;
    }

    .settings-main {
      padding: 12px;
    }

    .setting-item {
      margin-bottom: 20px;
      padding-bottom: 20px;
    }

    .privacy-option,
    .font-option,
    .color-option {
      padding: 12px;
    }

    .color-options {
      grid-template-columns: 1fr;
    }

    .confirm-modal {
      padding: 16px;
      max-width: calc(100vw - 32px);
    }
  }

  .confirm-btn:hover {
    background-color: #dc2626;
  }
</style>
