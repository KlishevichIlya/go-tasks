ALTER TABLE tasks
    ALTER COLUMN id         SET DEFAULT gen_random_uuid(),
    ALTER COLUMN status     SET DEFAULT 'todo',
    ALTER COLUMN created_at SET DEFAULT now(),
    ALTER COLUMN updated_at SET DEFAULT now();
