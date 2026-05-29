import { Button } from "../../../../ui";
import type { EcoBrand } from "../../types";
import styles from "./BrandDetails.module.scss";

type Props = {
  brand: EcoBrand;
  canEdit: boolean;
  onEdit: () => void;
};

export function BrandDetails({ brand, canEdit, onEdit }: Props) {
  return (
    <div className={styles.details}>
      <div className={styles.meta}>
        <span>{brand.category?.name || "Без категории"}</span>
        <span>Статус: {brand.status}</span>
      </div>

      <h2>{brand.name}</h2>

      {brand.description && (
        <p className={styles.description}>{brand.description}</p>
      )}

      {brand.eco_policy && (
        <section>
          <h3>Экологическая политика</h3>
          <p>{brand.eco_policy}</p>
        </section>
      )}

      {brand.certifications && (
        <section>
          <h3>Сертификаты и стандарты</h3>
          <p>{brand.certifications}</p>
        </section>
      )}

      {brand.website && (
        <a
          className={styles.link}
          href={brand.website}
          target="_blank"
          rel="noreferrer"
        >
          Перейти на сайт бренда
        </a>
      )}

      {canEdit && (
        <div className={styles.actions}>
          <Button onClick={onEdit}>Редактировать</Button>
        </div>
      )}
    </div>
  );
}