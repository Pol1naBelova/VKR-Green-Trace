import { apiClient } from "../../api/apiClient";
import type { EcoEvent, EventPayload } from "./types";

export async function getEvents(): Promise<EcoEvent[]> {
  const response = await apiClient.get<EcoEvent[]>("/events");
  return response.data;
}

export async function createEvent(data: EventPayload): Promise<EcoEvent> {
  const response = await apiClient.post<EcoEvent>("/events", data);
  return response.data;
}

export async function updateEvent(
  id: number,
  data: EventPayload
): Promise<EcoEvent> {
  const response = await apiClient.put<EcoEvent>(`/events/${id}`, data);
  return response.data;
}