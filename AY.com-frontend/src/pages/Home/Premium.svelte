<script lang="ts">
	import { Image, Shield, CheckCircle } from "@lucide/svelte";
	import { ArrowLeft } from "lucide-svelte";
	import { getAccessToken } from "../../lib/Middleware";
	import { onMount } from "svelte";

	const {back} = $props();

	let identityCardNumber: string = $state("");
	let verificationReason: string = $state("");

	let facePhotoURL: string | null = $state(null);
	let facePhotoBytes: number[] | null = $state(null);
	let facePhotoType: string | null = $state(null);

	let isSubmitting: boolean = $state(false);
	let isPremium: boolean = $state(false);
	let pendingVerification: boolean = $state(false);

	const handleFacePhoto = async (e: Event) => {
		if(e.target === null) {
			facePhotoBytes = null;
			return;
		}

		const target = e.target as HTMLInputElement;
		const targetFile = target.files?.[0];

		if (!targetFile) {
			facePhotoURL = null;
			facePhotoBytes = null;
			facePhotoType = null;
			return;
		}

		facePhotoURL = URL.createObjectURL(targetFile as Blob);

		const arrayFile = await targetFile.arrayBuffer() as ArrayBuffer;

		facePhotoBytes = Array.from(new Uint8Array(arrayFile));
		facePhotoType = targetFile.type as string || "application/octet-stream";
	};
	const checkPremiumStatus = async () => {
		const token = await getAccessToken();
		const resp = await fetch("http://localhost:7900/api/user/premium-status", {
			method: "GET",
			headers: {
				"Content-type": "application/json",
				"Authorization": `Bearer ${token}`,
			},
			credentials: "include",
		});

		if(resp.ok){
			const data = await resp.json();
			isPremium = data.isPremium;
			pendingVerification = data.pendingVerification;
		}
	};
	const handleSubmit = async (e: SubmitEvent) => {
		e.preventDefault();
		isSubmitting = true;

		const token = await getAccessToken();
		const resp = await fetch("http://localhost:7900/api/user/request-premium", {
			method: "POST",
			headers: {
				"Content-type": "application/json",
				"Authorization": `Bearer ${token}`,
			},
			credentials: "include",
			body: JSON.stringify({
				identityCardNumber: identityCardNumber,
				verificationReason: verificationReason,
				facePhoto: facePhotoBytes,
				facePhotoType: facePhotoType,
			})
		});

		if(resp.ok) {
			pendingVerification = true;
			identityCardNumber = "";
			verificationReason = "";
			facePhotoURL = null;
			facePhotoBytes = null;
			facePhotoType = null;
		}

		isSubmitting = false;
	};

	onMount(async () => {
		await checkPremiumStatus();
	});
</script>

<main class="premium-page">
	<header class="header">
		<div class="header-content">
			<header class="main-header">
				<div class="header-content">
					<button type="button" class="tweet-back" onclick={() => back()}>
						<ArrowLeft />
						<h1>Premium</h1>
					</button>
				</div>
			</header>
		</div>
	</header>

	<div class="premium-container">
		{#if isPremium}
			<div class="premium-success-container">
				<div class="premium-success-icon">
					<CheckCircle />
				</div>
				<h2>You're a Premium Member!</h2>
				<p>Congratulations! You now have a verified blue checkmark next to your name for increased recognition and credibility.</p>
				<div class="premium-benefits">
					<div class="benefit-item">
						<Shield />
						<span>Verified blue checkmark</span>
					</div>
					<div class="benefit-item">
						<CheckCircle />
						<span>Increased credibility</span>
					</div>
					<div class="benefit-item">
						<Image />
						<span>Enhanced profile visibility</span>
					</div>
				</div>
			</div>
		{:else if pendingVerification}
			<div class="premium-pending-container">
				<div class="premium-pending-icon">
					<Shield />
				</div>
				<h2>Verification Under Review</h2>
				<p>Your premium verification request has been submitted successfully. Our admin team is currently reviewing your application.</p>
				<p>You will be notified once the verification process is complete. This usually takes 1-3 business days.</p>
				<div class="pending-status">
					<div class="pending-indicator"></div>
					<span>Pending Admin Review</span>
				</div>
			</div>
		{:else}
			<div class="premium-header">
				<div class="premium-hero">
					<div class="premium-checkmark">
						<CheckCircle />
					</div>
					<h2>Get Your Blue Checkmark</h2>
					<p>Join AY.com Premium and get verified with a blue checkmark for increased recognition and credibility.</p>
				</div>

				<div class="premium-benefits-section">
					<h3>Premium Benefits</h3>
					<div class="benefits-grid">
						<div class="benefit-card">
							<CheckCircle />
							<h4>Verified Blue Checkmark</h4>
							<p>Get a distinctive blue checkmark next to your name that shows you're verified.</p>
						</div>
						<div class="benefit-card">
							<Shield />
							<h4>Enhanced Credibility</h4>
							<p>Build trust with your audience through verified status and increased visibility.</p>
						</div>
						<div class="benefit-card">
							<Image />
							<h4>Profile Recognition</h4>
							<p>Stand out from the crowd with your verified premium status.</p>
						</div>
					</div>
				</div>
			</div>

			<form class="premium-form" onsubmit={(e: SubmitEvent) => {
				handleSubmit(e);
			}}>
				<div class="premium-form-section">
					<h3>Verification Requirements</h3>
					<p>To ensure authenticity, we need to verify your identity. All information is encrypted and stored securely.</p>
				</div>

				<div class="premium-form-group">
					<label for="identity-card" class="premium-label required">National Identity Card Number</label>
					<input
						id="identity-card"
						type="text"
						class="premium-input"
						placeholder="Enter your national identity card number"
						bind:value={identityCardNumber}
						required
					/>
					<div class="security-notice">
						<Shield />
						<span>Your identity information is encrypted and stored securely</span>
					</div>
				</div>

				<div class="premium-form-group">
					<label for="verification-reason" class="premium-label required">Reason for Verification</label>
					<textarea
						id="verification-reason"
						class="premium-textarea"
						placeholder="Please explain why you want to be verified (e.g., public figure, business account, content creator, etc.)"
						rows="4"
						bind:value={verificationReason}
						required
					></textarea>
				</div>

				<div class="premium-form-group">
					<p class="premium-label required">Face Verification Photo</p>
					<div class="face-photo-container">
						{#if facePhotoURL}
							<img src={facePhotoURL} alt="Face verification" class="face-photo-preview" />
						{:else}
							<div class="face-photo-placeholder">
								<Image />
								<span>Upload a clear photo of your face</span>
							</div>
						{/if}
						<label for="face-photo-input" class="face-photo-upload-btn required">
							{facePhotoURL ? "Change photo" : "Upload photo"}
						</label>
						<input
							type="file"
							id="face-photo-input"
							accept="image/*"
							onchange={handleFacePhoto}
							class="file-input"
							required
						/>
					</div>
					<div class="photo-guidelines">
						<h4>Photo Guidelines:</h4>
						<ul>
							<li>Clear, well-lit photo of your face</li>
							<li>Face should be clearly visible and unobstructed</li>
							<li>No filters or heavy editing</li>
							<li>Professional or casual photo acceptable</li>
						</ul>
					</div>
				</div>

				<div class="premium-form-group">
					<div class="verification-notice">
						<h4>Verification Process</h4>
						<p>Once submitted, our admin team will review your application within 1-3 business days. You will be notified of the decision via your account notifications.</p>
					</div>
				</div>

				<div class="premium-btn-container">
					<button type="submit" class="premium-submit-btn" disabled={isSubmitting}>
						{isSubmitting ? "Submitting..." : "Submit for Verification"}
					</button>
				</div>
			</form>
		{/if}
	</div>
</main>

<style>
	.premium-page {
		width: 100%;
		height: 100vh;
		overflow-y: auto;
	}

	.premium-container {
		padding: 20px;
		max-width: 600px;
		margin: 0 auto;
	}

	.premium-header {
		margin-bottom: 32px;
	}

	.premium-hero {
		text-align: center;
		margin-bottom: 32px;
		padding: 32px;
		background-color: var(--secondary-color);
		border-radius: 16px;
	}

	.premium-checkmark {
		display: flex;
		justify-content: center;
		margin-bottom: 16px;
	}

	.premium-checkmark :global(svg) {
		width: 64px;
		height: 64px;
		color: var(--blue);
	}

	.premium-hero h2 {
		font-size: 32px;
		font-weight: 700;
		margin: 0 0 16px 0;
		color: var(--contrast-color);
	}

	.premium-hero p {
		font-size: 18px;
		color: var(--tertiary-color);
		margin: 0;
		line-height: 1.5;
	}

	.premium-benefits-section h3 {
		font-size: 24px;
		font-weight: 700;
		margin-bottom: 20px;
		color: var(--contrast-color);
	}

	.benefits-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
		gap: 20px;
		margin-bottom: 32px;
	}

	.benefit-card {
		padding: 24px;
		background-color: var(--secondary-color);
		border-radius: 12px;
		text-align: center;
	}

	.benefit-card :global(svg) {
		width: 48px;
		height: 48px;
		color: var(--blue);
		margin-bottom: 16px;
	}

	.benefit-card h4 {
		font-size: 18px;
		font-weight: 600;
		margin: 0 0 12px 0;
		color: var(--contrast-color);
	}

	.benefit-card p {
		font-size: 14px;
		color: var(--tertiary-color);
		margin: 0;
		line-height: 1.4;
	}

	.premium-form {
		background-color: var(--secondary-color);
		padding: 24px;
		border-radius: 16px;
	}

	.premium-form-section {
		margin-bottom: 24px;
		text-align: center;
	}

	.premium-form-section h3 {
		font-size: 20px;
		font-weight: 700;
		margin-bottom: 8px;
		color: var(--contrast-color);
	}

	.premium-form-section p {
		color: var(--tertiary-color);
		margin: 0;
	}

	.premium-form-group {
		margin-bottom: 24px;
	}

	.premium-label {
		display: block;
		font-weight: 600;
		margin-bottom: 8px;
		color: var(--contrast-color);
		font-size: 16px;
	}

	.required::after {
		content: " *";
		color: var(--red);
	}

	.premium-input {
		width: 100%;
		padding: 12px 16px;
		border: 2px solid var(--tertiary-color);
		border-radius: 8px;
		font-size: 16px;
		background-color: var(--primary-color);
		color: var(--contrast-color);
		transition: border-color 0.2s;
		box-sizing: border-box;
	}

	.premium-input:focus {
		outline: none;
		border-color: var(--blue);
	}

	.premium-textarea {
		width: 100%;
		padding: 12px 16px;
		border: 2px solid var(--tertiary-color);
		border-radius: 8px;
		font-size: 16px;
		background-color: var(--primary-color);
		color: var(--contrast-color);
		resize: vertical;
		min-height: 100px;
		font-family: inherit;
		transition: border-color 0.2s;
		box-sizing: border-box;
	}

	.premium-textarea:focus {
		outline: none;
		border-color: var(--blue);
	}

	.security-notice {
		display: flex;
		align-items: center;
		gap: 8px;
		margin-top: 8px;
		color: var(--tertiary-color);
		font-size: 14px;
	}

	.security-notice :global(svg) {
		width: 16px;
		height: 16px;
		color: var(--blue);
	}

	.face-photo-container {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 16px;
	}

	.face-photo-preview {
		width: 200px;
		height: 200px;
		object-fit: cover;
		border-radius: 12px;
		border: 2px solid var(--tertiary-color);
	}

	.face-photo-placeholder {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		width: 200px;
		height: 200px;
		border: 2px dashed var(--tertiary-color);
		border-radius: 12px;
		color: var(--tertiary-color);
		text-align: center;
		gap: 8px;
	}

	.face-photo-placeholder :global(svg) {
		width: 48px;
		height: 48px;
	}

	.face-photo-upload-btn {
		padding: 12px 24px;
		background-color: var(--blue);
		color: white;
		border: none;
		border-radius: 8px;
		font-weight: 600;
		cursor: pointer;
		transition: background-color 0.2s;
	}

	.face-photo-upload-btn:hover {
		background-color: var(--blue-hover);
	}

	.photo-guidelines {
		margin-top: 16px;
		padding: 16px;
		background-color: var(--primary-color);
		border-radius: 8px;
		border: 1px solid var(--tertiary-color);
	}

	.photo-guidelines h4 {
		margin: 0 0 12px 0;
		font-size: 16px;
		color: var(--contrast-color);
	}

	.photo-guidelines ul {
		margin: 0;
		padding-left: 20px;
		color: var(--tertiary-color);
	}

	.photo-guidelines li {
		margin-bottom: 4px;
		font-size: 14px;
	}

	.verification-notice {
		padding: 20px;
		background-color: var(--primary-color);
		border-radius: 8px;
		border: 1px solid var(--tertiary-color);
	}

	.verification-notice h4 {
		margin: 0 0 12px 0;
		font-size: 16px;
		color: var(--contrast-color);
	}

	.verification-notice p {
		margin: 0;
		color: var(--tertiary-color);
		font-size: 14px;
		line-height: 1.5;
	}

	.premium-btn-container {
		text-align: center;
	}

	.premium-submit-btn {
		padding: 16px 32px;
		background-color: var(--blue);
		color: white;
		border: none;
		border-radius: 50px;
		font-size: 18px;
		font-weight: 700;
		cursor: pointer;
		transition: background-color 0.2s;
		min-width: 200px;
	}

	.premium-submit-btn:hover:not(:disabled) {
		background-color: var(--blue-hover);
	}

	.premium-submit-btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.premium-success-container {
		text-align: center;
		padding: 48px 32px;
	}

	.premium-success-icon {
		display: flex;
		justify-content: center;
		margin-bottom: 24px;
	}

	.premium-success-icon :global(svg) {
		width: 80px;
		height: 80px;
		color: var(--blue);
	}

	.premium-success-container h2 {
		font-size: 32px;
		font-weight: 700;
		margin: 0 0 16px 0;
		color: var(--contrast-color);
	}

	.premium-success-container p {
		font-size: 18px;
		color: var(--tertiary-color);
		margin: 0 0 32px 0;
		line-height: 1.5;
	}

	.premium-benefits {
		display: flex;
		flex-direction: column;
		gap: 16px;
		max-width: 400px;
		margin: 0 auto;
	}

	.benefit-item {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 16px;
		background-color: var(--secondary-color);
		border-radius: 8px;
	}

	.benefit-item :global(svg) {
		width: 24px;
		height: 24px;
		color: var(--blue);
	}

	.benefit-item span {
		font-size: 16px;
		font-weight: 500;
		color: var(--contrast-color);
	}

	.premium-pending-container {
		text-align: center;
		padding: 48px 32px;
	}

	.premium-pending-icon {
		display: flex;
		justify-content: center;
		margin-bottom: 24px;
	}

	.premium-pending-icon :global(svg) {
		width: 80px;
		height: 80px;
		color: #ffa500;
	}

	.premium-pending-container h2 {
		font-size: 32px;
		font-weight: 700;
		margin: 0 0 16px 0;
		color: var(--contrast-color);
	}

	.premium-pending-container p {
		font-size: 16px;
		color: var(--tertiary-color);
		margin: 0 0 16px 0;
		line-height: 1.5;
	}

	.pending-status {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 12px;
		margin-top: 32px;
		padding: 16px;
		background-color: var(--secondary-color);
		border-radius: 8px;
	}

	.pending-indicator {
		width: 12px;
		height: 12px;
		background-color: #ffa500;
		border-radius: 50%;
		animation: pulse 2s infinite;
	}

	.pending-status span {
		font-weight: 600;
		color: var(--contrast-color);
	}

	@keyframes pulse {
		0%, 100% {
			opacity: 1;
		}
		50% {
			opacity: 0.5;
		}
	}
</style>