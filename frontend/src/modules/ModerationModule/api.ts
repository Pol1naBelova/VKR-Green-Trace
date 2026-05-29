import { apiClient } from "../../api/apiClient";
import type { PointRequest } from "./types";

export async function getPointRequests(): Promise<PointRequest[]> {
  const response = await apiClient.get<PointRequest[]>("/point-requests");
  return response.data;
}

export async function approvePointRequest(id: number): Promise<void> {
  await apiClient.post(`/point-requests/${id}/approve`);
}

export async function rejectPointRequest(
  id: number,
  comment: string
): Promise<void> {
  await apiClient.post(`/point-requests/${id}/reject`, {
    comment,
  });
}

export async function requestPointRevision(
  id: number,
  comment: string
): Promise<void> {
  await apiClient.post(`/point-requests/${id}/revision`, {
    comment,
  });
}