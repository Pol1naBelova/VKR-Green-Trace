export type WasteType = {
  id: number;
  name: string;
  description?: string;
  icon?: string;
};

export type RecyclingPoint = {
  id: number;
  name: string;
  address: string;
  latitude: number;
  longitude: number;
  work_schedule?: string;
  contacts?: string;
  description?: string;
  status: "active" | "inactive";
  WasteTypes?: WasteType[];
};

export type CreatePointRequestPayload = {
  request_type: "create";
  name: string;
  address: string;
  latitude: number;
  longitude: number;
  work_schedule: string;
  contacts: string;
  description: string;
  waste_type_ids: number[];
};