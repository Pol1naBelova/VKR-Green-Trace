-- +goose Up
CREATE TYPE feedback_status AS ENUM (
    'new',
    'in_progress',
    'resolved',
    'rejected'
);

CREATE TABLE feedback_requests (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255),
    message TEXT NOT NULL,
    status feedback_status NOT NULL DEFAULT 'new',
    moderator_comment TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_feedback_requests_status ON feedback_requests(status);
CREATE INDEX idx_feedback_requests_user_id ON feedback_requests(user_id);

-- +goose Down
DROP TABLE IF EXISTS feedback_requests;
DROP TYPE IF EXISTS feedback_status;