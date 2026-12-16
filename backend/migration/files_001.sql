CREATE TABLE IF NOT EXISTS Files (
    FileID     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    Filename   TEXT,
    UserID     TEXT NOT NULL REFERENCES users(UserID) ON DELETE CASCADE,
    CreatedAt  TIMESTAMPTZ NOT NULL DEFAULT now(),
    DeletedAt  TIMESTAMPTZ 
);