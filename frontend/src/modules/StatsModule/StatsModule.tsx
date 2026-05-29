import { useEffect, useMemo, useState } from "react";
import type { FormEvent } from "react";
import { Link } from "react-router-dom";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import {
  Button,
  Card,
  ErrorMessage,
  Input,
  Loader,
  Select,
  Textarea,
} from "../../ui";
import { getWasteTypes } from "../PointsModule/api";
import type { WasteType } from "../PointsModule/types";
import { ROUTES } from "../../utils/routes";
import { formatWasteTypeLabel } from "../../utils/wasteTypes";
import {
  createRecyclingRecord,
  deleteRecyclingRecord,
  getRecommendations,
  getRecyclingStats,
} from "./api";
import type {
  MonthlyStat,
  Recommendation,
  RecyclingStats,
  WasteTypeStat,
} from "./types";
import styles from "./StatsModule.module.scss";

type Rank = {
  title: string;
  threshold: number;
  accent: string;
};

type Achievement = {
  title: string;
  description: string;
  isUnlocked: boolean;
};

type Mission = {
  title: string;
  description: string;
  progress: number;
  target: number;
};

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

const priorityLabels: Record<Recommendation["priority"], string> = {
  high: "Важно",
  medium: "Полезно",
  low: "Поддерживать",
};

const ranks: Rank[] = [
  { title: "Новичок", threshold: 0, accent: "leaf" },
  { title: "Сортировщик", threshold: 5, accent: "mint" },
  { title: "Эко-навигатор", threshold: 15, accent: "sky" },
  { title: "Хранитель района", threshold: 35, accent: "gold" },
  { title: "Герой переработки", threshold: 75, accent: "violet" },
  { title: "Легенда Зеленого следа", threshold: 150, accent: "ember" },
];

function todayInputValue() {
  return new Date().toISOString().slice(0, 10);
}

function formatMonth(month: string) {
  const [year, monthIndex] = month.split("-");
  return new Date(Number(year), Number(monthIndex) - 1).toLocaleDateString(
    "ru-RU",
    {
      month: "short",
      year: "numeric",
    }
  );
}

function formatNumber(value: number) {
  return new Intl.NumberFormat("ru-RU", {
    maximumFractionDigits: 2,
  }).format(value);
}

function clamp(value: number, min: number, max: number) {
  return Math.min(max, Math.max(min, value));
}

function getRank(totalWeightKg: number) {
  const currentIndex = ranks.reduce((result, rank, index) => {
    return totalWeightKg >= rank.threshold ? index : result;
  }, 0);

  const current = ranks[currentIndex];
  const next = ranks[currentIndex + 1] ?? null;
  const previousThreshold = current.threshold;
  const nextThreshold = next?.threshold ?? current.threshold;
  const progress = next
    ? ((totalWeightKg - previousThreshold) /
        (nextThreshold - previousThreshold)) *
      100
    : 100;

  return {
    current,
    next,
    progress: clamp(progress, 0, 100),
    remainingKg: next ? Math.max(0, next.threshold - totalWeightKg) : 0,
  };
}

function getStars(stats: RecyclingStats) {
  return Math.min(
    5,
    Math.floor(stats.total_weight_kg / 5) + Math.floor(stats.records_count / 3)
  );
}

function hasWasteType(stats: RecyclingStats, names: string[]) {
  const normalized = names.map((name) => name.toLowerCase());

  return stats.by_waste_type.some((item) =>
    normalized.includes(item.waste_type.toLowerCase())
  );
}

function getAchievements(stats: RecyclingStats): Achievement[] {
  return [
    {
      title: "Первый килограмм",
      description: "Зафиксировать 1 кг переработанных отходов",
      isUnlocked: stats.total_weight_kg >= 1,
    },
    {
      title: "Стабильный трекер",
      description: "Добавить 5 записей учета",
      isUnlocked: stats.records_count >= 5,
    },
    {
      title: "Разнообразный сбор",
      description: "Сдать 3 разных типа отходов",
      isUnlocked: stats.by_waste_type.length >= 3,
    },
    {
      title: "CO2 saver",
      description: "Сэкономить 25 кг CO2",
      isUnlocked: stats.effect.co2_saved_kg >= 25,
    },
    {
      title: "Опасное отдельно",
      description: "Учесть батарейки, лампочки или электронику",
      isUnlocked: hasWasteType(stats, ["Батарейки", "Лампочки", "Электроника"]),
    },
    {
      title: "Водный баланс",
      description: "Сэкономить 500 литров воды",
      isUnlocked: stats.effect.water_saved_liters >= 500,
    },
  ];
}

function getMissions(stats: RecyclingStats): Mission[] {
  return [
    {
      title: "Добраться до 10 кг",
      description: "Первый сильный рубеж в личной статистике",
      progress: stats.total_weight_kg,
      target: 10,
    },
    {
      title: "Собрать 3 категории",
      description: "Добавьте разные типы отходов для более устойчивой привычки",
      progress: stats.by_waste_type.length,
      target: 3,
    },
    {
      title: "Пять полезных действий",
      description: "Ведите учет регулярно, а не разово",
      progress: stats.records_count,
      target: 5,
    },
  ];
}

export function StatsModule() {
  const { isAuth } = useAuth();

  const [stats, setStats] = useState<RecyclingStats>(emptyStats);
  const [recommendations, setRecommendations] = useState<Recommendation[]>([]);
  const [wasteTypes, setWasteTypes] = useState<WasteType[]>([]);

  const [wasteTypeId, setWasteTypeId] = useState("");
  const [weightKg, setWeightKg] = useState("");
  const [recordedAt, setRecordedAt] = useState(todayInputValue);
  const [comment, setComment] = useState("");

  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState("");
  const [formError, setFormError] = useState("");
  const [successMessage, setSuccessMessage] = useState("");

  const wasteTypeOptions = useMemo(
    () => [
      { label: "Выберите тип отходов", value: "" },
      ...wasteTypes.map((type) => ({
        label: formatWasteTypeLabel(type),
        value: String(type.id),
      })),
    ],
    [wasteTypes]
  );

  const maxWasteTypeWeight = Math.max(
    1,
    ...stats.by_waste_type.map((item) => item.weight_kg)
  );

  const maxMonthlyWeight = Math.max(
    1,
    ...stats.by_month.map((item) => item.weight_kg)
  );

  const rank = getRank(stats.total_weight_kg);
  const stars = getStars(stats);
  const achievements = getAchievements(stats);
  const unlockedAchievements = achievements.filter((item) => item.isUnlocked);
  const missions = getMissions(stats);

  const fetchDashboard = async () => {
    const [statsData, recommendationsData, wasteTypesData] = await Promise.all([
      getRecyclingStats(),
      getRecommendations(),
      getWasteTypes(),
    ]);

    return {
      statsData,
      recommendationsData,
      wasteTypesData,
    };
  };

  const applyDashboardData = (
    statsData: RecyclingStats,
    recommendationsData: Recommendation[],
    wasteTypesData: WasteType[]
  ) => {
    setStats(statsData);
    setRecommendations(recommendationsData);
    setWasteTypes(wasteTypesData);
  };

  const loadDashboard = async () => {
    setIsLoading(true);
    setError("");

    try {
      const data = await fetchDashboard();
      applyDashboardData(
        data.statsData,
        data.recommendationsData,
        data.wasteTypesData
      );
    } catch {
      setError("Не удалось загрузить статистику переработки.");
    } finally {
      setIsLoading(false);
    }
  };

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();

    const parsedWasteTypeId = Number(wasteTypeId);
    const parsedWeight = Number(weightKg.replace(",", "."));

    if (!parsedWasteTypeId) {
      setFormError("Выберите тип отходов.");
      return;
    }

    if (!Number.isFinite(parsedWeight) || parsedWeight <= 0) {
      setFormError("Укажите вес больше нуля.");
      return;
    }

    setIsSaving(true);
    setFormError("");
    setSuccessMessage("");

    try {
      await createRecyclingRecord({
        waste_type_id: parsedWasteTypeId,
        weight_kg: parsedWeight,
        recorded_at: new Date(`${recordedAt}T12:00:00`).toISOString(),
        comment,
      });

      setWeightKg("");
      setComment("");
      setSuccessMessage("Запись добавлена, статистика обновлена.");
      await loadDashboard();
    } catch {
      setFormError("Не удалось добавить запись. Проверьте данные.");
    } finally {
      setIsSaving(false);
    }
  };

  const handleDelete = async (id: number) => {
    setError("");

    try {
      await deleteRecyclingRecord(id);
      await loadDashboard();
    } catch {
      setError("Не удалось удалить запись.");
    }
  };

  useEffect(() => {
    if (!isAuth) return;

    let isActive = true;

    fetchDashboard()
      .then((data) => {
        if (!isActive) return;

        applyDashboardData(
          data.statsData,
          data.recommendationsData,
          data.wasteTypesData
        );
      })
      .catch(() => {
        if (!isActive) return;

        setError("Не удалось загрузить статистику переработки.");
      })
      .finally(() => {
        if (!isActive) return;

        setIsLoading(false);
      });

    return () => {
      isActive = false;
    };
  }, [isAuth]);

  if (!isAuth) {
    return (
      <div className={styles.module}>
        <Card className={styles.authCard}>
          <h1>Персональная статистика</h1>
          <p>Войдите в систему, чтобы учитывать переработанные отходы.</p>

          <Link to={ROUTES.LOGIN}>
            <Button>Войти</Button>
          </Link>
        </Card>
      </div>
    );
  }

  return (
    <div className={styles.module}>
      <section className={styles.hero}>
        <div>
          <span className={styles.badge}>Личный экологический трекер</span>
          <h1>Статистика переработки</h1>
          <p>
            Фиксируйте сданные отходы, отслеживайте экологический эффект и
            получайте рекомендации по снижению личного следа.
          </p>
        </div>

        <div className={styles.rankHero}>
          <span className={styles.rankEyebrow}>Текущий ранг</span>
          <strong>{rank.current.title}</strong>

          <div className={styles.stars} aria-label={`${stars} звезд из 5`}>
            {Array.from({ length: 5 }).map((_, index) => (
              <span
                key={index}
                className={index < stars ? styles.starActive : ""}
              >
                ★
              </span>
            ))}
          </div>

          <div className={styles.rankProgress}>
            <div>
              <span>Прогресс</span>
              <strong>{Math.round(rank.progress)}%</strong>
            </div>
            <div className={styles.rankTrack}>
              <div
                className={styles.rankFill}
                style={{ width: `${rank.progress}%` }}
              />
            </div>
          </div>

          {rank.next ? (
            <p>Еще {formatNumber(rank.remainingKg)} кг до звания «{rank.next.title}»</p>
          ) : (
            <p>Максимальное звание открыто</p>
          )}
        </div>
      </section>

      {error && <ErrorMessage message={error} />}

      {isLoading ? (
        <Loader />
      ) : (
        <>
          <section className={styles.summary}>
            <div>
              <strong>{formatNumber(stats.total_weight_kg)}</strong>
              <span>кг переработано</span>
            </div>

            <div>
              <strong>{formatNumber(stats.effect.co2_saved_kg)}</strong>
              <span>кг CO2 сэкономлено</span>
            </div>

            <div>
              <strong>{formatNumber(stats.effect.water_saved_liters)}</strong>
              <span>литров воды</span>
            </div>

            <div>
              <strong>{formatNumber(stats.effect.energy_saved_kwh)}</strong>
              <span>кВт⋅ч энергии</span>
            </div>
          </section>

          <section className={styles.gameGrid}>
            <Card className={styles.levelCard}>
              <div className={styles.levelHeader}>
                <div>
                  <span>Звание</span>
                  <h2>{rank.current.title}</h2>
                </div>

                <div className={styles.levelMedal} data-accent={rank.current.accent}>
                  {unlockedAchievements.length}
                </div>
              </div>

              <div className={styles.levelStats}>
                <div>
                  <strong>{stars}/5</strong>
                  <span>звездный рейтинг</span>
                </div>
                <div>
                  <strong>{unlockedAchievements.length}/{achievements.length}</strong>
                  <span>достижений</span>
                </div>
              </div>
            </Card>

            <Card className={styles.missionsCard}>
              <div className={styles.sectionTop}>
                <h2>Ближайшие задания</h2>
                <span>{missions.length}</span>
              </div>

              <div className={styles.missionList}>
                {missions.map((mission) => {
                  const progress = clamp(
                    (mission.progress / mission.target) * 100,
                    0,
                    100
                  );

                  return (
                    <div key={mission.title} className={styles.missionItem}>
                      <div>
                        <strong>{mission.title}</strong>
                        <span>{mission.description}</span>
                      </div>

                      <div className={styles.missionMeter}>
                        <div
                          className={styles.missionFill}
                          style={{ width: `${progress}%` }}
                        />
                      </div>
                    </div>
                  );
                })}
              </div>
            </Card>
          </section>

          <section className={styles.achievements}>
            <div className={styles.sectionTop}>
              <div>
                <span className={styles.badge}>Коллекция</span>
                <h2>Достижения</h2>
              </div>

              <strong>{unlockedAchievements.length}/{achievements.length}</strong>
            </div>

            <div className={styles.achievementGrid}>
              {achievements.map((achievement) => (
                <div
                  key={achievement.title}
                  className={[
                    styles.achievement,
                    achievement.isUnlocked ? styles.achievementUnlocked : "",
                  ].join(" ")}
                >
                  <div className={styles.achievementIcon}>
                    {achievement.isUnlocked ? "★" : "☆"}
                  </div>
                  <strong>{achievement.title}</strong>
                  <span>{achievement.description}</span>
                </div>
              ))}
            </div>
          </section>

          <section className={styles.layout}>
            <Card className={styles.formCard}>
              <h2>Добавить переработку</h2>

              <form onSubmit={handleSubmit} className={styles.form}>
                <Select
                  label="Тип отходов"
                  value={wasteTypeId}
                  options={wasteTypeOptions}
                  onChange={(event) => setWasteTypeId(event.target.value)}
                />

                <Input
                  label="Вес, кг"
                  type="number"
                  min="0.01"
                  step="0.01"
                  value={weightKg}
                  onChange={(event) => setWeightKg(event.target.value)}
                />

                <Input
                  label="Дата сдачи"
                  type="date"
                  value={recordedAt}
                  onChange={(event) => setRecordedAt(event.target.value)}
                />

                <Textarea
                  label="Комментарий"
                  rows={4}
                  value={comment}
                  onChange={(event) => setComment(event.target.value)}
                />

                {formError && <ErrorMessage message={formError} />}
                {successMessage && (
                  <div className={styles.success}>{successMessage}</div>
                )}

                <Button type="submit" disabled={isSaving} fullWidth>
                  {isSaving ? "Сохраняем..." : "Добавить запись"}
                </Button>
              </form>
            </Card>

            <Card className={styles.effectCard}>
              <h2>Экологический эффект</h2>

              <div className={styles.effectGrid}>
                <div>
                  <span>Снижение выбросов</span>
                  <strong>{formatNumber(stats.effect.co2_saved_kg)} кг CO₂e</strong>
                </div>

                <div>
                  <span>Экономия энергии</span>
                  <strong>{formatNumber(stats.effect.energy_saved_kwh)} кВт⋅ч</strong>
                </div>

                <div>
                  <span>Не попало на полигон</span>
                  <strong>{formatNumber(stats.effect.landfill_saved_kg)} кг</strong>
                </div>

                <div>
                  <span>Экономия воды</span>
                  <strong>{formatNumber(stats.effect.water_saved_liters)} л</strong>
                </div>
              </div>

              <div className={styles.note}>
                Экологический эффект считается по типу отходов и введенному
                весу. Количество записей вынесено в личную статистику.
              </div>
            </Card>
          </section>

          <section className={styles.analytics}>
            <Card className={styles.chartCard}>
              <h2>По типам отходов</h2>

              {stats.by_waste_type.length > 0 ? (
                <div className={styles.barList}>
                  {stats.by_waste_type.map((item: WasteTypeStat) => (
                    <div key={item.waste_type_id} className={styles.barRow}>
                      <div className={styles.barHeader}>
                        <span>{item.waste_type}</span>
                        <strong>{formatNumber(item.weight_kg)} кг</strong>
                      </div>

                      <div className={styles.barTrack}>
                        <div
                          className={styles.barFill}
                          style={{
                            width: `${Math.max(
                              6,
                              (item.weight_kg / maxWasteTypeWeight) * 100
                            )}%`,
                          }}
                        />
                      </div>
                    </div>
                  ))}
                </div>
              ) : (
                <p className={styles.empty}>Пока нет данных для графика.</p>
              )}
            </Card>

            <Card className={styles.chartCard}>
              <h2>Динамика по месяцам</h2>

              {stats.by_month.length > 0 ? (
                <div className={styles.monthChart}>
                  {stats.by_month.map((item: MonthlyStat) => (
                    <div key={item.month} className={styles.monthColumn}>
                      <div
                        className={styles.monthBar}
                        style={{
                          height: `${Math.max(
                            12,
                            (item.weight_kg / maxMonthlyWeight) * 160
                          )}px`,
                        }}
                      />
                      <strong>{formatNumber(item.weight_kg)}</strong>
                      <span>{formatMonth(item.month)}</span>
                    </div>
                  ))}
                </div>
              ) : (
                <p className={styles.empty}>Добавьте первую запись.</p>
              )}
            </Card>
          </section>

          <section className={styles.bottomGrid}>
            <Card className={styles.recordsCard}>
              <h2>Последние записи</h2>

              {stats.recent_records.length > 0 ? (
                <div className={styles.recordList}>
                  {stats.recent_records.map((record) => (
                    <div key={record.id} className={styles.recordItem}>
                      <div>
                        <strong>{record.waste_type}</strong>
                        <span>
                          {formatNumber(record.weight_kg)} кг ·{" "}
                          {new Date(record.recorded_at).toLocaleDateString(
                            "ru-RU"
                          )}
                        </span>
                      </div>

                      <button
                        type="button"
                        onClick={() => handleDelete(record.id)}
                      >
                        Удалить
                      </button>
                    </div>
                  ))}
                </div>
              ) : (
                <p className={styles.empty}>Записей пока нет.</p>
              )}
            </Card>

            <Card className={styles.recommendationsCard}>
              <h2>Рекомендации</h2>

              <div className={styles.recommendations}>
                {recommendations.map((item) => (
                  <div key={item.title} className={styles.recommendation}>
                    <span>{priorityLabels[item.priority]}</span>
                    <h3>{item.title}</h3>
                    <p>{item.description}</p>
                  </div>
                ))}
              </div>
            </Card>
          </section>
        </>
      )}
    </div>
  );
}
