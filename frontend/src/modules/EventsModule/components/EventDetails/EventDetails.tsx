import { Button } from "../../../../ui";
import type { EcoEvent } from "../../types";
import styles from "./EventDetails.module.scss";

type Props = {
  event: EcoEvent;
  canEdit: boolean;
  onEdit: () => void;
};

const eventTypeLabels: Record<string, string> = {
  collection: "Сбор вторсырья",
  festival: "Фестиваль",
  lecture: "Лекция",
  cleanup: "Субботник",
  other: "Другое",
};

export function EventDetails({ event, canEdit, onEdit }: Props) {
  const startDate = new Date(event.start_time).toLocaleString("ru-RU", {
    dateStyle: "medium",
    timeStyle: "short",
  });

  const endDate = event.end_time
    ? new Date(event.end_time).toLocaleString("ru-RU", {
        dateStyle: "medium",
        timeStyle: "short",
      })
    : null;

  return (
    <div className={styles.details}>
      <div className={styles.meta}>
        <span>Тип: {eventTypeLabels[event.event_type] || event.event_type}</span>
        <span>Статус: {event.status}</span>
      </div>

      <h2>{event.title}</h2>

      {event.description && (
        <p className={styles.description}>{event.description}</p>
      )}

      <div className={styles.info}>
        <div>
          <strong>Начало:</strong>
          <span>{startDate}</span>
        </div>

        {endDate && (
          <div>
            <strong>Окончание:</strong>
            <span>{endDate}</span>
          </div>
        )}

        {event.address && (
          <div>
            <strong>Адрес:</strong>
            <span>{event.address}</span>
          </div>
        )}

        {event.organizer && (
          <div>
            <strong>Организатор:</strong>
            <span>{event.organizer}</span>
          </div>
        )}
      </div>

      {canEdit && (
        <div className={styles.actions}>
          <Button onClick={onEdit}>Редактировать</Button>
        </div>
      )}
    </div>
  );
}