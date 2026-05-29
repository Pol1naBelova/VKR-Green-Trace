import { Card } from "../../../../ui";
import type { PointRequest } from "../../types";
import styles from "./PointRequestCard.module.scss";

type Props = {
  request: PointRequest;
  onClick: () => void;
};

const statusLabels: Record<string, string> = {
  pending: "На проверке",
  approved: "Одобрено",
  rejected: "Отклонено",
  needs_revision: "Нужно уточнение",
};

const requestTypeLabels: Record<string, string> = {
  create: "Добавление точки",
  update: "Редактирование",
  delete: "Удаление",
};

export function PointRequestCard({ request, onClick }: Props) {
  const createdDate = new Date(request.created_at).toLocaleDateString(
    "ru-RU"
  );

  return (
    <button
      type="button"
      className={styles.button}
      onClick={onClick}
    >
      <Card className={styles.card}>
        <div className={styles.top}>
          <span className={styles.status}>
            {statusLabels[request.status]}
          </span>

          <span className={styles.date}>
            {createdDate}
          </span>
        </div>

        <h3>{request.name}</h3>

        <p>{request.address}</p>

        {request.description && (
          <p>
            {request.description.length > 120
              ? `${request.description.slice(0, 120)}...`
              : request.description}
          </p>
        )}

        <div className={styles.meta}>
          <span className={styles.type}>
            {requestTypeLabels[request.request_type]}
          </span>

          <span className={styles.action}>
            Открыть заявку
          </span>
        </div>
      </Card>
    </button>
  );
}