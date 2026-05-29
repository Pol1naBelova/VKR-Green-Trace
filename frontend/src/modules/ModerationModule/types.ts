export type RequestStatus =
  | "pending"
  | "approved"
  | "rejected"
  | "needs_revision";

export type RequestType = "create" | "update" | "delete";

export type WasteType = {
  id: number;
  name: string;
  description?: string;
  icon?: string;
};

export type PointRequest = {
  id: number;
  user_id: number;
  moderator_id?: number;
  request_type: RequestType;
  point_id?: number;
  name: string;
  address: string;
  latitude: number;
  longitude: number;
  work_schedule: string;
  contacts: string;
  description: string;
  status: RequestStatus;
  moderator_comment: string;
  created_at: string;
  updated_at: string;
  moderated_at?: string;
  waste_types: WasteType[];
};