export interface PremiumRequest {
    requestId: string;
    userID: string;
    userName: string;
    userUsername: string;
    userProfilePicture: string;
    encryptedNICN: string;
    decryptedNICN: string;
    reason: string;
    faceVerificationPicURL: string;
    status: "pending" | "approved" | "rejected";
    createdAt: string;
    updatedAt: string;
}