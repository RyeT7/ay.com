<script lang="ts">
	import { onMount } from "svelte";
	import { Check, X, Eye, Clock, CheckCircle, XCircle } from "lucide-svelte";
	import { getAccessToken } from "../../lib/Middleware";
	import type { PremiumRequest } from "../../lib/adminInterface";

	let premiumRequests: PremiumRequest[] = $state([]);
	let isLoading: boolean = $state(true);
	let selectedTab: "pending" | "approved" | "rejected" = $state("pending");
	let selectedRequest: PremiumRequest | null = $state(null);
	let showRequestModal: boolean = $state(false);
	let processingRequest: string | null = $state(null);

    const fetchPremiumRequests = async () => {
		const token = await getAccessToken();
		const response = await fetch("http://localhost:7900/api/user/premium-requests", {
			method: "GET",
			headers: {
				"Content-Type": "application/json",
				"Authorization": `Bearer ${token}`
			},
			credentials: "include"
		});		if (response.ok) {
			const data = await response.json();
			premiumRequests = data.requests || [];
		}
	};

    const handleRequestAction = async (requestId: string, action: "approve" | "reject") => {
		processingRequest = requestId;
		const token = await getAccessToken();
		const endpoint = action === "approve" ? "approve-premium" : "reject-premium";
		const response = await fetch(`http://localhost:7900/api/user/${endpoint}`, {
			method: "POST",
			headers: {
				"Content-Type": "application/json",
				"Authorization": `Bearer ${token}`
			},
			body: JSON.stringify({ requestId }),
			credentials: "include"
		});

        if (response.ok) {
			premiumRequests = premiumRequests.map(request =>
				request.requestId === requestId
					? { ...request, status: action === "approve" ? "approved" : "rejected" }
					: request
			);
			if (showRequestModal) {
				showRequestModal = false;
				selectedRequest = null;
			}
		}
        processingRequest = null;
	};

	const openRequestModal = (request: PremiumRequest) => {
		selectedRequest = request;
		showRequestModal = true;
	};

	const closeRequestModal = () => {
		showRequestModal = false;
		selectedRequest = null;
	};

	const filteredRequests = $derived.by(() => {
		return premiumRequests.filter(request => request.status === selectedTab);
	});

	onMount(async () => {
		isLoading = true;
		await Promise.all([fetchPremiumRequests()]);
		isLoading = false;
	});
</script>

<svelte:head>
	<title>Admin - Premium Requests | AY.com</title>
</svelte:head>

<main class="admin-container">
	<div class="admin-tabs">
		<button
			type="button"
			class="admin-tab"
			class:active={selectedTab === "pending"}
			onclick={() => selectedTab = "pending"}
		>
			<Clock size={20} />
			Pending
		</button>
		<button
			type="button"
			class="admin-tab"
			class:active={selectedTab === "approved"}
			onclick={() => selectedTab = "approved"}
		>
			<CheckCircle size={20} />
			Approved
		</button>
		<button
			type="button"
			class="admin-tab"
			class:active={selectedTab === "rejected"}
			onclick={() => selectedTab = "rejected"}
		>
			<XCircle size={20} />
			Rejected
		</button>
	</div>

	<div class="requests-container">
		{#if isLoading}
			<div class="loading-container">
				<div class="loading-spinner"></div>
				<p>Loading premium requests...</p>
			</div>
		{:else if filteredRequests.length === 0}
			<div class="empty-state">
				<div class="empty-icon">
					{#if selectedTab === "pending"}
						<Clock size={48} />
					{:else if selectedTab === "approved"}
						<CheckCircle size={48} />
					{:else}
						<XCircle size={48} />
					{/if}
				</div>
				<h3>No {selectedTab} requests</h3>
				<p>There are currently no {selectedTab} premium requests to display.</p>
			</div>
		{:else}
			<div class="requests-grid">
				{#each filteredRequests as request (request.requestId)}
					<div class="request-card">
						<div class="request-header">							<div class="user-info">								<img
									src={request.userProfilePicture || "/default.jpg"}
									alt={request.userName}
									class="user-avatar"
								/>
								<div class="user-details">
									<div class="user-nickname">{request.userName}</div>
									<div class="user-username">@{request.userUsername}</div>
								</div>
							</div>
							<div class="request-status status-{request.status}">
								{#if request.status === "pending"}
									<Clock size={16} />
								{:else if request.status === "approved"}
									<CheckCircle size={16} />
								{:else}
									<XCircle size={16} />
								{/if}
								{request.status.charAt(0).toUpperCase() + request.status.slice(1)}
							</div>
						</div>						<div class="request-content">
							<div class="request-field">
								<span class="field-label">ID Number:</span>
								<span>{request.decryptedNICN}</span>
							</div>
							<div class="request-field">
								<span class="field-label">Verification Reason:</span>
								<p class="reason-text">{request.reason}</p>
							</div>
							<div class="request-field">
								<span class="field-label">Request Date:</span>
								<span>{request.createdAt}</span>
							</div>
						</div><div class="request-actions">
							<button
								type="button"
								class="action-btn view-btn"
								onclick={() => openRequestModal(request)}
							>
								<Eye size={16} />
								View Details
							</button>

							{#if request.status === "pending"}
								<button
									type="button"
									class="action-btn approve-btn"
									onclick={() => handleRequestAction(request.requestId, "approve")}
									disabled={processingRequest === request.requestId}
								>
									{#if processingRequest === request.requestId}
										<div class="btn-spinner"></div>
									{:else}
										<Check size={16} />
									{/if}
									Approve
								</button>
								<button
									type="button"
									class="action-btn reject-btn"
									onclick={() => handleRequestAction(request.requestId, "reject")}
									disabled={processingRequest === request.requestId}
								>
									{#if processingRequest === request.requestId}
										<div class="btn-spinner"></div>
									{:else}
										<X size={16} />
									{/if}
									Reject
								</button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</main>

<!-- Request Details Modal -->
{#if showRequestModal && selectedRequest}
	<div
		class="modal-overlay"
		onclick={closeRequestModal}
		onkeydown={(e) => e.key === "Escape" && closeRequestModal()}
		role="button"
		tabindex="0"
	>
		<div
			class="modal-content"
			onclick={(e) => e.stopPropagation()}
			onkeydown={(e) => e.stopPropagation()}
			role="dialog"
			tabindex="0"
		>
			<div class="modal-header">
				<h2>Premium Request Details</h2>
				<button type="button" class="modal-close-btn" onclick={closeRequestModal}>
					<X size={24} />
				</button>
			</div>

			<div class="modal-body">				<div class="modal-user-info">
					<img
						src={selectedRequest.userProfilePicture || "/default.jpg"}
						alt={selectedRequest.userName}
						class="modal-user-avatar"
					/>
					<div class="modal-user-details">
						<h3>{selectedRequest.userName}</h3>
						<p>@{selectedRequest.userUsername}</p>
						<div class="request-status status-{selectedRequest.status}">
							{#if selectedRequest.status === "pending"}
								<Clock size={16} />
							{:else if selectedRequest.status === "approved"}
								<CheckCircle size={16} />
							{:else}
								<XCircle size={16} />
							{/if}
							{selectedRequest.status.charAt(0).toUpperCase() + selectedRequest.status.slice(1)}
						</div>
					</div>
				</div>

				<div class="modal-request-details">
					<div class="modal-field">
						<span class="field-label">Identity Card Number:</span>
						<span>{selectedRequest.decryptedNICN}</span>
					</div>

					<div class="modal-field">
						<span class="field-label">Verification Reason:</span>
						<p>{selectedRequest.reason}</p>
					</div>

					<div class="modal-field">
						<span class="field-label">Request Date:</span>
						<span>{selectedRequest.createdAt}</span>
					</div>

					<div class="modal-field">
						<span class="field-label">Updated Date:</span>
						<span>{selectedRequest.updatedAt}</span>
					</div>
							<div class="modal-field">
						<span class="field-label">Face Photo:</span>
						<div class="face-photo-container">
							<img
								src={selectedRequest.faceVerificationPicURL}
								alt="User verification document"
								class="face-photo"
							/>
						</div>
					</div>
				</div>
			</div>			{#if selectedRequest.status === "pending"}
				<div class="modal-actions">
					<button
						type="button"
						class="action-btn approve-btn"
						onclick={() => selectedRequest && handleRequestAction(selectedRequest.requestId, "approve")}
						disabled={selectedRequest && processingRequest === selectedRequest.requestId}
					>
						{#if selectedRequest && processingRequest === selectedRequest.requestId}
							<div class="btn-spinner"></div>
						{:else}
							<Check size={16} />
						{/if}
						Approve Request
					</button>
					<button
						type="button"
						class="action-btn reject-btn"
						onclick={() => selectedRequest && handleRequestAction(selectedRequest.requestId, "reject")}
						disabled={selectedRequest && processingRequest === selectedRequest.requestId}
					>
						{#if selectedRequest && processingRequest === selectedRequest.requestId}
							<div class="btn-spinner"></div>
						{:else}
							<X size={16} />
						{/if}
						Reject Request
					</button>
				</div>
			{/if}
		</div>
	</div>
{/if}

<style>
	.admin-container {
		padding: 24px;
		max-width: 1200px;
		margin: 0 auto;
		background-color: var(--primary-color);
		color: var(--contrast-color);
		min-height: 100vh;
	}

	.admin-header {
		margin-bottom: 32px;
	}

	.admin-stats {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: 16px;
		margin-bottom: 24px;
	}

	.stat-card {
		background-color: var(--secondary-color);
		border: 1px solid var(--tertiary-color);
		border-radius: 12px;
		padding: 20px;
		display: flex;
		align-items: center;
		gap: 16px;
		transition: all 0.2s;
	}

	.stat-card:hover {
		background-color: var(--tertiary-color);
		transform: translateY(-2px);
	}

	.stat-icon {
		width: 48px;
		height: 48px;
		border-radius: 12px;
		display: flex;
		align-items: center;
		justify-content: center;
		background-color: var(--blue);
		color: white;
	}

	.stat-icon.approved {
		background-color: #00ba7c;
	}

	.stat-icon.rejected {
		background-color: var(--red);
	}

	.stat-icon.premium {
		background-color: #ffd700;
		color: var(--primary-color);
	}

	.stat-content {
		flex: 1;
	}

	.stat-number {
		font-size: 1.5rem;
		font-weight: 700;
		color: var(--contrast-color);
	}

	.stat-label {
		font-size: 0.875rem;
		color: var(--tertiary-color);
	}

	.admin-tabs {
		display: flex;
		gap: 8px;
		margin-bottom: 24px;
		border-bottom: 1px solid var(--secondary-color);
	}

	.admin-tab {
		background: transparent;
		border: none;
		padding: 12px 24px;
		border-radius: 8px 8px 0 0;
		cursor: pointer;
		font-size: 1rem;
		font-weight: 500;
		color: var(--tertiary-color);
		display: flex;
		align-items: center;
		gap: 8px;
		transition: all 0.2s;
	}

	.admin-tab:hover {
		background-color: var(--secondary-color);
		color: var(--contrast-color);
	}

	.admin-tab.active {
		background-color: var(--blue);
		color: white;
		border-bottom: 3px solid var(--blue);
	}

	.requests-container {
		min-height: 400px;
	}

	.loading-container {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 64px 0;
		color: var(--tertiary-color);
	}

	.loading-spinner {
		width: 32px;
		height: 32px;
		border: 3px solid var(--secondary-color);
		border-top: 3px solid var(--blue);
		border-radius: 50%;
		animation: spin 1s linear infinite;
		margin-bottom: 16px;
	}

	.empty-state {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		padding: 64px 0;
		text-align: center;
		color: var(--tertiary-color);
	}

	.empty-icon {
		margin-bottom: 16px;
		opacity: 0.5;
	}

	.empty-state h3 {
		font-size: 1.25rem;
		font-weight: 600;
		margin-bottom: 8px;
		color: var(--contrast-color);
	}

	.requests-grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(400px, 1fr));
		gap: 24px;
	}

	.request-card {
		background-color: var(--secondary-color);
		border: 1px solid var(--tertiary-color);
		border-radius: 12px;
		padding: 20px;
		transition: all 0.2s;
	}

	.request-card:hover {
		border-color: var(--blue);
		box-shadow: 0 4px 12px rgba(29, 155, 240, 0.1);
	}

	.request-header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		margin-bottom: 16px;
	}

	.user-info {
		display: flex;
		align-items: center;
		gap: 12px;
	}

	.user-avatar {
		width: 48px;
		height: 48px;
		border-radius: 50%;
		object-fit: cover;
	}

	.user-nickname {
		font-weight: 700;
		font-size: 1rem;
		color: var(--contrast-color);
	}

	.user-username {
		font-size: 0.875rem;
		color: var(--tertiary-color);
	}

	.request-status {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 6px 12px;
		border-radius: 20px;
		font-size: 0.75rem;
		font-weight: 600;
		text-transform: capitalize;
	}

	.request-status.status-pending {
		background-color: rgba(255, 193, 7, 0.1);
		color: #ffc107;
		border: 1px solid rgba(255, 193, 7, 0.3);
	}

	.request-status.status-approved {
		background-color: rgba(0, 186, 124, 0.1);
		color: #00ba7c;
		border: 1px solid rgba(0, 186, 124, 0.3);
	}

	.request-status.status-rejected {
		background-color: rgba(220, 53, 69, 0.1);
		color: #dc3545;
		border: 1px solid rgba(220, 53, 69, 0.3);
	}

	.request-content {
		margin-bottom: 20px;
	}
	.request-field {
		margin-bottom: 12px;
	}

	.request-field span {
		color: var(--contrast-color);
		font-size: 0.875rem;
	}

	.reason-text {
		color: var(--contrast-color);
		font-size: 0.875rem;
		line-height: 1.4;
		margin: 0;
	}

	.request-actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}

	.action-btn {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 8px 16px;
		border: none;
		border-radius: 8px;
		font-size: 0.875rem;
		font-weight: 600;
		cursor: pointer;
		transition: all 0.2s;
		flex: 1;
		justify-content: center;
		min-width: 100px;
	}

	.action-btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.view-btn {
		background-color: var(--tertiary-color);
		color: var(--contrast-color);
	}

	.view-btn:hover:not(:disabled) {
		background-color: var(--blue);
		color: white;
	}

	.approve-btn {
		background-color: #00ba7c;
		color: white;
	}

	.approve-btn:hover:not(:disabled) {
		background-color: #009f6b;
	}

	.reject-btn {
		background-color: var(--red);
		color: white;
	}

	.reject-btn:hover:not(:disabled) {
		background-color: #dc2626;
	}

	.btn-spinner {
		width: 16px;
		height: 16px;
		border: 2px solid transparent;
		border-top: 2px solid currentColor;
		border-radius: 50%;
		animation: spin 1s linear infinite;
	}

	/* Modal Styles */
	.modal-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background-color: rgba(0, 0, 0, 0.8);
		display: flex;
		align-items: center;
		justify-content: center;
		z-index: 1000;
		padding: 20px;
	}

	.modal-content {
		background-color: var(--primary-color);
		border: 1px solid var(--secondary-color);
		border-radius: 16px;
		width: 100%;
		max-width: 600px;
		max-height: 90vh;
		overflow-y: auto;
		box-shadow: 0 20px 40px rgba(0, 0, 0, 0.3);
	}

	.modal-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 24px;
		border-bottom: 1px solid var(--secondary-color);
	}

	.modal-header h2 {
		font-size: 1.5rem;
		font-weight: 700;
		margin: 0;
		color: var(--contrast-color);
	}

	.modal-close-btn {
		background: transparent;
		border: none;
		color: var(--tertiary-color);
		cursor: pointer;
		padding: 8px;
		border-radius: 50%;
		transition: all 0.2s;
	}

	.modal-close-btn:hover {
		background-color: var(--secondary-color);
		color: var(--contrast-color);
	}

	.modal-body {
		padding: 24px;
	}

	.modal-user-info {
		display: flex;
		align-items: center;
		gap: 16px;
		margin-bottom: 24px;
		padding: 16px;
		background-color: var(--secondary-color);
		border-radius: 12px;
	}

	.modal-user-avatar {
		width: 80px;
		height: 80px;
		border-radius: 50%;
		object-fit: cover;
	}

	.modal-user-details h3 {
		font-size: 1.25rem;
		font-weight: 700;
		margin: 0 0 4px 0;
		color: var(--contrast-color);
	}

	.modal-user-details p {
		font-size: 1rem;
		color: var(--tertiary-color);
		margin: 0 0 12px 0;
	}
	.modal-request-details {
		display: flex;
		flex-direction: column;
		gap: 20px;
	}

	.modal-field span,
	.modal-field p {
		color: var(--contrast-color);
		font-size: 1rem;
		line-height: 1.5;
		margin: 0;
	}

	.face-photo-container {
		margin-top: 8px;
	}

	.face-photo {
		width: 200px;
		height: 200px;
		object-fit: cover;
		border-radius: 12px;
		border: 2px solid var(--secondary-color);
	}

	.modal-actions {
		display: flex;
		gap: 12px;
		padding: 24px;
		border-top: 1px solid var(--secondary-color);
	}

	.modal-actions .action-btn {
		flex: 1;
		padding: 12px 24px;
		font-size: 1rem;
	}

	@keyframes spin {
		0% { transform: rotate(0deg); }
		100% { transform: rotate(360deg); }
	}

	@media (max-width: 768px) {
		.admin-container {
			padding: 16px;
		}

		.admin-stats {
			grid-template-columns: 1fr;
		}

		.requests-grid {
			grid-template-columns: 1fr;
		}

		.admin-tabs {
			flex-direction: column;
		}

		.request-actions {
			flex-direction: column;
		}

		.modal-actions {
			flex-direction: column;
		}
	}
</style>
