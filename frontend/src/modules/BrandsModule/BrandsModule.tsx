import { useEffect, useState } from "react";

import { useAuth } from "../../contexts/AuthContext/AuthContext";
import { Button, ErrorMessage, Loader, Modal } from "../../ui";
import {
  createBrand,
  getBrandCategories,
  getBrands,
  updateBrand,
} from "./api";
import { BrandCard } from "./components/BrandCard/BrandCard";
import { BrandDetails } from "./components/BrandDetails/BrandDetails";
import { BrandForm } from "./components/BrandForm/BrandForm";
import type { BrandCategory, BrandPayload, EcoBrand } from "./types";
import styles from "./BrandsModule.module.scss";

type ModalMode = "create" | "view" | "edit" | null;

export function BrandsModule() {
  const { user } = useAuth();

  const [brands, setBrands] = useState<EcoBrand[]>([]);
  const [categories, setCategories] = useState<BrandCategory[]>([]);
  const [selectedBrand, setSelectedBrand] = useState<EcoBrand | null>(null);

  const [searchQuery, setSearchQuery] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("");

  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState("");

  const [modalMode, setModalMode] = useState<ModalMode>(null);
  const [isSaving, setIsSaving] = useState(false);
  const [formError, setFormError] = useState("");

  const canCreate = user?.role === "moderator" || user?.role === "admin";
  const canEdit = canCreate;

  const filteredBrands = brands.filter((brand) => {
    const query = searchQuery.toLowerCase().trim();

    const matchesSearch =
      !query ||
      brand.name.toLowerCase().includes(query) ||
      brand.description?.toLowerCase().includes(query) ||
      brand.eco_policy?.toLowerCase().includes(query) ||
      brand.certifications?.toLowerCase().includes(query);

    const matchesCategory =
      !categoryFilter || String(brand.category_id) === categoryFilter;

    return matchesSearch && matchesCategory;
  });

  const loadData = async () => {
    setIsLoading(true);
    setError("");

    try {
      const [brandsData, categoriesData] = await Promise.all([
        getBrands(),
        getBrandCategories(),
      ]);

      setBrands(brandsData);
      setCategories(categoriesData);
    } catch {
      setError("Не удалось загрузить эко-бренды.");
    } finally {
      setIsLoading(false);
    }
  };

  const handleCreateBrand = async (data: BrandPayload) => {
    setIsSaving(true);
    setFormError("");

    try {
      await createBrand(data);
      setModalMode(null);
      await loadData();
    } catch {
      setFormError("Не удалось создать бренд.");
    } finally {
      setIsSaving(false);
    }
  };

  const handleUpdateBrand = async (data: BrandPayload) => {
    if (!selectedBrand) return;

    setIsSaving(true);
    setFormError("");

    try {
      const updatedBrand = await updateBrand(selectedBrand.id, data);

      setBrands((prev) =>
        prev.map((brand) =>
          brand.id === updatedBrand.id ? updatedBrand : brand
        )
      );

      setSelectedBrand(updatedBrand);
      setModalMode("view");
    } catch {
      setFormError("Не удалось сохранить изменения.");
    } finally {
      setIsSaving(false);
    }
  };

  const openCreateModal = () => {
    setSelectedBrand(null);
    setFormError("");
    setModalMode("create");
  };

  const openViewModal = (brand: EcoBrand) => {
    setSelectedBrand(brand);
    setFormError("");
    setModalMode("view");
  };

  const closeModal = () => {
    setSelectedBrand(null);
    setFormError("");
    setModalMode(null);
  };

  useEffect(() => {
    loadData();
  }, []);

  return (
    <div className={styles.module}>
      <section className={styles.hero}>
        <div>
          <span className={styles.badge}>Каталог ответственных компаний</span>

          <h1>Эко-бренды</h1>

          <p>
            Справочник компаний, которые внедряют экологичные практики,
            используют устойчивые материалы и поддерживают ответственное
            потребление.
          </p>
        </div>

        {canCreate && (
          <Button onClick={openCreateModal}>Добавить бренд</Button>
        )}
      </section>

      <section className={styles.summary}>
        <div>
          <strong>{brands.length}</strong>
          <span>брендов в каталоге</span>
        </div>

        <div>
          <strong>{categories.length}</strong>
          <span>категорий</span>
        </div>

        <div>
          <strong>{filteredBrands.length}</strong>
          <span>найдено по фильтрам</span>
        </div>
      </section>

      <section className={styles.panel}>
        <div className={styles.controls}>
          <input
            className={styles.search}
            placeholder="Поиск по названию, описанию или сертификатам"
            value={searchQuery}
            onChange={(event) => setSearchQuery(event.target.value)}
          />

          <select
            className={styles.select}
            value={categoryFilter}
            onChange={(event) => setCategoryFilter(event.target.value)}
          >
            <option value="">Все категории</option>

            {categories.map((category) => (
              <option key={category.id} value={String(category.id)}>
                {category.name}
              </option>
            ))}
          </select>
        </div>

        {error && <ErrorMessage message={error} />}

        {isLoading ? (
          <Loader />
        ) : filteredBrands.length > 0 ? (
          <div className={styles.grid}>
            {filteredBrands.map((brand) => (
              <BrandCard
                key={brand.id}
                brand={brand}
                onClick={() => openViewModal(brand)}
              />
            ))}
          </div>
        ) : (
          <div className={styles.empty}>
            <h3>Бренды не найдены</h3>
            <p>Попробуйте изменить поисковый запрос или выбрать другую категорию.</p>
          </div>
        )}
      </section>

      <Modal
        title={
          modalMode === "create"
            ? "Создание бренда"
            : modalMode === "edit"
              ? "Редактирование бренда"
              : selectedBrand?.name
        }
        isOpen={modalMode !== null}
        onClose={closeModal}
      >
        {modalMode === "create" && (
          <BrandForm
            categories={categories}
            isLoading={isSaving}
            error={formError}
            onSubmit={handleCreateBrand}
          />
        )}

        {modalMode === "view" && selectedBrand && (
          <BrandDetails
            brand={selectedBrand}
            canEdit={canEdit}
            onEdit={() => {
              setFormError("");
              setModalMode("edit");
            }}
          />
        )}

        {modalMode === "edit" && selectedBrand && (
          <BrandForm
            categories={categories}
            initialBrand={selectedBrand}
            isLoading={isSaving}
            error={formError}
            onSubmit={handleUpdateBrand}
          />
        )}
      </Modal>
    </div>
  );
}