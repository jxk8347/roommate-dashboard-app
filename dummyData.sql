INSERT INTO users (name, email, preferences, availability, description) 
VALUES 
    ('John Doe', 'john@example.com', '{}', '2024-10-25', 'Loves tasks'),
    ('Jane Smith', 'jane@example.com', '{}', '2024-10-26', 'Prefers deadlines'),
    ('Alice Johnson', 'alice@example.com', '{}', '2024-10-27', 'Quick worker');

INSERT INTO tasks (task_name, urgency, assigned_to, deadline, is_recurring)
VALUES 
    ('Task 1', 'High', 1, '2024-10-25', 'No'),
    ('Task 2', 'Medium', 2, '2024-10-26', 'No'),
    ('Task 3', 'Low', 3, '2024-10-27', 'No');

INSERT INTO groups (group_name) VALUES ('Group 1'), ('Group 2');

INSERT INTO group_members (group_id, user_id) VALUES (1, 1), (1, 2), (2, 2), (2, 3);

INSERT INTO messages (sender_id, message, timestamp)
VALUES 
    (1, 'Hello, Jane!', '2024-10-25'),
    (2, 'Hi, John!', '2024-10-26'),
    (3, 'Hey, Alice!', '2024-10-27');
    