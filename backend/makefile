DB_DSN=postgres://postgres:superuser@localhost:5432/green_trace?sslmode=disable
IMPORTER=go run ./cmd/csv_importer/main.go
TOKEN=8766149571:AAFWXjSKaS7AINmD3wOIht9fH5I6h32WISk

load-brand-categories:
	$(IMPORTER) \
	-csv ./fixtures/brand_categories.csv \
	-table public.brand_categories \
	-truncate \
	-dsn "$(DB_DSN)"

load-eco-brands:
	$(IMPORTER) \
	-csv ./fixtures/eco_brands.csv \
	-table public.eco_brands \
	-truncate \
	-dsn "$(DB_DSN)"

load-waste-types:
	$(IMPORTER) \
	-csv ./fixtures/waste_types.csv \
	-table public.waste_types \
	-truncate \
	-dsn "$(DB_DSN)"

load-recycling-points:
	$(IMPORTER) \
	-csv ./fixtures/recycling_points.csv \
	-table public.recycling_points \
	-truncate \
	-dsn "$(DB_DSN)"

load-point-waste-types:
	$(IMPORTER) \
	-csv ./fixtures/point_waste_types.csv \
	-table public.point_waste_types \
	-truncate \
	-dsn "$(DB_DSN)"

load-articles:
	$(IMPORTER) \
	-csv ./fixtures/articles.csv \
	-table public.articles \
	-truncate \
	-dsn "$(DB_DSN)"

load-events:
	$(IMPORTER) \
	-csv ./fixtures/events.csv \
	-table public.events \
	-truncate \
	-dsn "$(DB_DSN)"

load-point-requests:
	$(IMPORTER) \
	-csv ./fixtures/point_requests.csv \
	-table public.point_requests \
	-truncate \
	-dsn "$(DB_DSN)"

load-point-request-waste-types:
	$(IMPORTER) \
	-csv ./fixtures/point_request_waste_types.csv \
	-table public.point_request_waste_types \
	-truncate \
	-dsn "$(DB_DSN)"

load-brand-fixtures:
	make load-brand-categories
	make load-eco-brands

load-map-fixtures:
	make load-waste-types
	make load-recycling-points
	make load-point-waste-types
	make load-point-requests
	make load-point-request-waste-types

load-content-fixtures:
	make load-articles
	make load-events

load-fixtures:
	make load-brand-fixtures
	make load-map-fixtures
	make load-content-fixtures

run-api:
	go run ./cmd/app/main.go

run-bot:
	go run ./cmd/bot/main.go -token $(TOKEN) -dsn $(DB_DSN)

run-dev:
	make -j2 run-api run-bot
