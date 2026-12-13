-- +goose Up

-- Replace the shared category trigger with table-specific validation.
-- The budgets record has no type field, so checking NEW.type inside a
-- combined expression can fail before the budget-specific validation runs.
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

    IF TG_TABLE_NAME = 'transactions' THEN
        IF category_type <> NEW.type THEN
            RAISE EXCEPTION 'Transaction type does not match category type'
                USING ERRCODE = 'check_violation';
        END IF;
    ELSIF TG_TABLE_NAME = 'budgets' THEN
        IF category_type <> 'expense' THEN
            RAISE EXCEPTION 'Budgets can only use expense categories'
                USING ERRCODE = 'check_violation';
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down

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

    IF TG_TABLE_NAME = 'transactions' THEN
        IF category_type <> NEW.type THEN
            RAISE EXCEPTION 'Transaction type does not match category type'
                USING ERRCODE = 'check_violation';
        END IF;
    END IF;

    IF TG_TABLE_NAME = 'budgets' THEN
        IF category_type <> 'expense' THEN
            RAISE EXCEPTION 'Budgets can only use expense categories'
                USING ERRCODE = 'check_violation';
        END IF;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
