import { useEffect, useState } from "react";

import { ErrorMessage, Loader, Modal } from "../../ui";
import {
  approvePointRequest,
  getPointRequests,
  rejectPointRequest,
  requestPointRevision,
} from "./api";
import { PointRequestCard } from "./components/PointRequestCard/PointRequestCard";
import { PointRequestDetails } from "./components/PointRequestDetails/PointRequestDetails";
import type { PointRequest, RequestStatus } from "./types";
import {
  getFeedbackRequests,
  updateFeedbackRequest,
} from "../FeedbackModule/api";
import type { FeedbackRequest } from "../FeedbackModule/types";
import styles from "./ModerationModule.module.scss";

type ActiveSection = "points" | "feedback";

const feedbackStatusLabels: Record<string, string> = {
  new: "Новое",
  in_progress: "В работе",
  resolved: "Обработано",
  rejected: "Отклонено",
};

export function ModerationModule() {
  const [activeSection, setActiveSection] = useState<ActiveSection>("points");

  const [requests, setRequests] = useState<PointRequest[]>([]);
  const [selectedRequest, setSelectedRequest] = useState<PointRequest | null>(
    null
  );

  const [statusFilter, setStatusFilter] = useState<RequestStatus | "all">(
    "pending"
  );

  const [isLoading, setIsLoading] = useState(true);
  const [isModerating, setIsModerating] = useState(false);
  const [error, setError] = useState("");
  const [moderationError, setModerationError] = useState("");

  const [feedbackRequests, setFeedbackRequests] = useState<FeedbackRequest[]>(
    []
  );
  const [isFeedbackLoading, setIsFeedbackLoading] = useState(false);
  const [feedbackError, setFeedbackError] = useState("");

  const pendingCount = requests.filter(
    (request) => request.status === "pending"
  ).length;

  const approvedCount = requests.filter(
    (request) => request.status === "approved"
  ).length;

  const revisionCount = requests.filter(
    (request) => request.status === "needs_revision"
  ).length;

  const filteredRequests =
    statusFilter === "all"
      ? requests
      : requests.filter((request) => request.status === statusFilter);

  const loadRequests = async () => {
    setIsLoading(true);
    setError("");

    try {
      const data = await getPointRequests();
      setRequests(data);
    } catch {
      setError("Не удалось загрузить заявки на модерацию.");
    } finally {
      setIsLoading(false);
    }
  };

  const loadFeedbackRequests = async () => {
    setIsFeedbackLoading(true);
    setFeedbackError("");

    try {
      const data = await getFeedbackRequests();
      setFeedbackRequests(data);
    } catch {
      setFeedbackError("Не удалось загрузить обращения пользователей.");
    } finally {
      setIsFeedbackLoading(false);
    }
  };

  const closeModal = () => {
    setSelectedRequest(null);
    setModerationError("");
  };

  const handleApprove = async () => {
    if (!selectedRequest) return;

    setIsModerating(true);
    setModerationError("");

    try {
      await approvePointRequest(selectedRequest.id);
      closeModal();
      await loadRequests();
    } catch {
      setModerationError("Не удалось одобрить заявку.");
    } finally {
      setIsModerating(false);
    }
  };

  const handleReject = async (comment: string) => {
    if (!selectedRequest) return;

    if (!comment.trim()) {
      setModerationError("Для отклонения нужно указать комментарий.");
      return;
    }

    setIsModerating(true);
    setModerationError("");

    try {
      await rejectPointRequest(selectedRequest.id, comment);
      closeModal();
      await loadRequests();
    } catch {
      setModerationError("Не удалось отклонить заявку.");
    } finally {
      setIsModerating(false);
    }
  };

  const handleRevision = async (comment: string) => {
    if (!selectedRequest) return;

    if (!comment.trim()) {
      setModerationError("Для запроса уточнения нужно указать комментарий.");
      return;
    }

    setIsModerating(true);
    setModerationError("");

    try {
      await requestPointRevision(selectedRequest.id, comment);
      closeModal();
      await loadRequests();
    } catch {
      setModerationError("Не удалось запросить уточнение.");
    } finally {
      setIsModerating(false);
    }
  };

  const handleUpdateFeedback = async (
    id: number,
    status: FeedbackRequest["status"],
    moderatorComment: string
  ) => {
    setFeedbackError("");

    try {
      await updateFeedbackRequest(id, {
        status,
        moderator_comment: moderatorComment,
      });

      await loadFeedbackRequests();
    } catch {
      setFeedbackError("Не удалось обновить обращение.");
    }
  };

  useEffect(() => {
    loadRequests();
  }, []);

  useEffect(() => {
    if (activeSection === "feedback") {
      loadFeedbackRequests();
    }
  }, [activeSection]);

  return (
    <div className={styles.module}>
      <section className={styles.hero}>
        <div>
          <span className={styles.badge}>Центр управления качеством данных</span>

          <h1>Модерация</h1>

          <p>
            Проверяйте пользовательские заявки, подтверждайте новые пункты
            приема и обрабатывайте обращения, отправленные через форму обратной
            связи.
          </p>
        </div>
      </section>

      <section className={styles.summary}>
        <div>
          <strong>{requests.length}</strong>
          <span>заявок всего</span>
        </div>

        <div>
          <strong>{pendingCount}</strong>
          <span>ожидают проверки</span>
        </div>

        <div>
          <strong>{approvedCount}</strong>
          <span>одобрено</span>
        </div>

        <div>
          <strong>{revisionCount}</strong>
          <span>требуют уточнения</span>
        </div>
      </section>

      <div className={styles.switcher}>
        <button
          type="button"
          className={activeSection === "points" ? styles.activeSwitcher : ""}
          onClick={() => setActiveSection("points")}
        >
          Заявки на точки
        </button>

        <button
          type="button"
          className={activeSection === "feedback" ? styles.activeSwitcher : ""}
          onClick={() => setActiveSection("feedback")}
        >
          Обращения пользователей
        </button>
      </div>

      {activeSection === "points" && (
        <section className={styles.panel}>
          <div className={styles.panelHeader}>
            <div>
              <h2>Заявки на пункты приема</h2>
              <p>Выберите заявку, чтобы посмотреть детали и принять решение.</p>
            </div>

            <select
              className={styles.select}
              value={statusFilter}
              onChange={(event) =>
                setStatusFilter(event.target.value as RequestStatus | "all")
              }
            >
              <option value="pending">Ожидают проверки</option>
              <option value="needs_revision">Требуют уточнения</option>
              <option value="approved">Одобренные</option>
              <option value="rejected">Отклоненные</option>
              <option value="all">Все заявки</option>
            </select>
          </div>

          {error && <ErrorMessage message={error} />}

          {isLoading ? (
            <Loader />
          ) : filteredRequests.length > 0 ? (
            <div className={styles.grid}>
              {filteredRequests.map((request) => (
                <PointRequestCard
                  key={request.id}
                  request={request}
                  onClick={() => {
                    setModerationError("");
                    setSelectedRequest(request);
                  }}
                />
              ))}
            </div>
          ) : (
            <div className={styles.empty}>
              <h3>Заявки не найдены</h3>
              <p>В выбранной категории пока нет пользовательских заявок.</p>
            </div>
          )}
        </section>
      )}

      {activeSection === "feedback" && (
        <section className={styles.panel}>
          <div className={styles.panelHeader}>
            <div>
              <h2>Обращения пользователей</h2>
              <p>
                Сообщения и предложения, отправленные через форму обратной
                связи на главной странице.
              </p>
            </div>
          </div>

          {feedbackError && <ErrorMessage message={feedbackError} />}

          {isFeedbackLoading ? (
            <Loader />
          ) : feedbackRequests.length > 0 ? (
            <div className={styles.grid}>
              {feedbackRequests.map((item) => (
                <div key={item.id} className={styles.feedbackCard}>
                  <div className={styles.feedbackTop}>
                    <span>
                      {feedbackStatusLabels[item.status] || item.status}
                    </span>

                    <small>
                      {new Date(item.created_at).toLocaleDateString("ru-RU")}
                    </small>
                  </div>

                  <h3>{item.name}</h3>

                  {item.email && <p>{item.email}</p>}

                  <p>{item.message}</p>

                  {item.moderator_comment && (
                    <p className={styles.comment}>
                      Комментарий: {item.moderator_comment}
                    </p>
                  )}

                  <div className={styles.feedbackActions}>
                    <button
                      type="button"
                      onClick={() =>
                        handleUpdateFeedback(
                          item.id,
                          "in_progress",
                          "Обращение принято в работу"
                        )
                      }
                    >
                      В работу
                    </button>

                    <button
                      type="button"
                      onClick={() =>
                        handleUpdateFeedback(
                          item.id,
                          "resolved",
                          "Обращение обработано"
                        )
                      }
                    >
                      Закрыть
                    </button>

                    <button
                      type="button"
                      onClick={() =>
                        handleUpdateFeedback(
                          item.id,
                          "rejected",
                          "Обращение отклонено"
                        )
                      }
                    >
                      Отклонить
                    </button>
                  </div>
                </div>
              ))}
            </div>
          ) : (
            <div className={styles.empty}>
              <h3>Обращений пока нет</h3>
              <p>
                Когда пользователь отправит сообщение с главной страницы, оно
                появится здесь.
              </p>
            </div>
          )}
        </section>
      )}

      <Modal
        title="Заявка на добавление точки"
        isOpen={selectedRequest !== null}
        onClose={closeModal}
      >
        {selectedRequest && (
          <PointRequestDetails
            request={selectedRequest}
            isLoading={isModerating}
            error={moderationError}
            onApprove={handleApprove}
            onReject={handleReject}
            onRevision={handleRevision}
          />
        )}
      </Modal>
    </div>
  );
}