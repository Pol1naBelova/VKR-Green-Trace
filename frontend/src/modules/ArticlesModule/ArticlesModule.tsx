import { useEffect, useState } from "react";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { Button, ErrorMessage, Loader, Modal } from "../../ui";
import { ArticleCard } from "./components/ArticleCard/ArticleCard";
import { ArticleDetails } from "./components/ArticleDetails/ArticleDetails";
import { CreateArticleForm } from "./components/CreateArticleForm/CreateArticleForm";
import { createArticle, getArticles, updateArticle } from "./api";
import type { Article, CreateArticlePayload } from "./types";
import styles from "./ArticlesModule.module.scss";

type ModalMode = "create" | "view" | "edit" | null;
type SortBy = "newest" | "oldest";

export function ArticlesModule() {
  const { user } = useAuth();

  const [articles, setArticles] = useState<Article[]>([]);
  const [selectedArticle, setSelectedArticle] = useState<Article | null>(null);

  const [searchQuery, setSearchQuery] = useState("");
  const [sortBy, setSortBy] = useState<SortBy>("newest");

  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  const [modalMode, setModalMode] = useState<ModalMode>(null);
  const [isSaving, setIsSaving] = useState(false);
  const [formError, setFormError] = useState("");

  const canCreate = user?.role === "moderator" || user?.role === "admin";
  const canEdit = canCreate;

  const filteredArticles = articles
    .filter((article) => {
      const query = searchQuery.toLowerCase().trim();

      if (!query) return true;

      return (
        article.title.toLowerCase().includes(query) ||
        article.content.toLowerCase().includes(query) ||
        article.preview_text?.toLowerCase().includes(query)
      );
    })
    .sort((a, b) => {
      const dateA = new Date(a.created_at).getTime();
      const dateB = new Date(b.created_at).getTime();

      return sortBy === "oldest" ? dateA - dateB : dateB - dateA;
    });

  const publishedCount = articles.filter(
    (article) => article.status === "published"
  ).length;

  const loadArticles = async () => {
    setIsLoading(true);
    setError("");

    try {
      const data = await getArticles();
      setArticles(data);
    } catch {
      setError("Не удалось загрузить статьи.");
    } finally {
      setIsLoading(false);
    }
  };

  const handleCreateArticle = async (data: CreateArticlePayload) => {
    setIsSaving(true);
    setFormError("");

    try {
      await createArticle(data);
      setModalMode(null);
      await loadArticles();
    } catch {
      setFormError("Не удалось создать статью.");
    } finally {
      setIsSaving(false);
    }
  };

  const handleUpdateArticle = async (data: CreateArticlePayload) => {
    if (!selectedArticle) return;

    setIsSaving(true);
    setFormError("");

    try {
      const updatedArticle = await updateArticle(selectedArticle.id, data);

      setArticles((prev) =>
        prev.map((article) =>
          article.id === updatedArticle.id ? updatedArticle : article
        )
      );

      setSelectedArticle(updatedArticle);
      setModalMode("view");
    } catch {
      setFormError("Не удалось сохранить изменения.");
    } finally {
      setIsSaving(false);
    }
  };

  const openCreateModal = () => {
    setSelectedArticle(null);
    setFormError("");
    setModalMode("create");
  };

  const openViewModal = (article: Article) => {
    setSelectedArticle(article);
    setFormError("");
    setModalMode("view");
  };

  const closeModal = () => {
    setSelectedArticle(null);
    setFormError("");
    setModalMode(null);
  };

  useEffect(() => {
    loadArticles();
  }, []);

  return (
    <div className={styles.module}>
      <section className={styles.hero}>
        <div>
          <span className={styles.badge}>База экологических материалов</span>

          <h1>Статьи</h1>

          <p>
            Подборка материалов об экологичных привычках, сортировке отходов,
            осознанном потреблении и простых действиях, которые помогают
            снизить личный экологический след.
          </p>
        </div>

        {canCreate && (
          <Button onClick={openCreateModal}>Добавить статью</Button>
        )}
      </section>

      <section className={styles.summary}>
        <div>
          <strong>{articles.length}</strong>
          <span>материалов всего</span>
        </div>

        <div>
          <strong>{publishedCount}</strong>
          <span>опубликованных статей</span>
        </div>

        <div>
          <strong>{filteredArticles.length}</strong>
          <span>найдено по фильтрам</span>
        </div>
      </section>

      <section className={styles.panel}>
        <div className={styles.controls}>
          <input
            className={styles.search}
            placeholder="Поиск по заголовку, описанию или тексту"
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
          />

          <select
            className={styles.select}
            value={sortBy}
            onChange={(event) => setSortBy(event.target.value as SortBy)}
          >
            <option value="newest">Сначала новые</option>
            <option value="oldest">Сначала старые</option>
          </select>
        </div>

        {error && <ErrorMessage message={error} />}

        {isLoading ? (
          <Loader />
        ) : filteredArticles.length > 0 ? (
          <div className={styles.grid}>
            {filteredArticles.map((article) => (
              <ArticleCard
                key={article.id}
                article={article}
                onClick={() => openViewModal(article)}
              />
            ))}
          </div>
        ) : (
          <div className={styles.empty}>
            <h3>Статьи не найдены</h3>
            <p>Попробуйте изменить поисковый запрос или сортировку.</p>
          </div>
        )}
      </section>

      <Modal
        title={
          modalMode === "create"
            ? "Создание статьи"
            : modalMode === "edit"
              ? "Редактирование статьи"
              : selectedArticle?.title
        }
        isOpen={modalMode !== null}
        onClose={closeModal}
      >
        {modalMode === "create" && (
          <CreateArticleForm
            isLoading={isSaving}
            error={formError}
            onSubmit={handleCreateArticle}
          />
        )}

        {modalMode === "view" && selectedArticle && (
          <ArticleDetails
            article={selectedArticle}
            canEdit={canEdit}
            onEdit={() => {
              setFormError("");
              setModalMode("edit");
            }}
          />
        )}

        {modalMode === "edit" && selectedArticle && (
          <CreateArticleForm
            initialArticle={selectedArticle}
            isLoading={isSaving}
            error={formError}
            onSubmit={handleUpdateArticle}
          />
        )}
      </Modal>
    </div>
  );
}