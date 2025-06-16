export interface Tweet {
    tweetId: string;
    usernickname: string;
    username: string;
    userProfilePicture: string;
    isVerified?: boolean;
    repliedTo?: Tweet;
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
    repostedTweetType: string;
    repliedTo?: Tweet;
    repostedTweetContent: string;
    repostedTweetMedia?: string[];
    repostedTweetparticipants?: string;
    repostedTweetoption1?: string;
    repostedTweetoption1count?: number;
    repostedTweetoption2?: string;
    repostedTweetoption2count?: number;
    repostedTweetoption3?: string;
    repostedTweetoption3count?: number;
    repostedTweetoption4?: string;
    repostedTweetoption4count?: number;
    repostedTweetLikes?: number;
    repostedTweetComments?: number;
    repostedTweetReposts?: number;
    userReposted: boolean;
    repostedTweetCreatedAt: {
        seconds: number,
        nanos: number,
    };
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

export interface UserProfile {
    name: string;
    username: string;
    profilePicture: string;
    banner: string;
    joinedWhen: {
        seconds: number,
        nanos: number,
    };
    followersCount: number;
    followingCount: number;
    bio?: string;
    isFollowing: boolean;
    isFollower: boolean;
    isVerified: boolean;
    isBlocked: boolean;
    isCurrentUser: boolean;
}

export interface Chatroom {
    chatroomId: string;
    chatroomName: string;
    chatroomHandler: string;
    chatroomPicture: string;
    type: string;
    lastMessage: string;
    lastMessageTime: {
        seconds: number,
        nanos: number,
    };
}

export interface Message {
    messageId: string;
    chatroomId: string;
    senderName: string;
    senderPicture: string;
    message: string;
    media: string;
    isSender: boolean;
    createdAt: {
        seconds: number,
        nanos: number,
    };
}

export interface ChatroomHistory {
    chatroomId: string;
    chatroomName: string;
    chatroomHandler: string;
    chatroomPicture: string;
    type: string;
    messages: Message[]
}

export interface Community {
    communityId: string;
    communityName: string;
    description: string;
    icon: string;
    category: string[];
    banner: string;
    memberCount: number;
    joined: boolean;
    pending: boolean;
    isModerator: boolean;
    isOwner: boolean;
    rules: string[];
    createdAt: {
        seconds: number,
        nanos: number,
    };
}

export interface CommunityCategory {
    categoryId: number;
    categoryName: string;
}

export interface Member {
    userProfile: UserProfile,
    role: string,
}

export interface Hashtag {
    hashtag: string,
    tweetCount: number,
}