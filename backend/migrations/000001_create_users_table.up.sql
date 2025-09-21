
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    current_quest_id VARCHAR(50) DEFAULT 'QUEST_1',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);