<script>
    let {height, width, borderRadius, extraClass} = $props();
</script>

<span class="skeleton {height} {width} {borderRadius} {extraClass}"></span>

<style>
    .h-full {
        height: 100%;
    }
    .h-1 {
        height: 4px;
    }
    .h-2 {
        height: 8px;
    }
    .h-3 {
        height: 12px;
    }
    .h-4 {
        height: 16px;
    }
    .h-5 {
        height: 20px;
    }
    .h-6 {
        height: 24px;
    }
    .h-8 {
        height: 32px;
    }
    .h-10 {
        height: 40px;
    }

    .w-5 {
        width: 20px;
    }
    .w-10 {
        width: 40px;
    }
    .w-full {
        width: 100%;
    }
    .w-three-quarters {
        width: 75%;
    }
    .w-half {
        width: 50%;
    }
    .w-quarter {
        width: 25%;
    }

    .rounded-slightly {
        border-radius: 4px;
    }
    .rounded-full {
        border-radius: 100px;
    }
    .rounded-circle {
        border-radius: 100%;
    }
</style>