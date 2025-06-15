<script lang="ts">
  	import { Image, Plus, X } from "@lucide/svelte";
	import { ArrowLeft } from "lucide-svelte";
  import { getAccessToken } from "../../../lib/Middleware";
  import type { CommunityCategory } from "../../../lib/interface";
  import { onMount } from "svelte";
  import { navigate } from "svelte-routing";

	const {back} = $props();

	let communityName: string = $state("");
	let communityDescription: string = $state("");

	let communityPictureURL: string | null = $state(null);
    let communityPictureBytes: number[] | null = $state(null);
    let communityPictureType: string | null = $state(null);

	let communityBannerURL: string | null = $state(null);
    let communityBannerBytes: number[] | null = $state(null);
    let communityBannerType: string | null = $state(null);

	let allCategories: CommunityCategory[] = $state([]);
	let selectedCategories: CommunityCategory[] = $state([]);

	let rules: string[] = $state([]);

	const addCategory = (categoryId: string) => {
		const id = parseInt(categoryId);
		const category = allCategories.find(c => c.categoryId === id);

		if(category && !selectedCategories.some(c => c.categoryId === id)) {
			selectedCategories = [...selectedCategories, category];
		}
	};

	const removeCategory = (id: number) => {
		selectedCategories = selectedCategories.filter(c => c.categoryId !== id);
	};

	const addRule = () => {
		rules = [...rules, ""];
	};

	const removeRule = (index: number) => {
		rules = rules.filter((_, i) => i !== index);
	};

	const updateRule = (rule: string, index: number) => {
		rules[index] = rule;
	};

    const handleCommunityIcon = async (e: Event) => {
        if(e.target === null) {
            communityPictureBytes = null;
            return;
        }

        const target = e.target as HTMLInputElement;
        const targetFile = target.files?.[0];

        if (!targetFile) {
            communityPictureURL = null;
            communityPictureBytes = null;
            communityPictureType = null;
            return;
        }

        communityPictureURL = URL.createObjectURL(targetFile as Blob);

        const arrayFile = await targetFile.arrayBuffer() as ArrayBuffer;

        communityPictureBytes = Array.from(new Uint8Array(arrayFile));
        communityPictureType = targetFile.type as string || "application/octet-stream";
    };

	const handleCommunityBanner = async (e: Event) => {
        if(e.target === null) {
            communityBannerBytes = null;
            return;
        }

        const target = e.target as HTMLInputElement;
        const targetFile = target.files?.[0];

        if (!targetFile) {
            communityBannerURL = null;
            communityBannerBytes = null;
            communityBannerType = null;
            return;
        }

        communityBannerURL = URL.createObjectURL(targetFile as Blob);

        const arrayFile = await targetFile.arrayBuffer() as ArrayBuffer;

        communityBannerBytes = Array.from(new Uint8Array(arrayFile));
        communityBannerType = targetFile.type as string || "application/octet-stream";
    };

	const getCategories = async () => {
        const token = await getAccessToken();
        const resp = await fetch("http://localhost:7900/api/community/get-community-categories", {
            method: "GET",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
        });

        if(resp.ok){
            const data = await resp.json();
            allCategories = data.data.categories;
        }
    };

	const handleSubmit = async (e: SubmitEvent) => {
		e.preventDefault();

		const token = await getAccessToken();
        await fetch("http://localhost:7900/api/community/create-community", {
            method: "POST",
            headers: {
                "Content-type": "application/json",
                "Authorization": `Bearer ${token}`,
            },
            credentials: "include",
			body: JSON.stringify({
				communityName: communityName,
				description: communityDescription,
				icon: communityPictureBytes,
				iconType: communityPictureType,
				category: selectedCategories.map(c => c.categoryName),
				banner: communityBannerBytes,
				bannerType: communityBannerType,
				rules: rules,
			})
        });

		navigate("/communities");
	};

	onMount(async () => {
		await getCategories();
	});
</script>

<main class="create-community-page">
    <header class="header">
        <div class="header-content">
          <header class="main-header">
            <div class="header-content">
                <button type="button" class="tweet-back" onclick={() => back()}>
                    <ArrowLeft />
                    <h1>Create Community</h1>
                </button>
            </div>
        </header>
    </header>
    <div class="create-community-container">
		<div class="create-community-header">
			<h2>Create a new community</h2>
		</div>

		<form class="create-community-form" onsubmit={(e: SubmitEvent) => {
			handleSubmit(e);
		}}>
			<div class="create-community-form-group">
				<label for="name" class="create-community-label required">Community name</label>
				<input
					id="name"
					type="text"
					class="create-community-input"
					placeholder="Enter community name"
					bind:value={communityName}
					required
				/>
			</div>

			<div class="create-community-form-group">
				<label for="description" class="create-community-label required">Description</label>
				<textarea
					id="description"
					class="create-community-textarea"
					placeholder="Describe what your community is about..."
					rows="4"
					bind:value={communityDescription}
					required
				></textarea>
			</div>

			<div class="create-community-icon-container">
				{#if communityPictureURL}
					<img src={communityPictureURL} alt="" class="create-community-icon-preview" />
				{:else}
					<div class="create-community-icon-placeholder">
						<Image />
					</div>
				{/if}
				<label for="create-community-icon-input" class="create-community-icon-upload-btn required">
					{communityPictureURL ? "Change photo" : "Add photo"}
				</label>
				<input
					type="file"
					id="create-community-icon-input"
					accept="image/*"
					onchange={handleCommunityIcon}
					class="file-input"
					required
				/>
			</div>

			<div class="create-community-banner-container">
				{#if communityBannerURL}
					<img src={communityBannerURL} alt="" class="create-community-banner-preview" />
				{:else}
					<div class="create-community-banner-placeholder">
						<Image />
					</div>
				{/if}
				<label for="create-community-banner-input" class="create-community-banner-upload-btn required">
					{communityBannerURL ? "Change photo" : "Add photo"}
				</label>
				<input
					type="file"
					id="create-community-banner-input"
					accept="image/*"
					onchange={handleCommunityBanner}
					class="file-input"
					required
				/>
			</div>

			<div class="create-community-form-group">
				<label for="categories-select" class="create-community-label required">Categories</label>
				<select id="categories-select" class="create-community-select" onchange={(e: Event) => {
					addCategory((e.target as HTMLSelectElement).value);
				}} required>
					<option value="" selected disabled>Select categories</option>
					{#each allCategories as category (category)}
						<option value={category.categoryId}>{category.categoryName}</option>
					{/each}
				</select>
				{#if selectedCategories.length > 0}
					<div class="selected-category-container">
						{#each selectedCategories as category (category)}
							<span class="selected-category">
								{category.categoryName}
								<button
									type="button"
									class="selected-category-btn"
									onclick={(e: MouseEvent) => {
										e.stopPropagation();
										removeCategory(category.categoryId);
									}}
								>
								<X />
								</button>
							</span>
						{/each}
					</div>
				{/if}
			</div>

			<div class="create-community-form-group">
				<label for="rules" class="create-community-label required">Community rules</label>
				<div class="rule-container">
					{#each rules as rule, index (index)}
						<div class="rule">
							<input
								type="text"
								class="create-community-input"
								placeholder="Rule {index + 1}"
								bind:value={rules[index]}
								oninput={(e: Event) => {
									updateRule((e.target as HTMLInputElement).value, index);
								}}
								aria-label={rule}
								required
							/>
							{#if rules.length > 1}
								<button
									type="button"
									class="rule-btn"
									onclick={() => removeRule(index)}
								>
									<X />
								</button>
							{/if}
						</div>
					{/each}
					<button
						type="button"
						class="add-rule-btn"
						onclick={(e: MouseEvent) => {
							e.stopPropagation();
							addRule();
						}}
					>
						<Plus />
						Add rule
					</button>
				</div>
			</div>

			<div class="create-community-btn-container">
				<button type="submit" class="create-community-btn">
					Submit for Review
				</button>
			</div>
		</form>
  </div>
</main>