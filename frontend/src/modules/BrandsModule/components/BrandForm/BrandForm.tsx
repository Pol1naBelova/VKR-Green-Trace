import { useState } from "react";
import type { FormEvent } from "react";

import { Button, ErrorMessage, Input, Select, Textarea } from "../../../../ui";
import type {
  BrandCategory,
  BrandPayload,
  ContentStatus,
  EcoBrand,
} from "../../types";
import styles from "./BrandForm.module.scss";

type Props = {
  categories: BrandCategory[];
  initialBrand?: EcoBrand | null;
  isLoading: boolean;
  error: string;
  onSubmit: (data: BrandPayload) => Promise<void>;
};

export function BrandForm({
  categories,
  initialBrand,
  isLoading,
  error,
  onSubmit,
}: Props) {
  const isEdit = Boolean(initialBrand);

  const [name, setName] = useState(initialBrand?.name ?? "");
  const [categoryId, setCategoryId] = useState(
    initialBrand?.category_id ? String(initialBrand.category_id) : ""
  );
  const [description, setDescription] = useState(
    initialBrand?.description ?? ""
  );
  const [ecoPolicy, setEcoPolicy] = useState(initialBrand?.eco_policy ?? "");
  const [certifications, setCertifications] = useState(
    initialBrand?.certifications ?? ""
  );
  const [website, setWebsite] = useState(initialBrand?.website ?? "");
  const [logoUrl, setLogoUrl] = useState(initialBrand?.logo_url ?? "");
  const [status, setStatus] = useState<ContentStatus>(
    initialBrand?.status ?? "published"
  );

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();

    await onSubmit({
      name,
      category_id: categoryId ? Number(categoryId) : undefined,
      description,
      eco_policy: ecoPolicy,
      certifications,
      website,
      logo_url: logoUrl,
      status,
    });
  };

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {error && <ErrorMessage message={error} />}

      <Input
        label="Название бренда"
        value={name}
        onChange={(event) => setName(event.target.value)}
        required
      />

      <Select
        label="Категория"
        value={categoryId}
        onChange={(event) => setCategoryId(event.target.value)}
        options={[
          { label: "Без категории", value: "" },
          ...categories.map((category) => ({
            label: category.name,
            value: String(category.id),
          })),
        ]}
      />

      <Textarea
        label="Краткое описание"
        value={description}
        onChange={(event) => setDescription(event.target.value)}
      />

      <Textarea
        label="Экологическая политика"
        value={ecoPolicy}
        onChange={(event) => setEcoPolicy(event.target.value)}
      />

      <Input
        label="Сертификаты"
        value={certifications}
        onChange={(event) => setCertifications(event.target.value)}
        placeholder="Например: FSC, Листок жизни"
      />

      <Input
        label="Сайт"
        value={website}
        onChange={(event) => setWebsite(event.target.value)}
        placeholder="https://example.ru"
      />

      <Input
        label="Ссылка на логотип"
        value={logoUrl}
        onChange={(event) => setLogoUrl(event.target.value)}
      />

      <Select
        label="Статус"
        value={status}
        onChange={(event) => setStatus(event.target.value as ContentStatus)}
        options={[
          { label: "Черновик", value: "draft" },
          { label: "Опубликован", value: "published" },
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
            : "Создать бренд"}
      </Button>
    </form>
  );
}
