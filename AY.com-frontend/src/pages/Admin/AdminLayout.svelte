<script lang="ts">
	import { Crown, Users, BarChart3, Settings, LogOut } from "lucide-svelte";
	import type { Snippet } from "svelte";

	const { children, currentPage = "premium" } = $props<{
		children: Snippet;
		currentPage?: "premium" | "users" | "analytics" | "settings";
	}>();

	const userInfo = $state({
		nickname: "Admin",
		username: "admin",
		profilePicture: "/default.jpg"
	});

	const handleLogout = async () => {
		// Implement admin logout logic
		window.location.href = "/login";
	};

	const navigationItems = [
		{
			id: "premium",
			label: "Premium Requests",
			icon: Crown,
			href: "/admin/premium-requests"
		},
		{
			id: "users",
			label: "User Management",
			icon: Users,
			href: "/admin/users"
		},
		{
			id: "analytics",
			label: "Analytics",
			icon: BarChart3,
			href: "/admin/analytics"
		},
		{
			id: "settings",
			label: "Settings",
			icon: Settings,
			href: "/admin/settings"
		}
	];
</script>

<div class="admin-layout">
	<aside class="admin-sidebar">
		<div class="sidebar-header">
			<div class="admin-logo">
				<Crown size={32} />
				<h2>Admin Panel</h2>
			</div>
		</div>
		<nav class="sidebar-nav">
			{#each navigationItems as item (item.id)}
				<a
					href={item.href}
					class="nav-item"
					class:active={currentPage === item.id}
				>
					{item.label}
				</a>
			{/each}
		</nav>

		<div class="sidebar-footer">
			<div class="admin-profile">
				<img
					src={userInfo.profilePicture}
					alt={userInfo.nickname}
					class="admin-avatar"
				/>
				<div class="admin-info">
					<div class="admin-name">{userInfo.nickname}</div>
					<div class="admin-role">Administrator</div>
				</div>
			</div>
			<button
				type="button"
				class="logout-btn"
				onclick={handleLogout}
			>
				<LogOut size={16} />
				Logout
			</button>
		</div>
	</aside>
	<main class="admin-main">
		{@render children()}
	</main>
</div>

<style>
	.admin-layout {
		display: grid;
		grid-template-columns: 280px 1fr;
		min-height: 100vh;
		background-color: var(--primary-color);
	}

	.admin-sidebar {
		background-color: var(--secondary-color);
		border-right: 1px solid var(--tertiary-color);
		display: flex;
		flex-direction: column;
		overflow-y: auto;
	}

	.sidebar-header {
		padding: 24px;
		border-bottom: 1px solid var(--tertiary-color);
	}

	.admin-logo {
		display: flex;
		align-items: center;
		gap: 12px;
		color: var(--contrast-color);
	}

	.admin-logo h2 {
		font-size: 1.25rem;
		font-weight: 700;
		margin: 0;
	}

	.sidebar-nav {
		flex: 1;
		padding: 16px 0;
	}

	.nav-item {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px 24px;
		color: var(--tertiary-color);
		text-decoration: none;
		font-weight: 500;
		transition: all 0.2s;
		border-left: 3px solid transparent;
	}

	.nav-item:hover {
		background-color: var(--primary-color);
		color: var(--contrast-color);
	}

	.nav-item.active {
		background-color: var(--primary-color);
		color: var(--blue);
		border-left-color: var(--blue);
	}

	.sidebar-footer {
		padding: 24px;
		border-top: 1px solid var(--tertiary-color);
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.admin-profile {
		display: flex;
		align-items: center;
		gap: 12px;
	}

	.admin-avatar {
		width: 48px;
		height: 48px;
		border-radius: 50%;
		object-fit: cover;
	}

	.admin-info {
		flex: 1;
	}

	.admin-name {
		font-weight: 600;
		color: var(--contrast-color);
		font-size: 0.875rem;
	}

	.admin-role {
		font-size: 0.75rem;
		color: var(--tertiary-color);
	}

	.logout-btn {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 8px 16px;
		background: transparent;
		border: 1px solid var(--red);
		border-radius: 8px;
		color: var(--red);
		font-size: 0.875rem;
		font-weight: 500;
		cursor: pointer;
		transition: all 0.2s;
		justify-content: center;
	}

	.logout-btn:hover {
		background-color: var(--red);
		color: white;
	}

	.admin-main {
		overflow-y: auto;
		background-color: var(--primary-color);
	}

	@media (max-width: 768px) {
		.admin-layout {
			grid-template-columns: 1fr;
			grid-template-rows: auto 1fr;
		}

		.admin-sidebar {
			overflow-x: auto;
		}

		.sidebar-nav {
			display: flex;
			gap: 8px;
			padding: 16px 24px;
		}

		.nav-item {
			white-space: nowrap;
		}

		.sidebar-footer {
			padding: 16px 24px;
			flex-direction: row;
			align-items: center;
		}
	}
</style>
