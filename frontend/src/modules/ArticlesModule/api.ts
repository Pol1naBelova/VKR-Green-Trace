import { apiClient } from "../../api/apiClient";
import type { Article, CreateArticlePayload } from "./types";

export async function getArticles(): Promise<Article[]> {
  const response = await apiClient.get<Article[]>("/articles");
  return response.data;
}

export async function createArticle(data: CreateArticlePayload): Promise<Article> {
  const response = await apiClient.post<Article>("/articles", data);
  return response.data;
}

export async function updateArticle(
  id: number,
  data: CreateArticlePayload
): Promise<Article> {
  const response = await apiClient.put<Article>(`/articles/${id}`, data);
  return response.data;
}