import { useState } from "react";
import type { FormEvent } from "react";

import { Button, ErrorMessage, Input, Select, Textarea } from "../../../../ui";
import type { EcoEvent, EventPayload, EventStatus, EventType } from "../../types";
import styles from "./EventForm.module.scss";

type Props = {
  initialEvent?: EcoEvent | null;
  isLoading: boolean;
  error: string;
  onSubmit: (data: EventPayload) => Promise<void>;
};

function toDatetimeLocal(value?: string) {
  if (!value) return "";

  const date = new Date(value);
  const offset = date.getTimezoneOffset();
  const localDate = new Date(date.getTime() - offset * 60 * 1000);

  return localDate.toISOString().slice(0, 16);
}

export function EventForm({
  initialEvent,
  isLoading,
  error,
  onSubmit,
}: Props) {
  const isEdit = Boolean(initialEvent);

  const [title, setTitle] = useState(initialEvent?.title ?? "");
  const [description, setDescription] = useState(
    initialEvent?.description ?? ""
  );
  const [eventType, setEventType] = useState<EventType>(
    initialEvent?.event_type ?? "other"
  );
  const [address, setAddress] = useState(initialEvent?.address ?? "");
  const [organizer, setOrganizer] = useState(initialEvent?.organizer ?? "");
  const [startTime, setStartTime] = useState(
    toDatetimeLocal(initialEvent?.start_time)
  );
  const [endTime, setEndTime] = useState(toDatetimeLocal(initialEvent?.end_time));
  const [status, setStatus] = useState<EventStatus>(
    initialEvent?.status ?? "upcoming"
  );

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();

    await onSubmit({
      title,
      description,
      event_type: eventType,
      address,
      organizer,
      start_time: startTime,
      end_time: endTime || undefined,
      status,
    });
  };

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {error && <ErrorMessage message={error} />}

      <Input
        label="Название события"
        value={title}
        onChange={(event) => setTitle(event.target.value)}
        required
      />

      <Textarea
        label="Описание"
        value={description}
        onChange={(event) => setDescription(event.target.value)}
      />

      <Select
        label="Тип события"
        value={eventType}
        onChange={(event) => setEventType(event.target.value as EventType)}
        options={[
          { label: "Сбор вторсырья", value: "collection" },
          { label: "Фестиваль", value: "festival" },
          { label: "Лекция", value: "lecture" },
          { label: "Субботник", value: "cleanup" },
          { label: "Другое", value: "other" },
        ]}
      />

      <Input
        label="Адрес"
        value={address}
        onChange={(event) => setAddress(event.target.value)}
      />

      <Input
        label="Организатор"
        value={organizer}
        onChange={(event) => setOrganizer(event.target.value)}
      />

      <div className={styles.row}>
        <Input
          label="Дата и время начала"
          type="datetime-local"
          value={startTime}
          onChange={(event) => setStartTime(event.target.value)}
          required
        />

        <Input
          label="Дата и время окончания"
          type="datetime-local"
          value={endTime}
          onChange={(event) => setEndTime(event.target.value)}
        />
      </div>

      <Select
        label="Статус"
        value={status}
        onChange={(event) => setStatus(event.target.value as EventStatus)}
        options={[
          { label: "Предстоящее", value: "upcoming" },
          { label: "Идет сейчас", value: "ongoing" },
          { label: "Завершено", value: "completed" },
          { label: "Отменено", value: "cancelled" },
        ]}
      />

      <Button type="submit" fullWidth disabled={isLoading}>
        {isLoading
          ? isEdit
            ? "Сохранение..."
            : "Создание..."
          : isEdit
            ? "Сохранить изменения"
            : "Создать событие"}
      </Button>
    </form>
  );
}
