
-- +goose Up

-- Insert default expense and income categories.
-- These categories are system-wide because user_id is NULL.
-- Avoid inserting duplicates if a system category already exists.

INSERT INTO categories (name, type)
VALUES
    -- Expense categories
    ('Groceries', 'expense'),
    ('Food & Dining', 'expense'),
    ('Transportation', 'expense'),
    ('Shopping', 'expense'),
    ('Bills & Utilities', 'expense'),
    ('Healthcare', 'expense'),
    ('Education', 'expense'),
    ('Entertainment', 'expense'),
    ('Housing', 'expense'),
    ('Personal Care', 'expense'),
    ('Travel', 'expense'),
    ('Other Expense', 'expense'),

    -- Income categories
    ('Salary', 'income'),
    ('Freelance', 'income'),
    ('Business', 'income'),
    ('Investments', 'income'),
    ('Gifts', 'income'),
    ('Other Income', 'income')

ON CONFLICT (name, type) WHERE user_id IS NULL
DO NOTHING;


-- +goose Down

-- Preserve default categories when rolling back this migration.
-- Some categories may have existed before this migration.
-- Avoid accidentally deleting existing or user-referenced data.

SELECT 1;
