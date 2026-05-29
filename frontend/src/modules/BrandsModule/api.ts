import { apiClient } from "../../api/apiClient";
import type { BrandCategory, BrandPayload, EcoBrand } from "./types";

export async function getBrands(): Promise<EcoBrand[]> {
  const response = await apiClient.get<EcoBrand[]>("/brands");
  return response.data;
}

export async function getBrandCategories(): Promise<BrandCategory[]> {
  const response = await apiClient.get<BrandCategory[]>("/brand-categories");
  return response.data;
}

export async function createBrand(data: BrandPayload): Promise<EcoBrand> {
  const response = await apiClient.post<EcoBrand>("/brands", data);
  return response.data;
}

export async function updateBrand(
  id: number,
  data: BrandPayload
): Promise<EcoBrand> {
  const response = await apiClient.put<EcoBrand>(`/brands/${id}`, data);
  return response.data;
}