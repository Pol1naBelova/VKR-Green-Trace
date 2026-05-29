import { useState } from "react";
import type { FormEvent } from "react";

import { Button, ErrorMessage, Input, Select, Textarea } from "../../../../ui";
import type { Article, ArticleStatus, CreateArticlePayload } from "../../types";
import styles from "./CreateArticleForm.module.scss";

type Props = {
  isLoading: boolean;
  error: string;
  initialArticle?: Article | null;
  onSubmit: (data: CreateArticlePayload) => Promise<void>;
};

export function CreateArticleForm({
  isLoading,
  error,
  initialArticle,
  onSubmit,
}: Props) {
  const isEdit = Boolean(initialArticle);

  const [title, setTitle] = useState(initialArticle?.title ?? "");
  const [slug, setSlug] = useState(initialArticle?.slug ?? "");
  const [previewText, setPreviewText] = useState(
    initialArticle?.preview_text ?? ""
  );
  const [coverImageUrl, setCoverImageUrl] = useState(
    initialArticle?.cover_image_url ?? ""
  );
  const [content, setContent] = useState(initialArticle?.content ?? "");
  const [status, setStatus] = useState<ArticleStatus>(
    initialArticle?.status ?? "published"
  );

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();

    await onSubmit({
      title,
      slug,
      content,
      preview_text: previewText,
      cover_image_url: coverImageUrl,
      status,
    });
  };

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {error && <ErrorMessage message={error} />}

      <Input
        label="Заголовок"
        value={title}
        onChange={(event) => setTitle(event.target.value)}
        required
      />

      <Input
        label="Slug"
        value={slug}
        onChange={(event) => setSlug(event.target.value)}
        placeholder="example-article"
        required
      />

      <Textarea
        label="Краткое описание"
        value={previewText}
        onChange={(event) => setPreviewText(event.target.value)}
      />

      <Input
        label="Ссылка на изображение"
        value={coverImageUrl}
        onChange={(event) => setCoverImageUrl(event.target.value)}
      />

      <Textarea
        label="Текст статьи"
        value={content}
        onChange={(event) => setContent(event.target.value)}
        required
      />

      <Select
        label="Статус"
        value={status}
        onChange={(event) => setStatus(event.target.value as ArticleStatus)}
        options={[
          { label: "Черновик", value: "draft" },
          { label: "Опубликована", value: "published" },
          { label: "Архив", value: "archived" },
        ]}
      />

      <Button type="submit" fullWidth disabled={isLoading}>
        {isLoading
          ? isEdit
            ? "Сохранение..."
            : "Создание..."
          : isEdit
            ? "Сохранить изменения"
            : "Создать статью"}
      </Button>
    </form>
  );
}
