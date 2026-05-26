CREATE TABLE IF NOT EXISTS users
(
    id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(100) NOT NULL UNIQUE,
    name  VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS task_lists
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    UUID REFERENCES users (id) ON DELETE CASCADE,
    title        VARCHAR(100) NOT NULL UNIQUE,
    description TEXT
);

CREATE TABLE IF NOT EXISTS tasks
(
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    list_id      UUID REFERENCES task_lists (id) ON DELETE CASCADE,
    creator_id   UUID REFERENCES users (id) ON DELETE CASCADE,
    title        VARCHAR(100) NOT NULL,
    description  TEXT,
    is_completed BOOLEAN          DEFAULT FALSE
);

CREATE TABLE IF NOT EXISTS tasklist_users_join
(
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    list_id UUID REFERENCES task_lists (id) ON DELETE CASCADE,
    user_id UUID REFERENCES users (id) ON DELETE CASCADE,

    CONSTRAINT unique_list_user UNIQUE (list_id, user_id)
);

INSERT INTO users (email, name)
VALUES ('test.user@example.com', 'John Doe'),
       ('another.user@example.com', 'Jane Smith');

INSERT INTO task_lists (title, description, owner_id)
VALUES ('Work Project', 'Main office project board', (SELECT id FROM users WHERE email = 'test.user@example.com'));

INSERT INTO tasklist_users_join (list_id, user_id)
VALUES ((SELECT id FROM task_lists WHERE title = 'Work Project'),
        (SELECT id FROM users WHERE email = 'test.user@example.com')),
       ((SELECT id FROM task_lists WHERE title = 'Work Project'),
        (SELECT id FROM users WHERE email = 'another.user@example.com'));