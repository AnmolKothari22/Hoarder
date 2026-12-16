CREATE TABLE IF NOT EXISTS users (
    UserID       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username     TEXT NOT NULL UNIQUE,
    PasswordHash TEXT NOT NULL
);