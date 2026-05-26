CREATE TABLE IF NOT EXISTS task_lists
(
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(100) NOT NULL UNIQUE,
    owner_email   VARCHAR(100) NOT NULL,
    member_emails TEXT[]
);

CREATE TABLE IF NOT EXISTS tasks
(
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    list_id      UUID REFERENCES task_lists (id),
    title        VARCHAR(100) NOT NULL,
    description  TEXT,
    is_completed BOOLEAN          DEFAULT FALSE
);

INSERT INTO task_lists (name, owner_email, member_emails)
VALUES ('My Personal Tasks', 'test.user@example.com', ARRAY ['test.user@example.com']),
       ('Work Project', 'test.user@example.com', ARRAY ['test.user@example.com', 'another.user@example.com']);
