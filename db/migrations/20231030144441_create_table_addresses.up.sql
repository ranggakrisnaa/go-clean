CREATE TABLE IF NOT EXISTS addresses
(
    id          VARCHAR(100) PRIMARY KEY,
    contact_id  VARCHAR(100) NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    street      VARCHAR(255),
    city        VARCHAR(255),
    province    VARCHAR(255),
    postal_code VARCHAR(10),
    country     VARCHAR(100),
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL
);