import type { RecyclingPoint } from "../../types";
import styles from "./PointCard.module.scss";

type PointCardProps = {
  point: RecyclingPoint;
  isActive?: boolean;
  onClick?: () => void;
};

export function PointCard({ point, isActive, onClick }: PointCardProps) {
  return (
    <button
      className={[styles.card, isActive ? styles.active : ""].join(" ")}
      onClick={onClick}
      type="button"
    >
      <h3>{point.name}</h3>
      <p>{point.address}</p>

      {point.WasteTypes && point.WasteTypes.length > 0 && (
        <div className={styles.tags}>
          {point.WasteTypes.map((type) => (
            <span key={type.id}>{type.name}</span>
          ))}
        </div>
      )}
    </button>
  );
}