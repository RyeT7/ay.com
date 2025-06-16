import type { Tweet } from "./interface";
import { getAccessToken } from "./Middleware";

export const formatTime = (timestamp : {
    seconds: number,
    nanos: number,
}) => {
    if(!timestamp) {
        return "";
    }

    const date = new Date(timestamp.seconds * 1000 + timestamp.nanos / 1000000);
    const now = new Date();
    const seconds = Math.floor((now.getTime() - date.getTime()) / 1000);

    const intervals = {
        "year": 31536000,
        "month": 2592000,
        "week": 604800,
        "day": 86400,
        "hour": 3600,
        "minute": 60
    };

    if(seconds < 60) {
        return `${seconds}s ago`;
    } else if(seconds < intervals.hour) {
        const minutes = Math.floor(seconds / intervals.minute);
        return `${minutes}m ago`;
    } else if(seconds < intervals.day) {
        const hours = Math.floor(seconds / intervals.hour);
        return `${hours}h ago`;
    } else if(seconds < intervals.week) {
        const days = Math.floor(seconds / intervals.day);
        return `${days}d ago`;
    } else if(seconds < intervals.month) {
        const weeks = Math.floor(seconds / intervals.week);
        return `${weeks}w ago`;
    } else if(seconds < intervals.year) {
        const months = Math.floor(seconds / intervals.month);
        return `${months}mo ago`;
    } else {
        const years = Math.floor(seconds / intervals.year);
        return `${years}y ago`;
    }
};

export const like = async (tweetId: string, tweet: Tweet) => {
    const token = await getAccessToken();

    const response = await fetch("http://localhost:7900/api/tweet/like-tweet", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            "tweet_id": tweetId,
        }),
    });

    if(response.ok) {
        const data = await response.json();
        const count = data.data.likeCount;
        tweet.likeCount = count || 0;
    }
};

export const bookmark = async (tweetId: string) => {
    const token = await getAccessToken();

    await fetch("http://localhost:7900/api/tweet/bookmark-tweet", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            "tweet_id": tweetId,
        }),
    });
};

export const retweet = async (tweetId: string, tweet: Tweet) => {
    const token = await getAccessToken();

    const response = await fetch("http://localhost:7900/api/tweet/retweet", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            "tweet_id": tweetId,
        }),
    });

    if(response.ok) {
        const data = await response.json();
        const repostedTweet = data.data.ogtweet;
        tweet.retweetCount = repostedTweet.retweetCount || 0;
    }
};

export const deleteTweet = async (tweetId: string) => {
    const token = await getAccessToken();

    const response = await fetch("http://localhost:7900/api/tweet/delete-tweet", {
        method: "DELETE",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            "tweet_id": tweetId,
        }),
    });

    if(response.ok) {
        window.location.reload();
    }
};

export const fetchUser = async () => {
    const token = await getAccessToken();
    const res = await fetch("http://localhost:7900/api/user/get-user", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
    });

    if(res.ok) {
        return await res.json();
    }
};

export const redirectToTweet = (getTweetById: CallableFunction, tweetId: string) => {
    getTweetById(tweetId);
    return;
};

export const typecastTimestampbbToDate = (timestamp: {
    seconds: number,
    nanos: number,
}) => {
    if(!timestamp || (timestamp.seconds === 0 && timestamp.nanos === 0)) {
        return "";
    }

    const date = new Date(timestamp.seconds * 1000 + timestamp.nanos / 1000000);
    return date;
};

export const fetchTweetsWithConditions = async (
    filter_by_bookmark: boolean,
    filter_by_like: boolean,
    filter_by_user: string,
    category: string[],
    community: string,
    replies_to: string,
    cursor: {
        seconds: number,
        nanos: number,
    },
    media_only: boolean,
    orderDescBy: string,
    orderAscBy: string,
    byFollowing: boolean,
    bySearch: boolean = false,
    query: string = "",
) => {
    const token = await getAccessToken();
    const response = await fetch("http://localhost:7900/api/tweet/get-tweets", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`
        },
        body: JSON.stringify({
            filter_by_bookmark: filter_by_bookmark,
            filter_by_like: filter_by_like,
            filter_by_user: filter_by_user,
            category: category,
            community: community,
            replies_to: replies_to,
            cursor: typecastTimestampbbToDate(cursor),
            limit: 10,
            media_only: media_only,
            orderDescBy: orderDescBy,
            orderAscBy: orderAscBy,
            byFollowing: byFollowing,
            bySearch: bySearch,
            query: query,
        }),
    });

    return await response.json();
};

export const fetchCommunities = async (byUser: boolean, byCategories: boolean, categories: string[], byTitle: boolean, title: string, userFilterType: string, page: number, limit: number, byPage: boolean) => {
    const token = await getAccessToken();
    const resp = await fetch("http://localhost:7900/api/community/get-communities", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`,
        },
        credentials: "include",
        body: JSON.stringify({
            byUser: byUser,
            byCategories: byCategories,
            categories: categories,
            byTitle: byTitle,
            title: title,
            page: page,
            limit: limit,
            userFilterType: userFilterType,
            byPage: byPage,
        })
    });

    if(resp.ok) {
        const data = await resp.json();
        if(!data.data.communities || data.data.communities.length === 0) {
            return [];
        }
        return data.data.communities;
    }

    return [];
};

export const requestJoin = async (communityId: string) => {
    const token = await getAccessToken();
    await fetch("http://localhost:7900/api/community/request-join", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`,
        },
        credentials: "include",
        body: JSON.stringify({
            communityId: communityId,
        })
    });
};

export const formatNumber = (num: number) => {
    if (num >= 1000000) {
        return (num / 1000000).toFixed(1) + "M";
    } else if (num >= 1000) {
        return (num / 1000).toFixed(1) + "K";
    }
    return num.toString();
};

export const debounce = <T extends (...args: unknown[]) => unknown>(func: T, delay: number) => {
    let timeoutId: ReturnType<typeof setTimeout>;
    return (...args: Parameters<T>) => {
        clearTimeout(timeoutId);
        timeoutId = setTimeout(() => func(...args), delay);
    };
};

export const getHashtag = async (limit: number, orderDescBy: string) => {
    const token = await getAccessToken();
    const resp = await fetch("http://localhost:7900/api/tweet/get-hashtags", {
        method: "POST",
        headers: {
            "Content-type": "application/json",
            "Authorization": `Bearer ${token}`,
        },
        credentials: "include",
        body: JSON.stringify({
            limit: limit,
            orderDescBy: orderDescBy,
        })
    });

    if(resp.ok) {
        const data = await resp.json();
        return data.data.hashtags;
    }
};