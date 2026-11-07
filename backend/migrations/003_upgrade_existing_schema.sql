
-- +goose Up

-- ==========================================
-- 1. Add missing indexes
-- ==========================================

CREATE INDEX IF NOT EXISTS accounts_user_id_idx
    ON accounts(user_id);

CREATE UNIQUE INDEX IF NOT EXISTS accounts_id_user_id_unique
    ON accounts(id, user_id);

CREATE INDEX IF NOT EXISTS sessions_user_id_idx
    ON sessions(user_id);

CREATE INDEX IF NOT EXISTS categories_user_id_idx
    ON categories(user_id);

CREATE UNIQUE INDEX IF NOT EXISTS categories_system_name_type_unique
    ON categories(name, type)
    WHERE user_id IS NULL;

CREATE INDEX IF NOT EXISTS transactions_user_date_idx
    ON transactions(user_id, transaction_date DESC);

CREATE INDEX IF NOT EXISTS transactions_account_user_idx
    ON transactions(account_id, user_id);

CREATE INDEX IF NOT EXISTS transactions_category_id_idx
    ON transactions(category_id);

CREATE INDEX IF NOT EXISTS budgets_user_id_idx
    ON budgets(user_id);

CREATE INDEX IF NOT EXISTS budgets_category_id_idx
    ON budgets(category_id);


-- ==========================================
-- 2. Account validation
-- ==========================================

ALTER TABLE accounts
DROP CONSTRAINT IF EXISTS accounts_type_check;

ALTER TABLE accounts
ADD CONSTRAINT accounts_type_check
CHECK (
    account_type IN (
        'cash',
        'bank',
        'checking',
        'savings',
        'credit',
        'investment',
        'other'
    )
);

ALTER TABLE accounts
DROP CONSTRAINT IF EXISTS accounts_currency_check;

ALTER TABLE accounts
ADD CONSTRAINT accounts_currency_check
CHECK (currency ~ '^[A-Z]{3}$');

ALTER TABLE accounts
DROP CONSTRAINT IF EXISTS accounts_initial_balance_check;

ALTER TABLE accounts
ADD CONSTRAINT accounts_initial_balance_check
CHECK (initial_balance <> 'NaN'::numeric);


-- ==========================================
-- 3. Transaction and budget validation
-- ==========================================

ALTER TABLE transactions
DROP CONSTRAINT IF EXISTS transactions_amount_check;

ALTER TABLE transactions
ADD CONSTRAINT transactions_amount_check
CHECK (amount > 0 AND amount <> 'NaN'::numeric);

ALTER TABLE budgets
DROP CONSTRAINT IF EXISTS budgets_amount_check;

ALTER TABLE budgets
ADD CONSTRAINT budgets_amount_check
CHECK (amount > 0 AND amount <> 'NaN'::numeric);


-- ==========================================
-- 4. Transaction account relationship
-- ==========================================

ALTER TABLE transactions
DROP CONSTRAINT IF EXISTS transactions_account_id_fkey;

ALTER TABLE transactions
DROP CONSTRAINT IF EXISTS transactions_account_owner_fk;

ALTER TABLE transactions
ADD CONSTRAINT transactions_account_owner_fk
FOREIGN KEY (account_id, user_id)
REFERENCES accounts(id, user_id)
ON DELETE NO ACTION
DEFERRABLE INITIALLY DEFERRED;


-- ==========================================
-- 5. Category relationships
-- ==========================================

ALTER TABLE transactions
DROP CONSTRAINT IF EXISTS transactions_category_id_fkey;

ALTER TABLE transactions
ADD CONSTRAINT transactions_category_id_fkey
FOREIGN KEY (category_id)
REFERENCES categories(id)
ON DELETE NO ACTION
DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE budgets
DROP CONSTRAINT IF EXISTS budgets_category_id_fkey;

ALTER TABLE budgets
ADD CONSTRAINT budgets_category_id_fkey
FOREIGN KEY (category_id)
REFERENCES categories(id)
ON DELETE NO ACTION
DEFERRABLE INITIALLY DEFERRED;


-- ==========================================
-- 6. Category ownership and type validation
-- ==========================================

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION check_category_owner_and_type()
RETURNS TRIGGER AS $$
DECLARE
    category_owner UUID;
    category_type VARCHAR(20);
BEGIN
    IF NEW.category_id IS NULL THEN
        RETURN NEW;
    END IF;

    SELECT user_id, type
    INTO category_owner, category_type
    FROM categories
    WHERE id = NEW.category_id
    FOR SHARE;

    IF NOT FOUND THEN
        RETURN NEW;
    END IF;

    IF category_owner IS NOT NULL AND category_owner <> NEW.user_id THEN
        RAISE EXCEPTION 'Category does not belong to this user'
            USING ERRCODE = 'foreign_key_violation';
    END IF;

    IF TG_TABLE_NAME = 'transactions' AND category_type <> NEW.type THEN
        RAISE EXCEPTION 'Transaction type does not match category type'
            USING ERRCODE = 'check_violation';
    END IF;

    IF TG_TABLE_NAME = 'budgets' AND category_type <> 'expense' THEN
        RAISE EXCEPTION 'Budgets can only use expense categories'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd


-- ==========================================
-- 7. Prevent invalid category changes
-- ==========================================

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_invalid_category_reference_change()
RETURNS TRIGGER AS $$
BEGIN
    IF (
        NEW.user_id IS NOT NULL AND (
            EXISTS (
                SELECT 1 FROM transactions
                WHERE category_id = OLD.id
                  AND user_id <> NEW.user_id
            )
            OR EXISTS (
                SELECT 1 FROM budgets
                WHERE category_id = OLD.id
                  AND user_id <> NEW.user_id
            )
        )
    ) OR EXISTS (
        SELECT 1 FROM transactions
        WHERE category_id = OLD.id
          AND type <> NEW.type
    ) OR (
        NEW.type <> 'expense'
        AND EXISTS (
            SELECT 1 FROM budgets
            WHERE category_id = OLD.id
        )
    ) THEN
        RAISE EXCEPTION
            'Category owner or type change would invalidate existing references'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd


-- ==========================================
-- 8. Create category integrity triggers
-- ==========================================

DROP TRIGGER IF EXISTS categories_reference_change_trigger ON categories;
DROP TRIGGER IF EXISTS transactions_category_integrity_trigger ON transactions;
DROP TRIGGER IF EXISTS budgets_category_integrity_trigger ON budgets;

CREATE TRIGGER categories_reference_change_trigger
BEFORE UPDATE OF user_id, type ON categories
FOR EACH ROW
EXECUTE FUNCTION prevent_invalid_category_reference_change();

CREATE TRIGGER transactions_category_integrity_trigger
BEFORE INSERT OR UPDATE OF category_id, user_id, type ON transactions
FOR EACH ROW
EXECUTE FUNCTION check_category_owner_and_type();

CREATE TRIGGER budgets_category_integrity_trigger
BEFORE INSERT OR UPDATE OF category_id, user_id ON budgets
FOR EACH ROW
EXECUTE FUNCTION check_category_owner_and_type();
