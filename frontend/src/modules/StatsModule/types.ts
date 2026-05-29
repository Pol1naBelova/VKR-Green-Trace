export type EffectTotals = {
  co2_saved_kg: number;
  water_saved_liters: number;
  energy_saved_kwh: number;
  landfill_saved_kg: number;
};

export type RecyclingRecord = {
  id: number;
  waste_type_id: number;
  waste_type: string;
  point_id?: number;
  point_name?: string;
  weight_kg: number;
  recorded_at: string;
  comment: string;
  effect: EffectTotals;
};

export type WasteTypeStat = {
  waste_type_id: number;
  waste_type: string;
  weight_kg: number;
  records_count: number;
  effect: EffectTotals;
};

export type MonthlyStat = {
  month: string;
  weight_kg: number;
  records_count: number;
  effect: EffectTotals;
};

export type RecyclingStats = {
  total_weight_kg: number;
  records_count: number;
  effect: EffectTotals;
  by_waste_type: WasteTypeStat[];
  by_month: MonthlyStat[];
  recent_records: RecyclingRecord[];
};

export type Recommendation = {
  title: string;
  description: string;
  priority: "high" | "medium" | "low";
};

export type CreateRecyclingRecordPayload = {
  waste_type_id: number;
  weight_kg: number;
  recorded_at: string;
  comment: string;
};
