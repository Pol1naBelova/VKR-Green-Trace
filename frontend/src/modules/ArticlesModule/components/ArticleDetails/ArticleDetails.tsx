import { Button } from "../../../../ui";
import type { Article } from "../../types";
import styles from "./ArticleDetails.module.scss";

type Props = {
  article: Article;
  canEdit: boolean;
  onEdit: () => void;
};

const statusLabels: Record<string, string> = {
  draft: "Черновик",
  published: "Опубликовано",
  archived: "Архив",
};

export function ArticleDetails({ article, canEdit, onEdit }: Props) {
  const createdDate = new Date(article.created_at).toLocaleDateString("ru-RU");

  return (
    <div className={styles.details}>
      {article.cover_image_url && (
        <div className={styles.imageBox}>
          <img src={article.cover_image_url} alt={article.title} />
        </div>
      )}

      <div className={styles.meta}>
        <span>{statusLabels[article.status] || article.status}</span>
        <span>{createdDate}</span>
      </div>

      <h2>{article.title}</h2>

      {article.preview_text && (
        <p className={styles.preview}>{article.preview_text}</p>
      )}

      <div className={styles.content}>{article.content}</div>

      {canEdit && (
        <div className={styles.actions}>
          <Button onClick={onEdit}>Редактировать</Button>
        </div>
      )}
    </div>
  );
}