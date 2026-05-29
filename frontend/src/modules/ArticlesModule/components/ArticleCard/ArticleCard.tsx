import type { Article } from "../../types";
import { Card } from "../../../../ui";
import styles from "./ArticleCard.module.scss";

type Props = {
  article: Article;
  onClick: () => void;
};

const statusLabels: Record<string, string> = {
  draft: "Черновик",
  published: "Опубликовано",
  archived: "Архив",
};

export function ArticleCard({ article, onClick }: Props) {
  const createdDate = new Date(article.created_at).toLocaleDateString("ru-RU");

  return (
    <button className={styles.button} onClick={onClick} type="button">
      <Card className={styles.card}>
        <div className={styles.top}>
          <span className={styles.status}>
            {statusLabels[article.status] || article.status}
          </span>

          <span className={styles.date}>{createdDate}</span>
        </div>

        <h3>{article.title}</h3>

        {article.preview_text && <p>{article.preview_text}</p>}

        <div className={styles.bottom}>
          <span>Материал</span>
          <strong>Открыть →</strong>
        </div>
      </Card>
    </button>
  );
}