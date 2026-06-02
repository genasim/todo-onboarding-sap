CREATE TABLE IF NOT EXISTS users
(
    id    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(100) NOT NULL UNIQUE,
    name  VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS task_lists
(
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    UUID REFERENCES users (id) ON DELETE CASCADE NOT NULL,
    title       VARCHAR(100)                                 NOT NULL UNIQUE,
    description TEXT
);

CREATE TABLE IF NOT EXISTS tasks
(
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    list_id      UUID REFERENCES task_lists (id) ON DELETE CASCADE NOT NULL,
    creator_id   UUID REFERENCES users (id) ON DELETE CASCADE      NOT NULL,
    title        VARCHAR(100)                                      NOT NULL,
    description  TEXT,
    is_completed BOOLEAN          DEFAULT FALSE                    NOT NULL
);

CREATE TABLE IF NOT EXISTS tasklist_users_join
(
    id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    list_id UUID REFERENCES task_lists (id) ON DELETE CASCADE NOT NULL,
    user_id UUID REFERENCES users (id) ON DELETE CASCADE      NOT NULL,

    CONSTRAINT unique_list_user UNIQUE (list_id, user_id)
);

-- ==========================================
-- 1. SEED USERS
-- ==========================================
INSERT INTO users (email, name)
VALUES ('test.user@example.com', 'John Doe'),
       ('another.user@example.com', 'Jane Smith'),
       ('alice.johnson@example.com', 'Alice Johnson'),
       ('bob.smith@example.com', 'Bob Smith'),
       ('charlie.brown@example.com', 'Charlie Brown'),
       ('diana.prince@example.com', 'Diana Prince'),
       ('evan.wright@example.com', 'Evan Wright'),
       ('fiona.gallagher@example.com', 'Fiona Gallagher'),
       ('ian.malcolm@example.com', 'Ian Malcolm'),
       ('julia.roberts@example.com', 'Julia Roberts')
ON CONFLICT (email) DO NOTHING;

-- ==========================================
-- 2. SEED REAL TASK LISTS
-- ==========================================
WITH inserted_lists AS (
    INSERT INTO task_lists (title, description, owner_id)
        VALUES ('Work Project', 'Main office project board for core application development.',
                (SELECT id FROM users WHERE email = 'test.user@example.com')),
               ('Personal Errands', 'Shared household chores, groceries, and tracking.',
                (SELECT id FROM users WHERE email = 'alice.johnson@example.com')),
               ('Fitness Goals', 'Team gym routines, meal prep sharing, and health tracking.',
                (SELECT id FROM users WHERE email = 'bob.smith@example.com')),
               ('Marketing Campaign 2026', 'Q3 product launch strategy and creative assets.',
                (SELECT id FROM users WHERE email = 'diana.prince@example.com')),
               ('Software Release v2.0', 'Sprint backlog, bug tracking, and deployment checklists.',
                (SELECT id FROM users WHERE email = 'evan.wright@example.com')),
               ('Book Club', 'Community reading lists and discussion schedules.',
                (SELECT id FROM users WHERE email = 'fiona.gallagher@example.com'))
        ON CONFLICT (title) DO NOTHING
        RETURNING id, title)
-- Map explicit team members to their respective lists
INSERT
INTO tasklist_users_join (list_id, user_id)
VALUES
    -- Work Project (John, Jane, & Evan)
    ((SELECT id FROM inserted_lists WHERE title = 'Work Project'),
     (SELECT id FROM users WHERE email = 'test.user@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Work Project'),
     (SELECT id FROM users WHERE email = 'another.user@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Work Project'),
     (SELECT id FROM users WHERE email = 'evan.wright@example.com')),

    -- Personal Errands (Alice & Bob)
    ((SELECT id FROM inserted_lists WHERE title = 'Personal Errands'),
     (SELECT id FROM users WHERE email = 'alice.johnson@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Personal Errands'),
     (SELECT id FROM users WHERE email = 'bob.smith@example.com')),

    -- Fitness Goals (Bob & Charlie)
    ((SELECT id FROM inserted_lists WHERE title = 'Fitness Goals'),
     (SELECT id FROM users WHERE email = 'bob.smith@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Fitness Goals'),
     (SELECT id FROM users WHERE email = 'charlie.brown@example.com')),

    -- Marketing Campaign (Diana, Julia, & Jane)
    ((SELECT id FROM inserted_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'diana.prince@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'julia.roberts@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'another.user@example.com')),

    -- Software Release (Evan, Ian, & John)
    ((SELECT id FROM inserted_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'evan.wright@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'ian.malcolm@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'test.user@example.com')),

    -- Book Club (Fiona, Charlie, & Alice)
    ((SELECT id FROM inserted_lists WHERE title = 'Book Club'),
     (SELECT id FROM users WHERE email = 'fiona.gallagher@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Book Club'),
     (SELECT id FROM users WHERE email = 'charlie.brown@example.com')),
    ((SELECT id FROM inserted_lists WHERE title = 'Book Club'),
     (SELECT id FROM users WHERE email = 'alice.johnson@example.com'))
ON CONFLICT (list_id, user_id) DO NOTHING;

-- ==========================================
-- 3. SEED CONTEXTUAL TASKS
-- ==========================================
INSERT INTO tasks (list_id, creator_id, title, description, is_completed)
VALUES
    -- Tasks for 'Work Project'
    ((SELECT id FROM task_lists WHERE title = 'Work Project'),
     (SELECT id FROM users WHERE email = 'test.user@example.com'), 'Setup Database Schema',
     'Implement initial PostgreSQL tables and constraints.', TRUE),
    ((SELECT id FROM task_lists WHERE title = 'Work Project'),
     (SELECT id FROM users WHERE email = 'another.user@example.com'), 'Write API documentation',
     'Document endpoints for authentication and task management.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Work Project'),
     (SELECT id FROM users WHERE email = 'evan.wright@example.com'), 'Configure Redis Cache',
     'Set up connection pooling for session storage.', FALSE),

    -- Tasks for 'Personal Errands'
    ((SELECT id FROM task_lists WHERE title = 'Personal Errands'),
     (SELECT id FROM users WHERE email = 'alice.johnson@example.com'), 'Pick up dry cleaning',
     'Drop off winter coats and pick up the suits.', TRUE),
    ((SELECT id FROM task_lists WHERE title = 'Personal Errands'),
     (SELECT id FROM users WHERE email = 'alice.johnson@example.com'), 'Buy groceries',
     'Milk, eggs, avocados, and chicken breasts.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Personal Errands'),
     (SELECT id FROM users WHERE email = 'bob.smith@example.com'), 'Schedule dentist appointment',
     'Routine checkup for next Tuesday morning.', FALSE),

    -- Tasks for 'Fitness Goals'
    ((SELECT id FROM task_lists WHERE title = 'Fitness Goals'),
     (SELECT id FROM users WHERE email = 'bob.smith@example.com'), 'Leg Day Workout',
     'Squats 4x10, Lunges 3x12, Leg Press 4x8.', TRUE),
    ((SELECT id FROM task_lists WHERE title = 'Fitness Goals'),
     (SELECT id FROM users WHERE email = 'bob.smith@example.com'), 'Meal prep Sunday',
     'Prepare 5 lunches of rice, broccoli, and salmon.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Fitness Goals'),
     (SELECT id FROM users WHERE email = 'charlie.brown@example.com'), 'Order whey protein isolation',
     'Get the unflavored one from the usual vendor.', FALSE),

    -- Tasks for 'Marketing Campaign 2026'
    ((SELECT id FROM task_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'diana.prince@example.com'), 'Draft social media copy',
     'Create promotional posts for LinkedIn, Twitter, and Instagram.', TRUE),
    ((SELECT id FROM task_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'julia.roberts@example.com'), 'Approve budget allocation',
     'Review influencer marketing spend proposals with finance.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'another.user@example.com'), 'Design landing page hero asset',
     'Need 16:9 and 4:3 high-res renders.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Marketing Campaign 2026'),
     (SELECT id FROM users WHERE email = 'diana.prince@example.com'), 'Schedule email newsletter',
     'Blast to customer segments A and B on launch day.', FALSE),

    -- Tasks for 'Software Release v2.0'
    ((SELECT id FROM task_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'evan.wright@example.com'), 'Fix memory leak in auth middleware',
     'Investigate high heap usage over long uptimes.', TRUE),
    ((SELECT id FROM task_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'ian.malcolm@example.com'), 'Update API changelog',
     'Document the new webhook payload formats for v2.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'test.user@example.com'), 'Setup staging deployment pipeline',
     'Migrate GitHub Action secrets to the new environment.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Software Release v2.0'),
     (SELECT id FROM users WHERE email = 'evan.wright@example.com'), 'Run load tests',
     'Simulate 10k concurrent WebSocket connections.', FALSE),

    -- Tasks for 'Book Club'
    ((SELECT id FROM task_lists WHERE title = 'Book Club'),
     (SELECT id FROM users WHERE email = 'fiona.gallagher@example.com'), 'Select next month''s book',
     'Set up a poll to vote between Dune or Project Hail Mary.', TRUE),
    ((SELECT id FROM task_lists WHERE title = 'Book Club'),
     (SELECT id FROM users WHERE email = 'charlie.brown@example.com'), 'Prepare discussion questions',
     'Write 5 engaging questions focusing on chapters 1-10.', FALSE),
    ((SELECT id FROM task_lists WHERE title = 'Book Club'),
     (SELECT id FROM users WHERE email = 'alice.johnson@example.com'), 'Reserve local cafe space',
     'Book the back corner room for Thursday night at 7 PM.', FALSE);