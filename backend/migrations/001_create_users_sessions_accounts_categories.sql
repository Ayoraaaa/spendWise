-- +goose Up
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    account_type VARCHAR(30) NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'LKR',
    initial_balance NUMERIC(12,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT accounts_type_check
        CHECK (account_type IN ('cash', 'checking', 'savings', 'credit', 'investment', 'other')),
    CONSTRAINT accounts_currency_check
        CHECK (currency ~ '^[A-Z]{3}$'),
    CONSTRAINT accounts_initial_balance_check
        CHECK (initial_balance <> 'NaN'::numeric),
    CONSTRAINT accounts_id_user_id_unique
        UNIQUE (id, user_id)
);

CREATE TABLE categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT categories_type_check
        CHECK (type IN ('income', 'expense')),
    CONSTRAINT categories_user_name_type_unique
        UNIQUE (user_id, name, type)
);

CREATE UNIQUE INDEX categories_system_name_type_unique
    ON categories(name, type)
    WHERE user_id IS NULL;

CREATE INDEX sessions_user_id_idx ON sessions(user_id);
CREATE INDEX accounts_user_id_idx ON accounts(user_id);
CREATE INDEX categories_user_id_idx ON categories(user_id);

-- +goose Down
DROP TABLE categories;
DROP TABLE accounts;
DROP TABLE sessions;
DROP TABLE users;