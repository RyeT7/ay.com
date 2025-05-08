<script>
  import { MessageCircle } from "lucide-svelte";
  import Skeleton from "./Skeleton.svelte";
  import { Heart, Recycle } from "@lucide/svelte";

</script>

<article class="tweet-skeleton">
    <div class="tweet-content">
        <Skeleton height="" width="" borderRadius="" extraClass="tweet-avatar" />
        <div class="tweet-body">
            <div class="tweet-header">
                <Skeleton height="h-6" width="w-full" borderRadius="rounded-full" extraClass="tweet-text" />
            </div>
            <div class="media-item-container media-item-1">
                <Skeleton height="h-full" width="w-full" borderRadius="" extraClass="" />
            </div>
            <div class="tweet-actions">
                <button type="button" class="tweet-action reply">
                    <div class="action-icon">
                        <MessageCircle />
                    </div>
                </button>
                <button type="button" class="tweet-action repost">
                    <div class="action-icon">
                        <Recycle />
                    </div>
                </button>
                <button type="button" class="tweet-action like">
                    <div class="action-icon">
                        <Heart />
                    </div>
                </button>
            </div>
        </div>
    </div>
</article>