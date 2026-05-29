-- +goose Up
-- +goose StatementBegin

CREATE TYPE user_role AS ENUM ('user', 'moderator', 'admin');

CREATE TYPE point_status AS ENUM ('active', 'inactive');

CREATE TYPE request_type AS ENUM ('create', 'update', 'delete');

CREATE TYPE request_status AS ENUM ('pending', 'approved', 'rejected', 'needs_revision');

CREATE TYPE content_status AS ENUM ('draft', 'published', 'archived');

CREATE TYPE event_status AS ENUM ('upcoming', 'ongoing', 'completed', 'cancelled');

CREATE TYPE event_type AS ENUM ('collection', 'festival', 'lecture', 'cleanup', 'other');

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    name VARCHAR(255),
    role user_role NOT NULL DEFAULT 'user',
    telegram_id BIGINT UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE waste_types (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    icon VARCHAR(255)
);

CREATE TABLE recycling_points (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    address TEXT NOT NULL,
    latitude NUMERIC(10, 7) NOT NULL,
    longitude NUMERIC(10, 7) NOT NULL,
    work_schedule TEXT,
    contacts TEXT,
    description TEXT,
    status point_status NOT NULL DEFAULT 'active',
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE point_waste_types (
    point_id BIGINT NOT NULL REFERENCES recycling_points(id) ON DELETE CASCADE,
    waste_type_id BIGINT NOT NULL REFERENCES waste_types(id) ON DELETE CASCADE,
    PRIMARY KEY (point_id, waste_type_id)
);

CREATE TABLE point_requests (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    moderator_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    request_type request_type NOT NULL,
    point_id BIGINT REFERENCES recycling_points(id) ON DELETE SET NULL,
    name VARCHAR(255) NOT NULL,
    address TEXT NOT NULL,
    latitude NUMERIC(10, 7) NOT NULL,
    longitude NUMERIC(10, 7) NOT NULL,
    work_schedule TEXT,
    contacts TEXT,
    description TEXT,
    status request_status NOT NULL DEFAULT 'pending',
    moderator_comment TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    moderated_at TIMESTAMP
);

CREATE TABLE point_request_waste_types (
    request_id BIGINT NOT NULL REFERENCES point_requests(id) ON DELETE CASCADE,
    waste_type_id BIGINT NOT NULL REFERENCES waste_types(id) ON DELETE CASCADE,
    PRIMARY KEY (request_id, waste_type_id)
);

CREATE TABLE brand_categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(150) UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE eco_brands (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category_id BIGINT REFERENCES brand_categories(id) ON DELETE SET NULL,
    description TEXT,
    eco_policy TEXT,
    certifications TEXT,
    website VARCHAR(255),
    logo_url VARCHAR(255),
    status content_status NOT NULL DEFAULT 'published',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE article_categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(150) UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE articles (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    content TEXT NOT NULL,
    preview_text TEXT,
    cover_image_url VARCHAR(255),
    category_id BIGINT REFERENCES article_categories(id) ON DELETE SET NULL,
    author_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    status content_status NOT NULL DEFAULT 'draft',
    views_count INTEGER NOT NULL DEFAULT 0,
    published_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tags (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    slug VARCHAR(100) UNIQUE NOT NULL
);

CREATE TABLE article_tags (
    article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    tag_id BIGINT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (article_id, tag_id)
);

CREATE TABLE events (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    event_type event_type NOT NULL DEFAULT 'other',
    address TEXT,
    latitude NUMERIC(10, 7),
    longitude NUMERIC(10, 7),
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP,
    organizer VARCHAR(255),
    status event_status NOT NULL DEFAULT 'upcoming',
    created_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE event_subscriptions (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    reminder_before_day_sent BOOLEAN NOT NULL DEFAULT FALSE,
    reminder_before_hour_sent BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, event_id)
);

CREATE TABLE favorite_points (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    point_id BIGINT NOT NULL REFERENCES recycling_points(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, point_id)
);

CREATE TABLE favorite_articles (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    article_id BIGINT NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, article_id)
);

CREATE TABLE eco_tips (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255),
    content TEXT NOT NULL,
    category VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_telegram_id ON users(telegram_id);

CREATE INDEX idx_recycling_points_status ON recycling_points(status);
CREATE INDEX idx_recycling_points_coordinates ON recycling_points(latitude, longitude);
CREATE INDEX idx_recycling_points_created_by ON recycling_points(created_by);

CREATE INDEX idx_point_requests_user_id ON point_requests(user_id);
CREATE INDEX idx_point_requests_moderator_id ON point_requests(moderator_id);
CREATE INDEX idx_point_requests_status ON point_requests(status);
CREATE INDEX idx_point_requests_type ON point_requests(request_type);

CREATE INDEX idx_eco_brands_category_id ON eco_brands(category_id);
CREATE INDEX idx_eco_brands_status ON eco_brands(status);

CREATE INDEX idx_articles_category_id ON articles(category_id);
CREATE INDEX idx_articles_author_id ON articles(author_id);
CREATE INDEX idx_articles_status ON articles(status);
CREATE INDEX idx_articles_published_at ON articles(published_at);

CREATE INDEX idx_events_status ON events(status);
CREATE INDEX idx_events_type ON events(event_type);
CREATE INDEX idx_events_start_time ON events(start_time);
CREATE INDEX idx_events_coordinates ON events(latitude, longitude);

CREATE INDEX idx_eco_tips_is_active ON eco_tips(is_active);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS eco_tips;
DROP TABLE IF EXISTS favorite_articles;
DROP TABLE IF EXISTS favorite_points;
DROP TABLE IF EXISTS event_subscriptions;
DROP TABLE IF EXISTS events;
DROP TABLE IF EXISTS article_tags;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS articles;
DROP TABLE IF EXISTS article_categories;
DROP TABLE IF EXISTS eco_brands;
DROP TABLE IF EXISTS brand_categories;
DROP TABLE IF EXISTS point_request_waste_types;
DROP TABLE IF EXISTS point_requests;
DROP TABLE IF EXISTS point_waste_types;
DROP TABLE IF EXISTS recycling_points;
DROP TABLE IF EXISTS waste_types;
DROP TABLE IF EXISTS users;

DROP TYPE IF EXISTS event_type;
DROP TYPE IF EXISTS event_status;
DROP TYPE IF EXISTS content_status;
DROP TYPE IF EXISTS request_status;
DROP TYPE IF EXISTS request_type;
DROP TYPE IF EXISTS point_status;
DROP TYPE IF EXISTS user_role;

-- +goose StatementEnd