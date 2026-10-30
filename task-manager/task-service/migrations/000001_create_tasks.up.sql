CREATE TABLE tasks(
    id uuid primary key,
    title text not null,
    description text not null default '',
    status text not null check (status in ('todo', 'in_progress', 'blocked', 'done')),
    created_at timestamptz not null,
    updated_at timestamptz not null
);
