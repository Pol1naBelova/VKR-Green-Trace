import { Link } from "react-router-dom";

import { useState } from "react";
import type { FormEvent } from "react";
import { ErrorMessage } from "../../ui";
import { createFeedback } from "../../modules/FeedbackModule/api";
import { Button, Card, Input, Textarea } from "../../ui";
import { ROUTES } from "../../utils/routes";
import heroImage from "../../assets/hero.png";
import styles from "./HomePage.module.scss";

export function HomePage() {
  const [feedbackName, setFeedbackName] = useState("");
const [feedbackEmail, setFeedbackEmail] = useState("");
const [feedbackMessage, setFeedbackMessage] = useState("");
const [feedbackError, setFeedbackError] = useState("");
const [feedbackSuccess, setFeedbackSuccess] = useState("");
const [isFeedbackSending, setIsFeedbackSending] = useState(false);

const handleFeedbackSubmit = async (event: FormEvent) => {
  event.preventDefault();

  setFeedbackError("");
  setFeedbackSuccess("");
  setIsFeedbackSending(true);

  try {
    await createFeedback({
      name: feedbackName,
      email: feedbackEmail,
      message: feedbackMessage,
    });

    setFeedbackName("");
    setFeedbackEmail("");
    setFeedbackMessage("");
    setFeedbackSuccess("Спасибо! Ваше обращение отправлено.");
  } catch {
    setFeedbackError("Не удалось отправить обращение.");
  } finally {
    setIsFeedbackSending(false);
  }
};
  return (
    <div className={styles.page}>
      <section className={styles.hero}>
        <div className={styles.heroContent}>
          <span className={styles.badge}>Цифровой экологический помощник</span>

          <h1>Зеленый след</h1>

          <p>
            Помогаем находить пункты приема вторсырья, экологические события,
            полезные статьи и бренды с ответственным подходом к природе.
          </p>

          <div className={styles.actions}>
            <Link to={ROUTES.MAP}>
              <Button>Найти пункт приема</Button>
            </Link>

            <Link to={ROUTES.ARTICLES}>
              <Button variant="secondary">Читать статьи</Button>
            </Link>
          </div>
        </div>

        <div className={styles.heroVisual}>
          <img src={heroImage} alt="" className={styles.heroImage} />

          <div className={styles.visualHeader}>
            <div>
              <h2>Экологичные действия каждый день</h2>
            </div>
          </div>

          <div className={styles.visualList}>
            <div>
              <span>♻️</span>
              <p>
                <strong>Сдавайте отходы</strong>
                Находите ближайшие пункты приема на карте
              </p>
            </div>

            <div>
              <span>📅</span>
              <p>
                <strong>Участвуйте в событиях</strong>
                Следите за субботниками, лекциями и эко-акциями
              </p>
            </div>

            <div>
              <span>🏷️</span>
              <p>
                <strong>Выбирайте бренды</strong>
                Изучайте компании с ответственным подходом
              </p>
            </div>
          </div>
        </div>
      </section>

      <section className={styles.routeSection}>
        <div className={styles.routeCard}>
          <h2>Ваш экологичный маршрут</h2>

          <div className={styles.routeMap}>
            <svg
              className={styles.routeSvg}
              viewBox="0 0 900 260"
              preserveAspectRatio="none"
            >
              <path
                d="M90 170 C 190 250, 260 80, 390 140 S 610 105, 710 165 S 790 150, 830 105"
                fill="none"
                stroke="currentColor"
                strokeWidth="6"
                strokeLinecap="round"
                strokeDasharray="14 16"
              />
            </svg>

            <div className={`${styles.routePoint} ${styles.routePointOne}`}>
              ♻️
            </div>

            <div className={`${styles.routePoint} ${styles.routePointTwo}`}>
              📍
            </div>

            <div className={`${styles.routePoint} ${styles.routePointThree}`}>
              🌱
            </div>
          </div>

          <div className={styles.routeCards}>
            <div>
              <span>📍</span>
              <p>
                <strong>Ближайшая точка</strong>
                800 м от вас
              </p>
            </div>

            <div>
              <span>📅</span>
              <p>
                <strong>Событие рядом</strong>
                Субботник в выходные
              </p>
            </div>

            <div>
              <span>🏷️</span>
              <p>
                <strong>Эко-бренды</strong>
                Подборка компаний
              </p>
            </div>
          </div>

          <div className={styles.routeBenefits}>
            <div>
              <span>🍃</span>
              <p>
                <strong>Эко-привычки</strong>
                Маленькие шаги — большие изменения
              </p>
            </div>

            <div>
              <span>💚</span>
              <p>
                <strong>Забота о природе</strong>
                Каждое действие имеет значение
              </p>
            </div>

            <div>
              <span>👥</span>
              <p>
                <strong>Сообщество</strong>
                Вместе проще менять привычки
              </p>
            </div>
          </div>
        </div>
      </section>

      <section className={styles.section}>
        <div className={styles.sectionHeader}>
          <h2>Что можно делать в приложении</h2>
          <p>Все основные инструменты собраны в одном веб-приложении.</p>
        </div>

        <div className={styles.features}>
          <Card className={styles.feature}>
            <span>🗺️</span>
            <h3>Искать пункты приема</h3>
            <p>
              Фильтруйте точки по типам отходов и находите удобные места на карте.
            </p>
          </Card>

          <Card className={styles.feature}>
            <span>➕</span>
            <h3>Добавлять новые точки</h3>
            <p>Предлагайте новые пункты приема через заявку на модерацию.</p>
          </Card>

          <Card className={styles.feature}>
            <span>📅</span>
            <h3>Следить за событиями</h3>
            <p>Находите лекции, субботники, фестивали и акции рядом с собой.</p>
          </Card>

          <Card className={styles.feature}>
            <span>🏷️</span>
            <h3>Изучать эко-бренды</h3>
            <p>Смотрите компании, которые поддерживают устойчивое потребление.</p>
          </Card>
        </div>
      </section>

      <section className={styles.howItWorks}>
        <div>
          <h2>Как это работает</h2>
          <p>
            Пользователь открывает карту, выбирает нужный тип отходов, находит
            ближайший пункт приема или предлагает новую точку.
          </p>
        </div>

        <div className={styles.steps}>
          <div>
            <strong>01</strong>
            <span>Выберите тип отходов</span>
          </div>

          <div>
            <strong>02</strong>
            <span>Найдите точку на карте</span>
          </div>

          <div>
            <strong>03</strong>
            <span>Добавьте новую точку при необходимости</span>
          </div>

          <div>
            <strong>04</strong>
            <span>Следите за статьями и событиями</span>
          </div>
        </div>
      </section>

      <section className={styles.faq}>
        <div className={styles.sectionHeader}>
          <h2>Часто задаваемые вопросы</h2>
          <p>Коротко о том, как пользоваться сервисом.</p>
        </div>

        <div className={styles.faqList}>
          <details>
            <summary>Можно ли добавить новый пункт приема?</summary>
            <p>Да. Пользователь может отправить заявку, а модератор проверит данные.</p>
          </details>

          <details>
            <summary>Почему точка не появляется сразу?</summary>
            <p>
              Все пользовательские заявки проходят модерацию, чтобы карта
              оставалась точной.
            </p>
          </details>

          <details>
            <summary>Нужна ли регистрация?</summary>
            <p>
              Для просмотра карты регистрация не нужна. Для добавления точек
              требуется аккаунт.
            </p>
          </details>
        </div>
      </section>

      <section className={styles.feedback}>
        <div>
          <h2>Есть предложение?</h2>
          <p>
            Напишите нам, если хотите предложить идею, сообщить об ошибке или
            добавить важную экологическую инициативу.
          </p>
        </div>

        <Card className={styles.formCard}>
  <form className={styles.feedbackForm} onSubmit={handleFeedbackSubmit}>
    {feedbackError && <ErrorMessage message={feedbackError} />}

    {feedbackSuccess && (
      <div className={styles.success}>{feedbackSuccess}</div>
    )}

    <Input
      label="Ваше имя"
      placeholder="Введите имя"
      value={feedbackName}
      onChange={(event) => setFeedbackName(event.target.value)}
      required
    />

    <Input
      label="Email"
      type="email"
      placeholder="example@mail.ru"
      value={feedbackEmail}
      onChange={(event) => setFeedbackEmail(event.target.value)}
    />

    <Textarea
      label="Сообщение"
      placeholder="Опишите предложение"
      value={feedbackMessage}
      onChange={(event) => setFeedbackMessage(event.target.value)}
      required
    />

    <Button fullWidth disabled={isFeedbackSending}>
      {isFeedbackSending ? "Отправка..." : "Отправить"}
    </Button>
  </form>
</Card>
      </section>
    </div>
  );
}
