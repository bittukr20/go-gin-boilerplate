CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS "user" (
    id           UUID PRIMARY KEY NOT NULL DEFAULT uuid_generate_v4(),
    full_name    VARCHAR(255) UNIQUE,
    phone_number JSONB
);
