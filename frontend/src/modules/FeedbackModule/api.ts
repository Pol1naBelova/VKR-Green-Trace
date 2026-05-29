import { apiClient } from "../../api/apiClient";
import type {
  CreateFeedbackPayload,
  FeedbackRequest,
  UpdateFeedbackPayload,
} from "./types";

export async function createFeedback(
  data: CreateFeedbackPayload
): Promise<FeedbackRequest> {
  const response = await apiClient.post<FeedbackRequest>("/feedback", data);
  return response.data;
}

export async function getFeedbackRequests(): Promise<FeedbackRequest[]> {
  const response = await apiClient.get<FeedbackRequest[]>("/feedback");
  return response.data;
}

export async function updateFeedbackRequest(
  id: number,
  data: UpdateFeedbackPayload
): Promise<FeedbackRequest> {
  const response = await apiClient.put<FeedbackRequest>(
    `/feedback/${id}`,
    data
  );

  return response.data;
}