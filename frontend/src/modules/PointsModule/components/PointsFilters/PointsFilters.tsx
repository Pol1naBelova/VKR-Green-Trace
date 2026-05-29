import type { WasteType } from "../../types";
import { getWasteTypeIcon } from "../../../../utils/wasteTypes";
import styles from "./PointsFilters.module.scss";

type Props = {
  wasteTypes: WasteType[];
  selectedWasteTypeIds: number[];
  pointsCount: number;
  isLoading: boolean;
  onWasteTypesChange: (ids: number[]) => void;
  onAddPoint: () => void;
};

export function PointsFilters({
  wasteTypes,
  selectedWasteTypeIds,
  pointsCount,
  isLoading,
  onWasteTypesChange,
  onAddPoint,
}: Props) {
  const toggleWasteType = (id: number) => {
    if (selectedWasteTypeIds.includes(id)) {
      onWasteTypesChange(selectedWasteTypeIds.filter((item) => item !== id));
      return;
    }

    onWasteTypesChange([...selectedWasteTypeIds, id]);
  };

  return (
    <div className={styles.filters}>
      <h1>Фильтры</h1>

      <section className={styles.section}>
        <h2>Типы отходов</h2>

        <div className={styles.chips}>
          {wasteTypes.map((type) => {
            const isSelected = selectedWasteTypeIds.includes(type.id);

            return (
              <button
                key={type.id}
                type="button"
                className={[
                  styles.chip,
                  isSelected ? styles.chipActive : "",
                ].join(" ")}
                onClick={() => toggleWasteType(type.id)}
              >
                <span>{getWasteTypeIcon(type)}</span>
                {type.name}
              </button>
            );
          })}
        </div>
      </section>

      <button type="button" className={styles.addButton} onClick={onAddPoint}>
        + Добавить точку
      </button>

      <div className={styles.footer}>
        {isLoading ? "Загрузка точек..." : `Найдено точек: ${pointsCount}`}
      </div>
    </div>
  );
}
