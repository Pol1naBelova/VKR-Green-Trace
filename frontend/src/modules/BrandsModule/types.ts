export type ContentStatus = "draft" | "published" | "archived";

export type BrandCategory = {
  id: number;
  name: string;
  description: string;
};

export type EcoBrand = {
  id: number;
  name: string;
  category_id?: number;
  description: string;
  eco_policy: string;
  certifications: string;
  website: string;
  logo_url: string;
  status: ContentStatus;
  created_at: string;
  category?: BrandCategory;
};

export type BrandPayload = {
  name: string;
  category_id?: number;
  description: string;
  eco_policy: string;
  certifications: string;
  website: string;
  logo_url: string;
  status: ContentStatus;
};