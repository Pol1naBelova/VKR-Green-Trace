-- +goose Up
-- +goose StatementBegin

CREATE TABLE waste_effect_factors (
    id BIGSERIAL PRIMARY KEY,
    waste_type_name VARCHAR(100) UNIQUE NOT NULL,
    co2_kg_per_kg NUMERIC(10, 3) NOT NULL DEFAULT 0,
    water_liters_per_kg NUMERIC(12, 2) NOT NULL DEFAULT 0,
    energy_kwh_per_kg NUMERIC(10, 3) NOT NULL DEFAULT 0,
    landfill_kg_per_kg NUMERIC(10, 3) NOT NULL DEFAULT 1,
    recommendation_text TEXT
);

INSERT INTO waste_effect_factors (
    waste_type_name,
    co2_kg_per_kg,
    water_liters_per_kg,
    energy_kwh_per_kg,
    landfill_kg_per_kg,
    recommendation_text
) VALUES
('Макулатура', 1.300, 25.00, 4.100, 1.000, 'Собирайте бумагу и картон отдельно, храните их сухими и складывайте коробки перед сдачей.'),
('Пластик', 1.700, 8.00, 5.800, 1.000, 'Сжимайте бутылки и контейнеры, проверяйте маркировку пластика перед сдачей.'),
('Стекло', 0.315, 2.00, 0.420, 1.000, 'Сдавайте стекло без остатков жидкости и отделяйте его от керамики и хрусталя.'),
('Металл', 4.000, 12.00, 14.000, 1.000, 'Ополаскивайте банки и крышки, сплющивайте алюминиевую тару для экономии места.'),
('Батарейки', 0.650, 5.00, 1.000, 1.000, 'Держите батарейки в отдельной коробке и сдавайте их только в специализированные контейнеры.'),
('Одежда', 3.000, 120.00, 8.000, 1.000, 'Передавайте пригодную одежду на повторное использование, а непригодный текстиль сдавайте отдельно.'),
('Электроника', 2.500, 45.00, 7.500, 1.000, 'Не выбрасывайте электронику в общий мусор, сдавайте ее в пункты приема техники.'),
('Опасные отходы', 0.800, 10.00, 1.200, 1.000, 'Храните опасные отходы отдельно и сдавайте их только в специальные пункты приема.'),
('Тетрапак', 1.100, 6.00, 3.000, 1.000, 'Ополаскивайте и сплющивайте упаковку тетрапак перед сдачей.'),
('Органические отходы', 0.450, 3.00, 0.200, 1.000, 'Компостируйте органику или сдавайте ее отдельно, если рядом есть подходящий пункт.'),
('Шины', 1.900, 6.00, 5.000, 1.000, 'Сдавайте шины через шиномонтажи или специализированные пункты переработки.'),
('Дерево', 0.700, 4.00, 1.600, 1.000, 'Разделяйте чистую древесину и обработанные материалы перед сдачей.'),
('Крышечки', 1.700, 8.00, 5.800, 1.000, 'Собирайте крышечки отдельно, они занимают мало места и хорошо подходят для регулярной сдачи.'),
('Лампочки', 0.600, 5.00, 1.000, 1.000, 'Люминесцентные и энергосберегающие лампы сдавайте только в специальные контейнеры.'),
('Мебель', 0.900, 10.00, 2.000, 1.000, 'Пригодную мебель лучше передавать на повторное использование, а сломанную сдавать раздельно.');

CREATE TABLE recycling_records (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    waste_type_id BIGINT NOT NULL REFERENCES waste_types(id) ON DELETE RESTRICT,
    point_id BIGINT REFERENCES recycling_points(id) ON DELETE SET NULL,
    weight_kg NUMERIC(10, 3) NOT NULL CHECK (weight_kg > 0),
    recorded_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    comment TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_recycling_records_user_id ON recycling_records(user_id);
CREATE INDEX idx_recycling_records_waste_type_id ON recycling_records(waste_type_id);
CREATE INDEX idx_recycling_records_point_id ON recycling_records(point_id);
CREATE INDEX idx_recycling_records_recorded_at ON recycling_records(recorded_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS recycling_records;
DROP TABLE IF EXISTS waste_effect_factors;

-- +goose StatementEnd
