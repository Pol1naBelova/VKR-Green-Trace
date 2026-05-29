export type ArticleStatus = "draft" | "published" | "archived";

export type Article = {
  id: number;
  title: string;
  slug: string;
  content: string;
  preview_text?: string;
  cover_image_url?: string;
  status: ArticleStatus;
  views_count: number;
  published_at?: string;
  created_at: string;
};

export type CreateArticlePayload = {
  title: string;
  slug: string;
  content: string;
  preview_text: string;
  cover_image_url: string;
  status: ArticleStatus;
};