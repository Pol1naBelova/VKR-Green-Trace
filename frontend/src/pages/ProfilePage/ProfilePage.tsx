import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Eye, EyeOff } from "lucide-react";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { apiClient } from "../../api/apiClient";
import { Button, Card, ErrorMessage, Input, Loader } from "../../ui";
import { ROUTES } from "../../utils/routes";
import { getRecyclingStats } from "../../modules/StatsModule/api";
import type { RecyclingStats } from "../../modules/StatsModule/types";
import styles from "./ProfilePage.module.scss";

const emptyStats: RecyclingStats = {
  total_weight_kg: 0,
  records_count: 0,
  effect: {
    co2_saved_kg: 0,
    water_saved_liters: 0,
    energy_saved_kwh: 0,
    landfill_saved_kg: 0,
  },
  by_waste_type: [],
  by_month: [],
  recent_records: [],
};

function getUserRank(totalWeightKg: number) {
  if (totalWeightKg >= 150) return "Легенда Зеленого следа";
  if (totalWeightKg >= 75) return "Герой переработки";
  if (totalWeightKg >= 35) return "Хранитель района";
  if (totalWeightKg >= 15) return "Эко-навигатор";
  if (totalWeightKg >= 5) return "Сортировщик";

  return "Новичок";
}

type Tab = "overview" | "requests" | "settings";

type PointRequest = {
  id: number;
  name: string;
  address: string;
  status: "pending" | "approved" | "rejected" | "needs_revision";
  moderator_comment?: string;
  created_at: string;
};

const roleLabels: Record<string, string> = {
  user: "Пользователь",
  moderator: "Модератор",
  admin: "Администратор",
};

const statusLabels: Record<string, string> = {
  pending: "На модерации",
  approved: "Одобрена",
  rejected: "Отклонена",
  needs_revision: "Требует уточнения",
};

export function ProfilePage() {
  const { user, logout, updateAuthUser } = useAuth();

  const [activeTab, setActiveTab] = useState<Tab>("overview");
  const [requests, setRequests] = useState<PointRequest[]>([]);
  const [isLoadingRequests, setIsLoadingRequests] = useState(false);
  const [requestsError, setRequestsError] = useState("");

  const [name, setName] = useState(user?.name || "");
  const [email, setEmail] = useState(user?.email || "");
  const [currentPassword, setCurrentPassword] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [profileError, setProfileError] = useState("");
  const [profileSuccess, setProfileSuccess] = useState("");
  const [isSavingProfile, setIsSavingProfile] = useState(false);

  const [showCurrentPassword, setShowCurrentPassword] = useState(false);
  const [showNewPassword, setShowNewPassword] = useState(false);

  const [stats, setStats] = useState<RecyclingStats>(emptyStats);

  useEffect(() => {
    if (user) {
      setName(user.name || "");
      setEmail(user.email);
    }
  }, [user]);

  const handleUpdateProfile = async () => {
    setProfileError("");
    setProfileSuccess("");
    setIsSavingProfile(true);

    try {
      const response = await apiClient.put("/profile", {
        name,
        email,
        current_password: currentPassword,
        new_password: newPassword,
      });

      updateAuthUser(response.data);

      setCurrentPassword("");
      setNewPassword("");
      setProfileSuccess("Данные профиля успешно обновлены.");
    } catch {
      setProfileError("Не удалось обновить данные профиля.");
    } finally {
      setIsSavingProfile(false);
    }
  };

  const loadMyRequests = async () => {
    setIsLoadingRequests(true);
    setRequestsError("");

    try {
      const response =
        await apiClient.get<PointRequest[]>("/point-requests/my");
      setRequests(response.data);
    } catch {
      setRequestsError("Не удалось загрузить ваши заявки.");
    } finally {
      setIsLoadingRequests(false);
    }
  };

  useEffect(() => {
    if (!user) return;

    getRecyclingStats()
      .then(setStats)
      .catch(() => setStats(emptyStats));
  }, [user]);

  useEffect(() => {
    if (activeTab === "requests") {
      loadMyRequests();
    }
  }, [activeTab]);

  if (!user) {
    return (
      <div className={styles.page}>
        <Card className={styles.empty}>
          <h1>Профиль недоступен</h1>
          <p>Чтобы открыть профиль, нужно войти в систему.</p>

          <Link to={ROUTES.LOGIN}>
            <Button>Войти</Button>
          </Link>
        </Card>
      </div>
    );
  }

  return (
    <div className={styles.page}>
      <div className={styles.breadcrumbs}>
        <Link to={ROUTES.HOME}>Главная</Link>
        <span>›</span>
        <span>Личный кабинет</span>
      </div>

      <section className={styles.hero}>
        <div className={styles.avatar}>
          {user.name?.[0]?.toUpperCase() || user.email[0].toUpperCase()}
        </div>

        <div>
          <span className={styles.badge}>{roleLabels[user.role]}</span>
          <h1>Личный кабинет</h1>
          <p>
            {user.name || "Пользователь"} · {user.email}
          </p>
        </div>
      </section>

      <nav className={styles.tabs}>
        <button
          className={activeTab === "overview" ? styles.activeTab : ""}
          onClick={() => setActiveTab("overview")}
        >
          Обзор
        </button>

        <button
          className={activeTab === "requests" ? styles.activeTab : ""}
          onClick={() => setActiveTab("requests")}
        >
          Мои заявки
        </button>

        <button
          className={activeTab === "settings" ? styles.activeTab : ""}
          onClick={() => setActiveTab("settings")}
        >
          Настройки
        </button>
      </nav>

      {activeTab === "overview" && (
        <section className={styles.grid}>
          <Card className={styles.card}>
            <h2>Информация об аккаунте</h2>

            <div className={styles.info}>
              <div>
                <span>Имя</span>
                <strong>{user.name || "Не указано"}</strong>
              </div>

              <div>
                <span>Email</span>
                <strong>{user.email}</strong>
              </div>

              <div>
                <span>Звание</span>
                <strong>{getUserRank(stats.total_weight_kg)}</strong>
              </div>
            </div>
          </Card>

          <Card className={styles.card}>
            <h2>Быстрые действия</h2>

            <div className={styles.actions}>
              <Link to={ROUTES.MAP}>
                <Button fullWidth>Открыть карту</Button>
              </Link>

              <Link to={ROUTES.ARTICLES}>
                <Button variant="secondary" fullWidth>
                  Читать статьи
                </Button>
              </Link>

              <Link to={ROUTES.STATS}>
                <Button variant="secondary" fullWidth>
                  Моя статистика
                </Button>
              </Link>

              <Button variant="ghost" fullWidth onClick={logout}>
                Выйти из аккаунта
              </Button>
            </div>
          </Card>
        </section>
      )}

      {activeTab === "requests" && (
        <section className={styles.requests}>
          <div className={styles.sectionHeader}>
            <h2>Мои заявки</h2>
            <p>
              Здесь отображаются пункты приема, которые вы предложили добавить
              на карту.
            </p>
          </div>

          {requestsError && <ErrorMessage message={requestsError} />}

          {isLoadingRequests ? (
            <Loader />
          ) : requests.length > 0 ? (
            <div className={styles.requestList}>
              {requests.map((request) => (
                <Card key={request.id} className={styles.requestCard}>
                  <div>
                    <span className={styles.requestStatus}>
                      {statusLabels[request.status]}
                    </span>

                    <h3>{request.name}</h3>
                    <p>{request.address}</p>

                    {request.moderator_comment && (
                      <p className={styles.comment}>
                        Комментарий модератора: {request.moderator_comment}
                      </p>
                    )}
                  </div>

                  <span className={styles.date}>
                    {new Date(request.created_at).toLocaleDateString("ru-RU")}
                  </span>
                </Card>
              ))}
            </div>
          ) : (
            <Card className={styles.emptyRequests}>
              <h3>У вас пока нет заявок</h3>
              <p>Вы можете предложить новый пункт приема на странице карты.</p>

              <Link to={ROUTES.MAP}>
                <Button>Добавить точку</Button>
              </Link>
            </Card>
          )}
        </section>
      )}

      {activeTab === "settings" && (
        <section className={`${styles.grid} ${styles.grid_one}`}>
          <Card className={`${styles.card} ${styles.card_center}`}>
            <h2>Настройки профиля</h2>

            {profileError && <ErrorMessage message={profileError} />}

            {profileSuccess && (
              <p className={styles.success}>{profileSuccess}</p>
            )}

            <div className={styles.form}>
              <Input
                label="Имя"
                value={name}
                onChange={(event) => setName(event.target.value)}
                placeholder="Введите имя"
              />

              <Input
                label="Email"
                type="email"
                value={email}
                onChange={(event) => setEmail(event.target.value)}
                placeholder="Введите email"
              />

              <div className={styles.passwordField}>
                <Input
                  label="Текущий пароль"
                  type={showCurrentPassword ? "text" : "password"}
                  value={currentPassword}
                  onChange={(event) => setCurrentPassword(event.target.value)}
                  placeholder="Нужен только при смене пароля"
                  className={styles.inputPassword}
                />

                <button
                  type="button"
                  className={styles.passwordToggleInside}
                  onClick={() => setShowCurrentPassword((value) => !value)}
                >
                  {showCurrentPassword ? (
                    <EyeOff size={18} />
                  ) : (
                    <Eye size={18} />
                  )}
                </button>
              </div>

              <div className={styles.passwordField}>
                <Input
                  label="Новый пароль"
                  type={showNewPassword ? "text" : "password"}
                  value={newPassword}
                  onChange={(event) => setNewPassword(event.target.value)}
                  placeholder="Оставьте пустым, если не меняете пароль"
                  className={styles.inputPassword}
                />

                <button
                  type="button"
                  className={styles.passwordToggleInside}
                  onClick={() => setShowNewPassword((value) => !value)}
                >
                  {showNewPassword ? <EyeOff size={18} /> : <Eye size={18} />}
                </button>
              </div>

              <Button
                fullWidth
                onClick={handleUpdateProfile}
                disabled={isSavingProfile}
              >
                {isSavingProfile ? "Сохранение..." : "Сохранить изменения"}
              </Button>
            </div>
          </Card>
        </section>
      )}
    </div>
  );
}
