CREATE TABLE IF NOT EXISTS users
(
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email     VARCHAR(100) UNIQUE NOT NULL,
    github_id BIGINT,
    username  VARCHAR(100)        NOT NULL,
    is_admin  BOOLEAN          DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS task_lists
(
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          VARCHAR(100) NOT NULL,
    owner_email   VARCHAR(100) REFERENCES users (email),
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

-- Seed data
INSERT INTO users (email, github_id, username, is_admin)
VALUES ('test.user@example.com', 123456, 'testuser', false),
       ('another.user@example.com', 789012, 'anotheruser', false);

INSERT INTO task_lists (name, owner_email, member_emails)
VALUES ('My Personal Tasks', 'test.user@example.com', ARRAY ['test.user@example.com']),
       ('Work Project', 'test.user@example.com', ARRAY ['test.user@example.com', 'another.user@example.com']);
--
-- INSERT INTO tasks (list_id, title, description, is_completed)
-- VALUES ('c3d4e5f6-a7b8-9012-3456-7890abcdef12', 'Buy groceries', 'Milk, Bread, Cheese', false),
--        ('c3d4e5f6-a7b8-9012-3456-7890abcdef12', 'Finish report', 'Complete the Q3 sales report', true),
--        ('d4e5f6a7-b8c9-0123-4567-890abcdef123', 'Design new feature', 'Create mockups for the new dashboard', false);
