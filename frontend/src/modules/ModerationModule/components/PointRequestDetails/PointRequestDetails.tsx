import { useState } from "react";

import { Button, ErrorMessage, Textarea } from "../../../../ui";
import type { PointRequest } from "../../types";
import styles from "./PointRequestDetails.module.scss";

type Props = {
  request: PointRequest;
  isLoading: boolean;
  error: string;
  onApprove: () => Promise<void>;
  onReject: (comment: string) => Promise<void>;
  onRevision: (comment: string) => Promise<void>;
};

const statusLabels: Record<string, string> = {
  pending: "Ожидает проверки",
  approved: "Одобрена",
  rejected: "Отклонена",
  needs_revision: "Требует уточнения",
};

export function PointRequestDetails({
  request,
  isLoading,
  error,
  onApprove,
  onReject,
  onRevision,
}: Props) {
  const [comment, setComment] = useState("");

  const canModerate =
    request.status === "pending" || request.status === "needs_revision";

  return (
    <div className={styles.details}>
      {error && <ErrorMessage message={error} />}

      <div className={styles.meta}>
        <span>Статус: {statusLabels[request.status]}</span>
        <span>Тип заявки: {request.request_type}</span>
      </div>

      <h2>{request.name}</h2>

      <div className={styles.info}>
        <div>
          <strong>Адрес</strong>
          <span>{request.address}</span>
        </div>

        <div>
          <strong>Координаты</strong>
          <span>
            {request.latitude}, {request.longitude}
          </span>
        </div>

        {request.work_schedule && (
          <div>
            <strong>Режим работы</strong>
            <span>{request.work_schedule}</span>
          </div>
        )}

        {request.contacts && (
          <div>
            <strong>Контакты</strong>
            <span>{request.contacts}</span>
          </div>
        )}

        {request.description && (
          <div>
            <strong>Описание</strong>
            <span>{request.description}</span>
          </div>
        )}

        {request.waste_types?.length > 0 && (
          <div>
            <strong>Типы отходов</strong>

            <div className={styles.tags}>
              {request.waste_types.map((type) => (
                <span key={type.id}>{type.name}</span>
              ))}
            </div>
          </div>
        )}

        {request.moderator_comment && (
          <div>
            <strong>Комментарий модератора</strong>
            <span>{request.moderator_comment}</span>
          </div>
        )}
      </div>

      {canModerate && (
        <>
          <Textarea
            label="Комментарий модератора"
            value={comment}
            onChange={(event) => setComment(event.target.value)}
            placeholder="Комментарий нужен для отклонения или запроса уточнения"
          />

          <div className={styles.actions}>
            <Button disabled={isLoading} onClick={onApprove}>
              Одобрить
            </Button>

            <Button
              variant="secondary"
              disabled={isLoading}
              onClick={() => onRevision(comment)}
            >
              Запросить уточнение
            </Button>

            <Button
              variant="danger"
              disabled={isLoading}
              onClick={() => onReject(comment)}
            >
              Отклонить
            </Button>
          </div>
        </>
      )}
    </div>
  );
}