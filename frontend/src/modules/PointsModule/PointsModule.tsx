import { useEffect, useState } from "react";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { ErrorMessage, Modal } from "../../ui";
import { createPointRequest, getPoints, getWasteTypes } from "./api";
import type {
  CreatePointRequestPayload,
  RecyclingPoint,
  WasteType,
} from "./types";
import { PointsFilters } from "./components/PointsFilters/PointsFilters";
import { PointsMap } from "./components/PointsMap/PointsMap";
import { CreatePointRequestForm } from "./components/CreatePointRequestForm/CreatePointRequestForm";
import styles from "./PointsModule.module.scss";

export function PointsModule() {
  const { isAuth } = useAuth();

  const [points, setPoints] = useState<RecyclingPoint[]>([]);
  const [wasteTypes, setWasteTypes] = useState<WasteType[]>([]);
  const [selectedWasteTypeIds, setSelectedWasteTypeIds] = useState<number[]>([]);
  const [selectedPointId, setSelectedPointId] = useState<number | null>(null);

  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  const [isModalOpen, setIsModalOpen] = useState(false);
  const [createError, setCreateError] = useState("");
  const [isCreating, setIsCreating] = useState(false);
  const [successMessage, setSuccessMessage] = useState("");

  const loadWasteTypes = async () => {
    const data = await getWasteTypes();
    setWasteTypes(data);
  };

  const loadPoints = async () => {
    setIsLoading(true);
    setError("");

    try {
      const data = await getPoints(selectedWasteTypeIds);
      setPoints(data);

      if (data.length > 0 && !selectedPointId) {
        setSelectedPointId(data[0].id);
      }
    } catch {
      setError("Не удалось загрузить пункты приема.");
    } finally {
      setIsLoading(false);
    }
  };

  const handleOpenCreateModal = () => {
    if (!isAuth) {
      setSuccessMessage("");
      setError("Чтобы добавить точку, нужно войти в систему.");
      return;
    }

    setIsModalOpen(true);
  };

  const handleCreatePointRequest = async (data: CreatePointRequestPayload) => {
    setCreateError("");
    setIsCreating(true);

    try {
      await createPointRequest(data);
      setIsModalOpen(false);
      setSuccessMessage(
        "Заявка отправлена на модерацию. После проверки точка появится на карте."
      );
    } catch {
      setCreateError("Не удалось отправить заявку. Проверьте данные формы.");
    } finally {
      setIsCreating(false);
    }
  };

  useEffect(() => {
    loadWasteTypes().catch(() => {
      setError("Не удалось загрузить типы отходов.");
    });
  }, []);

  useEffect(() => {
    loadPoints();
  }, [selectedWasteTypeIds]);

  return (
    <div className={styles.module}>
      <aside className={styles.sidebar}>
        <PointsFilters
          wasteTypes={wasteTypes}
          selectedWasteTypeIds={selectedWasteTypeIds}
          pointsCount={points.length}
          isLoading={isLoading}
          onWasteTypesChange={setSelectedWasteTypeIds}
          onAddPoint={handleOpenCreateModal}
        />

        {error && <ErrorMessage message={error} />}

        {successMessage && <div className={styles.success}>{successMessage}</div>}
      </aside>

      <section className={styles.mapArea}>
        <PointsMap
          points={points}
          selectedPointId={selectedPointId}
          onSelectPoint={setSelectedPointId}
        />
      </section>

      <Modal
        title="Добавить пункт приема"
        isOpen={isModalOpen}
        onClose={() => setIsModalOpen(false)}
      >
        <CreatePointRequestForm
          wasteTypes={wasteTypes}
          isLoading={isCreating}
          error={createError}
          onSubmit={handleCreatePointRequest}
        />
      </Modal>
    </div>
  );
}