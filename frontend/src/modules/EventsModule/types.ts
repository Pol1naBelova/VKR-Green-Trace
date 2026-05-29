export type EventType =
  | "collection"
  | "festival"
  | "lecture"
  | "cleanup"
  | "other";

export type EventStatus =
  | "upcoming"
  | "ongoing"
  | "completed"
  | "cancelled";

export type EcoEvent = {
  id: number;
  title: string;
  description: string;
  event_type: EventType;
  address: string;
  latitude?: number;
  longitude?: number;
  start_time: string;
  end_time?: string;
  organizer: string;
  status: EventStatus;
  created_at: string;
};

export type EventPayload = {
  title: string;
  description: string;
  event_type: EventType;
  address: string;
  latitude?: number;
  longitude?: number;
  start_time: string;
  end_time?: string;
  organizer: string;
  status: EventStatus;
};