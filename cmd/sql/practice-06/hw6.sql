SELECT id, project_id, title, status, priority
FROM tasks
WHERE project_id = 1
  AND status <> 'done'
ORDER BY priority DESC, id ASC;

SELECT p.id, p.name, COUNT(t.id) AS tasks_count
FROM projects p
LEFT JOIN tasks t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.id;

INSERT INTO projects (name) VALUES ('Аналитика');

SELECT p.id, p.name, COUNT(t.id) AS tasks_count
FROM projects p
LEFT JOIN tasks t ON t.project_id = p.id
GROUP BY p.id, p.name
ORDER BY p.id;

UPDATE tasks
SET status = 'done'
WHERE id = 2
RETURNING id, title, status;

BEGIN;

SELECT COUNT(*) AS before_count FROM tasks;

INSERT INTO tasks (project_id, title, priority)
VALUES (1, 'Тестовая задача для отката', 2);

SELECT COUNT(*) AS inside_transaction FROM tasks;

ROLLBACK;

SELECT COUNT(*) AS after_rollback FROM tasks;