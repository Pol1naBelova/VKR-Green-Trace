import { Card } from "../../../../ui";
import type { EcoEvent } from "../../types";
import styles from "./EventCard.module.scss";

type Props = {
  event: EcoEvent;
  onClick: () => void;
};

const eventTypeLabels: Record<string, string> = {
  collection: "Сбор вторсырья",
  festival: "Фестиваль",
  lecture: "Лекция",
  cleanup: "Субботник",
  other: "Другое",
};

export function EventCard({ event, onClick }: Props) {
  const date = new Date(event.start_time).toLocaleString("ru-RU", {
    dateStyle: "medium",
    timeStyle: "short",
  });

  return (
    <button type="button" className={styles.button} onClick={onClick}>
      <Card className={styles.card}>
        <div className={styles.top}>
          <span className={styles.type}>
            {eventTypeLabels[event.event_type] || event.event_type}
          </span>

          <span className={styles.status}>{event.status}</span>
        </div>

        <h3>{event.title}</h3>

        {event.description && <p>{event.description}</p>}

        <div className={styles.meta}>
          <span>{date}</span>
          {event.address && <span>{event.address}</span>}
        </div>
      </Card>
    </button>
  );
}