import type { WasteType } from "../modules/PointsModule/types";

const fallbackIcons: Record<string, string> = {
  Шины: "🛞",
  Дерево: "🌳",
};

export function getWasteTypeIcon(type: WasteType) {
  return type.icon || fallbackIcons[type.name] || "";
}

export function formatWasteTypeLabel(type: WasteType) {
  const icon = getWasteTypeIcon(type);

  return icon ? `${icon} ${type.name}` : type.name;
}
