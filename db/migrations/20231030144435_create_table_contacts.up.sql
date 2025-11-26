CREATE TABLE IF NOT EXISTS contacts
(
    id         VARCHAR(100) PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name  VARCHAR(100),
    email      VARCHAR(100),
    phone      VARCHAR(100),
    user_id    VARCHAR(100) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL
);