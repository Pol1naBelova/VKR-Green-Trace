import { apiClient } from "../../api/apiClient";
import type {
  CreatePointRequestPayload,
  RecyclingPoint,
  WasteType,
} from "./types";

export async function getWasteTypes(): Promise<WasteType[]> {
  const response = await apiClient.get<WasteType[]>("/waste-types");
  return response.data;
}

export async function getPoints(
  wasteTypeIds: number[]
): Promise<RecyclingPoint[]> {
  const params = new URLSearchParams();

  params.set("status", "active");

  if (wasteTypeIds.length > 0) {
    params.set("waste_type_ids", wasteTypeIds.join(","));
  }

  const response = await apiClient.get<RecyclingPoint[]>(
    `/points?${params.toString()}`
  );

  return response.data;
}

export async function createPointRequest(
  data: CreatePointRequestPayload
): Promise<void> {
  await apiClient.post("/point-requests", data);
}