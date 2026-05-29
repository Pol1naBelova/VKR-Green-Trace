import { useEffect, useState } from "react";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { Button, ErrorMessage, Loader, Modal } from "../../ui";
import { createEvent, getEvents, updateEvent } from "./api";
import { EventCard } from "./components/EventCard/EventCard";
import { EventDetails } from "./components/EventDetails/EventDetails";
import { EventForm } from "./components/EventForm/EventForm";
import type { EcoEvent, EventPayload, EventType } from "./types";
import styles from "./EventsModule.module.scss";

type ModalMode = "create" | "view" | "edit" | null;
type SortBy = "nearest" | "latest";
type TypeFilter = EventType | "all";

const typeLabels: Record<TypeFilter, string> = {
  all: "Все",
  collection: "Сбор",
  festival: "Фестивали",
  lecture: "Лекции",
  cleanup: "Субботники",
  other: "Другое",
};

export function EventsModule() {
  const { user } = useAuth();

  const [events, setEvents] = useState<EcoEvent[]>([]);
  const [selectedEvent, setSelectedEvent] = useState<EcoEvent | null>(null);

  const [searchQuery, setSearchQuery] = useState("");
  const [sortBy, setSortBy] = useState<SortBy>("nearest");
  const [typeFilter, setTypeFilter] = useState<TypeFilter>("all");

  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  const [modalMode, setModalMode] = useState<ModalMode>(null);
  const [isSaving, setIsSaving] = useState(false);
  const [formError, setFormError] = useState("");

  const canCreate = user?.role === "moderator" || user?.role === "admin";
  const canEdit = canCreate;

  const filteredEvents = events
    .filter((event) => {
      const query = searchQuery.toLowerCase().trim();

      const matchesSearch =
        !query ||
        event.title.toLowerCase().includes(query) ||
        event.description?.toLowerCase().includes(query) ||
        event.address?.toLowerCase().includes(query) ||
        event.organizer?.toLowerCase().includes(query);

      const matchesType =
        typeFilter === "all" || event.event_type === typeFilter;

      return matchesSearch && matchesType;
    })
    .sort((a, b) => {
      const dateA = new Date(a.start_time).getTime();
      const dateB = new Date(b.start_time).getTime();

      return sortBy === "nearest" ? dateA - dateB : dateB - dateA;
    });

  const upcomingEvents = events.filter((event) => event.status === "upcoming");
  const nearestEvent = filteredEvents[0] ?? null;
  const otherEvents = nearestEvent
    ? filteredEvents.filter((event) => event.id !== nearestEvent.id)
    : [];

  const loadEvents = async () => {
    setIsLoading(true);
    setError("");

    try {
      const data = await getEvents();
      setEvents(data);
    } catch {
      setError("Не удалось загрузить события.");
    } finally {
      setIsLoading(false);
    }
  };

  const handleCreateEvent = async (data: EventPayload) => {
    setIsSaving(true);
    setFormError("");

    try {
      await createEvent(data);
      setModalMode(null);
      await loadEvents();
    } catch {
      setFormError("Не удалось создать событие.");
    } finally {
      setIsSaving(false);
    }
  };

  const handleUpdateEvent = async (data: EventPayload) => {
    if (!selectedEvent) return;

    setIsSaving(true);
    setFormError("");

    try {
      const updatedEvent = await updateEvent(selectedEvent.id, data);

      setEvents((prev) =>
        prev.map((event) =>
          event.id === updatedEvent.id ? updatedEvent : event
        )
      );

      setSelectedEvent(updatedEvent);
      setModalMode("view");
    } catch {
      setFormError("Не удалось сохранить изменения.");
    } finally {
      setIsSaving(false);
    }
  };

  const openCreateModal = () => {
    setSelectedEvent(null);
    setFormError("");
    setModalMode("create");
  };

  const openViewModal = (event: EcoEvent) => {
    setSelectedEvent(event);
    setFormError("");
    setModalMode("view");
  };

  const closeModal = () => {
    setSelectedEvent(null);
    setFormError("");
    setModalMode(null);
  };

  useEffect(() => {
    loadEvents();
  }, []);

  return (
    <div className={styles.module}>
      <section className={styles.hero}>
        <div>
          <span className={styles.badge}>Афиша экологических активностей</span>

          <h1>Экологические события</h1>

          <p>
            Субботники, лекции, фестивали, акции по сбору вторсырья и другие
            мероприятия, которые помогают сделать город чище.
          </p>
        </div>

        {canCreate && (
          <Button onClick={openCreateModal}>Добавить событие</Button>
        )}
      </section>

      <section className={styles.summary}>
        <div>
          <strong>{events.length}</strong>
          <span>событий всего</span>
        </div>

        <div>
          <strong>{upcomingEvents.length}</strong>
          <span>предстоящих</span>
        </div>

        <div>
          <strong>{filteredEvents.length}</strong>
          <span>найдено по фильтрам</span>
        </div>
      </section>

      <section className={styles.panel}>
        <div className={styles.controls}>
          <input
            className={styles.search}
            placeholder="Поиск по названию, адресу или организатору"
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
          />

          <select
            className={styles.select}
            value={sortBy}
            onChange={(event) => setSortBy(event.target.value as SortBy)}
          >
            <option value="nearest">Ближайшие сначала</option>
            <option value="latest">Самые поздние сначала</option>
          </select>
        </div>

        <div className={styles.typeTabs}>
          {Object.entries(typeLabels).map(([value, label]) => (
            <button
              key={value}
              type="button"
              className={[
                styles.typeTab,
                typeFilter === value ? styles.typeTabActive : "",
              ].join(" ")}
              onClick={() => setTypeFilter(value as TypeFilter)}
            >
              {label}
            </button>
          ))}
        </div>

        {error && <ErrorMessage message={error} />}

        {isLoading ? (
          <Loader />
        ) : filteredEvents.length > 0 ? (
          <>
            {nearestEvent && (
              <section className={styles.featured}>
                <div className={styles.featuredContent}>
                  <span className={styles.featuredLabel}>Ближайшее событие</span>

                  <h2>{nearestEvent.title}</h2>

                  {nearestEvent.description && (
                    <p>{nearestEvent.description}</p>
                  )}

                  <div className={styles.featuredMeta}>
                    <span>
                      {new Date(nearestEvent.start_time).toLocaleString(
                        "ru-RU",
                        {
                          dateStyle: "medium",
                          timeStyle: "short",
                        }
                      )}
                    </span>

                    {nearestEvent.address && <span>{nearestEvent.address}</span>}
                  </div>

                  <Button onClick={() => openViewModal(nearestEvent)}>
                    Подробнее
                  </Button>
                </div>

                <div className={styles.featuredVisual}>
                  <span>📅</span>
                </div>
              </section>
            )}

            {otherEvents.length > 0 && (
              <div className={styles.grid}>
                {otherEvents.map((event) => (
                  <EventCard
                    key={event.id}
                    event={event}
                    onClick={() => openViewModal(event)}
                  />
                ))}
              </div>
            )}
          </>
        ) : (
          <div className={styles.empty}>
            <h3>События не найдены</h3>
            <p>Попробуйте изменить поисковый запрос или тип события.</p>
          </div>
        )}
      </section>

      <Modal
        title={
          modalMode === "create"
            ? "Создание события"
            : modalMode === "edit"
              ? "Редактирование события"
              : selectedEvent?.title
        }
        isOpen={modalMode !== null}
        onClose={closeModal}
      >
        {modalMode === "create" && (
          <EventForm
            isLoading={isSaving}
            error={formError}
            onSubmit={handleCreateEvent}
          />
        )}

        {modalMode === "view" && selectedEvent && (
          <EventDetails
            event={selectedEvent}
            canEdit={canEdit}
            onEdit={() => {
              setFormError("");
              setModalMode("edit");
            }}
          />
        )}

        {modalMode === "edit" && selectedEvent && (
          <EventForm
            initialEvent={selectedEvent}
            isLoading={isSaving}
            error={formError}
            onSubmit={handleUpdateEvent}
          />
        )}
      </Modal>
    </div>
  );
}