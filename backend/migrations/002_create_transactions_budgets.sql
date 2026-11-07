-- +goose Up
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id UUID NOT NULL,
    category_id UUID NOT NULL REFERENCES categories(id)
        ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    type VARCHAR(20) NOT NULL,
    amount NUMERIC(12,2) NOT NULL,
    description TEXT,
    transaction_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT transactions_account_owner_fk
        FOREIGN KEY (account_id, user_id)
        REFERENCES accounts(id, user_id)
        ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT transactions_type_check
        CHECK (type IN ('income', 'expense')),
    CONSTRAINT transactions_amount_check
        CHECK (amount > 0 AND amount <> 'NaN'::numeric)
);

CREATE TABLE budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id UUID REFERENCES categories(id)
        ON DELETE NO ACTION DEFERRABLE INITIALLY DEFERRED,
    amount NUMERIC(12,2) NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT budgets_amount_check
        CHECK (amount > 0 AND amount <> 'NaN'::numeric),
    CONSTRAINT budgets_period_check
        CHECK (period_end >= period_start)
);

CREATE INDEX transactions_user_date_idx ON transactions(user_id, transaction_date DESC);
CREATE INDEX transactions_account_user_idx ON transactions(account_id, user_id);
CREATE INDEX transactions_category_id_idx ON transactions(category_id);
CREATE INDEX budgets_user_id_idx ON budgets(user_id);
CREATE INDEX budgets_category_id_idx ON budgets(category_id);

-- Categories with a NULL owner are system-wide; otherwise the owner must match.
-- +goose StatementBegin
CREATE FUNCTION check_category_owner_and_type()
RETURNS TRIGGER AS $$
DECLARE
    category_owner UUID;
    category_type VARCHAR(20);
BEGIN
    IF NEW.category_id IS NULL THEN
        RETURN NEW;
    END IF;

    SELECT user_id
         , type
    INTO category_owner
         , category_type
    FROM categories
    WHERE id = NEW.category_id
    FOR SHARE;

    IF NOT FOUND THEN
        RETURN NEW;
    END IF;

    IF category_owner IS NOT NULL AND category_owner <> NEW.user_id THEN
        RAISE EXCEPTION 'category % does not belong to user %', NEW.category_id, NEW.user_id
            USING ERRCODE = 'foreign_key_violation';
    END IF;

    IF TG_TABLE_NAME = 'transactions' AND category_type <> NEW.type THEN
        RAISE EXCEPTION 'transaction type % does not match category type %', NEW.type, category_type
            USING ERRCODE = 'check_violation';
    END IF;

    IF TG_TABLE_NAME = 'budgets' AND category_type <> 'expense' THEN
        RAISE EXCEPTION 'budgets can only use expense categories'
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Keep existing references valid if a category owner or type changes.
-- +goose StatementBegin
CREATE FUNCTION prevent_invalid_category_reference_change()
RETURNS TRIGGER AS $$
BEGIN
    IF (
        NEW.user_id IS NOT NULL AND (
            EXISTS (
                SELECT 1 FROM transactions
                WHERE category_id = OLD.id AND user_id <> NEW.user_id
            )
            OR EXISTS (
                SELECT 1 FROM budgets
                WHERE category_id = OLD.id AND user_id <> NEW.user_id
            )
        )
    ) OR EXISTS (
        SELECT 1 FROM transactions
        WHERE category_id = OLD.id AND type <> NEW.type
    ) OR (
        NEW.type <> 'expense'
        AND EXISTS (
            SELECT 1 FROM budgets
            WHERE category_id = OLD.id
        )
    ) THEN
        RAISE EXCEPTION 'category % owner or type change would invalidate existing references', OLD.id
            USING ERRCODE = 'check_violation';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER categories_reference_change_trigger
BEFORE UPDATE OF user_id, type ON categories
FOR EACH ROW EXECUTE FUNCTION prevent_invalid_category_reference_change();

CREATE TRIGGER transactions_category_integrity_trigger
BEFORE INSERT OR UPDATE OF category_id, user_id, type ON transactions
FOR EACH ROW EXECUTE FUNCTION check_category_owner_and_type();

CREATE TRIGGER budgets_category_integrity_trigger
BEFORE INSERT OR UPDATE OF category_id, user_id ON budgets
FOR EACH ROW EXECUTE FUNCTION check_category_owner_and_type();

-- +goose Down
DROP TRIGGER budgets_category_integrity_trigger ON budgets;
DROP TRIGGER transactions_category_integrity_trigger ON transactions;
DROP TRIGGER categories_reference_change_trigger ON categories;
DROP FUNCTION prevent_invalid_category_reference_change();
DROP FUNCTION check_category_owner_and_type();
DROP TABLE budgets;
DROP TABLE transactions;