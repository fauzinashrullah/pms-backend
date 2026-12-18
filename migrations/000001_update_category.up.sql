
BEGIN;

-- Rename table
ALTER TABLE expense RENAME TO expenses;

ALTER TABLE expenses
DROP CONSTRAINT fk18n87d1yx5s1pr35h5vy9gycr;

-- Rename owner_id to user_id
ALTER TABLE expenses RENAME COLUMN owner_id TO user_id;

-- Rename primary key constraint
ALTER TABLE expenses
RENAME CONSTRAINT expense_pkey TO expenses_pkey;

-- Delete category constraint
ALTER TABLE expenses
DROP CONSTRAINT expense_category_check;

UPDATE expenses
SET category = CASE category
    WHEN 'KEBUTUHAN' THEN 'NEEDS'
    WHEN 'MAKAN' THEN 'FOOD'
    WHEN 'JAJAN' THEN 'LEISURE'
    WHEN 'HIGH_VALUE' THEN 'SHOPPING'
    WHEN 'WEARABLE' THEN 'SHOPPING'
    WHEN 'HOUSEHOLD' THEN 'SHOPPING'
    WHEN 'OPERASIONAL' THEN 'TRANSPORT'
    WHEN 'MODIFIKASI' THEN 'LEISURE'
    ELSE category
END;

-- Add new category constraint
ALTER TABLE expenses
ADD CONSTRAINT chk_expenses_category
CHECK (category IN (
    'NEEDS',
    'FOOD',
    'LEISURE',
    'SHOPPING',
    'TRANSPORT',
    'MAINTENANCE'
));

SELECT category, COUNT(*)
FROM expenses
GROUP BY category
ORDER BY category;

COMMIT;
