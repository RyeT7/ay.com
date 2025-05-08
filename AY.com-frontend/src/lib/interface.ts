export interface Tweet {
    tweetId: string;
    usernickname: string;
    username: string;
    userProfilePicture: string;
    isVerified?: boolean;
    repliedTo?: string;
    TweetType: TweetType;
    replies?: Tweet[];
    isAdvertisement?: boolean;
    likeCount?: number;
    replyCount?: number;
    retweetCount?: number;
    createdAt: {
        seconds: number,
        nanos: number,
    };
}

export interface TweetType {
    TweetMessage?: TweetMessage;
    TweetPoll?: TweetPoll;
    Retweet?: Retweet;
}

export interface TweetMessage {
    content: string;
    media?: string[];
}

export interface TweetPoll {
    content: string;
    participants?: string;
    option1: string;
    option1count1?: number;
    option2: string;
    option1count2?: number;
    option3?: string;
    option1count3?: number;
    option4?: string;
    option1count4?: number;
}

export interface Retweet {
    repostedTweetId: string;
    repostedTweetUsernickname: string;
    repostedTweetUsername: string;
    repostedTweetProfilePicture: string;
    repostedTweetIsVerified?: boolean;
    repostedTweetIsAdvertisement?: boolean;
    repostedTweetContent: string;
    repostedTweetMedia?: string[];
    repostedTweetLikes?: number;
    repostedTweetComments?: number;
    repostedTweetReposts?: number;
    userReposted: boolean;
}

export interface User {
    name: string;
    username: string;
    email: string;
    gender: string;
    profilePicture: string;
    banner: string;
    dob: string;
}