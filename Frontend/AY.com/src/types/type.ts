//Real
export interface Poll {
  id: string;
  poll_options: string[];
  poll_expire_at: string;
}

export interface PollResult {
  option: string;
  vote_count: number;
  percentage: number;
}

export interface Thread {
  id: string;
  user_id: string;
  user: User;
  content: string;
  media_urls: string[];
  created_at: string;
  reply_permission: string;
  thread_type: string;
  posted_in_community_id: string;
  poll: Poll;
  poll_result: PollResult[];
  comments: number;
  likes: number;
  repost: number;
  views: number;
  pinned: boolean;
  isLiked: boolean;
  isReposted: boolean;
  isBookmarked: boolean;
  isVoted: boolean;
  categories: string[];
}

export interface User {
  id: string;
  name: string;
  username: string;
  email: string;
  gender: string;
  profile_picture: string;
  banner: string;
  date_of_birth: string;
  is_verified: boolean;
  is_active: boolean;
  is_banned: boolean;
  is_private: boolean;
  bio: string;
  created_at: string;
  is_subscribed: boolean;
  security_question: string;
  security_answer: string;
  follower: number;
  following: number;
  is_admin: boolean;
}

export interface Chat  {
  id: string;
  created_at: string;
  is_group: boolean;
  name: string;
  participants?: ChatParticipant[];
  last_message?: Message | null;
};

export interface ChatParticipant  {
  chat_id: string;
  user_id: string;
  user?: User;
};

export interface Message  {
  id: string;
  sender_id: string;
  text: string;
  sent_at: string;
  unsent_at: string | null;
  media_url: string | null;
  sender?: User;
};

export interface Notification {
  id: string;
  content: string;
  type: string;
  sent_at: string;
  item_id: string;
}

export interface NotificationSetting {
  is_like: boolean;
  is_repost: boolean;
  is_follow: boolean;
  is_mention: boolean;
  is_community: boolean;
}

export interface Community {
  id: string;
  name: string;
  description: string;
  icon: string;
  banner: string;
  categories: string[];
  rules: string[];
  created_at: string;
  review: boolean;
}

export interface Participant {
  community_id: string;
  user_id: string;
  role: string;
  joined_at: string;
  user?: User;
}

export interface PremiumRequest {
  id: string;
  user_id: string;
  reason: string;
  face: string;
  status: string;
  identity_card: string
  user?: User;
}

export interface ReportRequest {
  id: string;
  reporter_id: string;
  reported_id: string;
  reason: string;
  status: string;
  reporter?: User;
  reported?: User;
}

export interface Category {
  title: string;
}

//Test

export interface MessageThread {
  id: string;
  other_user: PartialUser; // simplified User for message context
  last_message: Message;
  updated_at: string;
}

// Simplified User model for chat (no need for full profile fields here)
export interface PartialUser {
  id: string;
  name: string;
  username: string;
  profile_picture: string;
  is_verified: boolean;
}

// Message model
export interface Message {
  id: string;
  sender_id: string;
  thread_id: string;
  content: string;
  created_at: string;
  read: boolean;
}

export interface Community {
  id: string;
  name: string;
  handle: string;
  description: string;
  banner: string;
  avatar: string;
  member_count: number;
  is_verified: boolean;
  category: string;
  created_at: string;
  is_member: boolean;
}

export interface Author {
  name: string;
  handle: string;
  avatar: string;
}

export interface Post {
  id: string;
  author: Author;
  text: string;
  image?: string;
  time: string;
  comments: number;
  retweets: number;
  likes: number;
  views: string;
}

export interface Trend {
  id: string;
  category: string;
  topic: string;
  time: string;
  posts: string;
}

export interface Suggestion {
  id: string;
  name: string;
  handle: string;
  avatar: string;
}