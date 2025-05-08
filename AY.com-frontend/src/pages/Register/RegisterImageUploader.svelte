<script lang="ts">
    let {onFileSelected, uploadType, originalFile, originalFileType} = $props();

    let input: HTMLInputElement;
    let imageURL: string | null = $state(null);

    let imageBytes: number[] | null = $state(null);
    let imageType: string | null = $state(null);

    if(originalFile != null && originalFileType != null) {
        const blob = new Blob([new Uint8Array(originalFile)], {"type": originalFileType});
        imageURL = URL.createObjectURL(blob);
        imageType = originalFileType;
        imageBytes = originalFile;
    }

    const handleImage = async (e: Event) => {
        if(e.target === null) {
            imageURL = null;
            return;
        }

        const target = e.target as HTMLInputElement;
        const targetFile = target.files?.[0];

        if (!targetFile) {
            imageURL = null;
            imageType = null;
            return;
        }

        imageURL = URL.createObjectURL(targetFile as Blob);

        const arrayFile = await targetFile.arrayBuffer() as ArrayBuffer;

        imageBytes = Array.from(new Uint8Array(arrayFile));
        imageType = targetFile.type as string || "application/octet-stream";
        onFileSelected(imageBytes, imageType);
    };
</script>

<div class="register-image-uploader">
    <div class:profile-register-preview={uploadType === "profile"} class:banner-register-preview={uploadType === "banner"}>
        <img src={imageURL} alt="">
    </div>
    <div>
        <input
            type="file"
            accept=".jpg, .jpeg, .png"
            bind:this={input}
            onchange={handleImage}
            class="file-input"
        >
        <button
            type="button"
            onclick={() => {input.click();}}
            class="upload-button"
        >Upload {uploadType}</button>
    </div>
</div>