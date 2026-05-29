import { useState } from "react";
import type { FormEvent } from "react";

import { Button, ErrorMessage, Input, Textarea } from "../../../../ui";
import type { CreatePointRequestPayload, WasteType } from "../../types";
import { formatWasteTypeLabel } from "../../../../utils/wasteTypes";
import { PointLocationPicker } from "../PointLocationPicker/PointLocationPicker";
import styles from "./CreatePointRequestForm.module.scss";

type Props = {
  wasteTypes: WasteType[];
  isLoading: boolean;
  error: string;
  onSubmit: (data: CreatePointRequestPayload) => Promise<void>;
};

export function CreatePointRequestForm({
  wasteTypes,
  isLoading,
  error,
  onSubmit,
}: Props) {
  const [name, setName] = useState("");
  const [address, setAddress] = useState("");
  const [latitude, setLatitude] = useState<number | null>(null);
  const [longitude, setLongitude] = useState<number | null>(null);
  const [workSchedule, setWorkSchedule] = useState("");
  const [contacts, setContacts] = useState("");
  const [description, setDescription] = useState("");
  const [selectedWasteTypeIds, setSelectedWasteTypeIds] = useState<number[]>([]);
  const [localError, setLocalError] = useState("");

  const toggleWasteType = (id: number) => {
    setSelectedWasteTypeIds((prev) =>
      prev.includes(id) ? prev.filter((item) => item !== id) : [...prev, id]
    );
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setLocalError("");

    if (latitude === null || longitude === null) {
      setLocalError("Отметьте точку на карте.");
      return;
    }

    if (selectedWasteTypeIds.length === 0) {
      setLocalError("Выберите хотя бы один тип отходов.");
      return;
    }

    await onSubmit({
      request_type: "create",
      name,
      address,
      latitude,
      longitude,
      work_schedule: workSchedule,
      contacts,
      description,
      waste_type_ids: selectedWasteTypeIds,
    });
  };

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {(error || localError) && (
        <ErrorMessage message={error || localError} />
      )}

      <Input
        label="Название точки"
        value={name}
        onChange={(event) => setName(event.target.value)}
        required
      />

      <Input
        label="Адрес"
        value={address}
        onChange={(event) => setAddress(event.target.value)}
        required
      />

      <PointLocationPicker
        latitude={latitude}
        longitude={longitude}
        onChange={({ latitude, longitude }) => {
          setLatitude(latitude);
          setLongitude(longitude);
        }}
      />

      {latitude !== null && longitude !== null && (
        <div className={styles.coords}>
          Координаты: {latitude}, {longitude}
        </div>
      )}

      <Input
        label="Режим работы"
        value={workSchedule}
        onChange={(event) => setWorkSchedule(event.target.value)}
        placeholder="Например: Пн–Пт 10:00–19:00"
      />

      <Input
        label="Контакты"
        value={contacts}
        onChange={(event) => setContacts(event.target.value)}
        placeholder="Телефон, сайт или соцсети"
      />

      <Textarea
        label="Описание"
        value={description}
        onChange={(event) => setDescription(event.target.value)}
      />

      <div className={styles.wasteTypes}>
        <span className={styles.label}>Типы принимаемых отходов</span>

        <div className={styles.checkboxList}>
          {wasteTypes.map((type) => (
            <label key={type.id} className={styles.checkbox}>
              <input
                type="checkbox"
                checked={selectedWasteTypeIds.includes(type.id)}
                onChange={() => toggleWasteType(type.id)}
              />

              <span>{formatWasteTypeLabel(type)}</span>
            </label>
          ))}
        </div>
      </div>

      <Button type="submit" fullWidth disabled={isLoading}>
        {isLoading ? "Отправка..." : "Отправить на модерацию"}
      </Button>
    </form>
  );
}
