import { apiClient } from "../../api/apiClient";
import type {
  CreateRecyclingRecordPayload,
  Recommendation,
  RecyclingStats,
} from "./types";

export async function createRecyclingRecord(
  data: CreateRecyclingRecordPayload
): Promise<void> {
  await apiClient.post("/recycling-records", data);
}

export async function getRecyclingStats(): Promise<RecyclingStats> {
  const response = await apiClient.get<RecyclingStats>("/recycling-stats/my");
  return response.data;
}

export async function getRecommendations(): Promise<Recommendation[]> {
  const response = await apiClient.get<Recommendation[]>("/recommendations/my");
  return response.data;
}

export async function deleteRecyclingRecord(id: number): Promise<void> {
  await apiClient.delete(`/recycling-records/${id}`);
}
