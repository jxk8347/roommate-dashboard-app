CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    preferences TEXT,
    availability TEXT,
    description TEXT
);

CREATE TABLE tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    task_name TEXT NOT NULL,
    urgency TEXT,
    assigned_to INTEGER,  -- FK to users
    deadline DATETIME,
    is_recurring TEXT,
    FOREIGN KEY (assigned_to) REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    group_name TEXT NOT NULL
);

CREATE TABLE group_members (
    group_id INTEGER,  -- FK to groups
    user_id INTEGER,  -- FK to users
    PRIMARY KEY (group_id, user_id),
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE group_tasks (
    group_id INTEGER,  -- FK to groups
    task_id INTEGER,  -- FK to tasks
    PRIMARY KEY (group_id, task_id),
    FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
    FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id INTEGER,  -- FK to users
    message TEXT,
    timestamp DATETIME,
    FOREIGN KEY (sender_id) REFERENCES users(id) ON DELETE CASCADE
)