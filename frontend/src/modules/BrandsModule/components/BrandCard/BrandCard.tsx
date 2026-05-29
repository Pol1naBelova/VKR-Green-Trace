import { Card } from "../../../../ui";
import type { EcoBrand } from "../../types";
import styles from "./BrandCard.module.scss";

type Props = {
  brand: EcoBrand;
  onClick: () => void;
};

export function BrandCard({ brand, onClick }: Props) {
  return (
    <button type="button" className={styles.button} onClick={onClick}>
      <Card className={styles.card}>
        <div className={styles.imageBox}>
          {brand.logo_url ? (
            <img src={brand.logo_url} alt={brand.name} />
          ) : (
            <span>🌿</span>
          )}
        </div>

        <div className={styles.content}>
          <div className={styles.top}>
            <span className={styles.category}>
              {brand.category?.name || "Без категории"}
            </span>

            <span className={styles.status}>{brand.status}</span>
          </div>

          <h3>{brand.name}</h3>

          {brand.description && <p>{brand.description}</p>}

          <div className={styles.bottom}>
            <span>{brand.certifications || "Сертификаты не указаны"}</span>
            {brand.website && <strong>Подробнее →</strong>}
          </div>
        </div>
      </Card>
    </button>
  );
}