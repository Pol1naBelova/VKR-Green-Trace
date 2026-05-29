export type FeedbackStatus = "new" | "in_progress" | "resolved" | "rejected";

export type FeedbackRequest = {
  id: number;
  user_id?: number;
  name: string;
  email: string;
  message: string;
  status: FeedbackStatus;
  moderator_comment: string;
  created_at: string;
  updated_at: string;
};

export type CreateFeedbackPayload = {
  name: string;
  email: string;
  message: string;
};

export type UpdateFeedbackPayload = {
  status: FeedbackStatus;
  moderator_comment: string;
};