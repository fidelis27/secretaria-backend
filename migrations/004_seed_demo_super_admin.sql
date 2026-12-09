INSERT INTO users (id, name, email, status, super_admin)
VALUES ('demo-active', 'Demo Active', 'demo-active@example.com', 'active', TRUE)
ON CONFLICT (id) DO UPDATE SET status = 'active', super_admin = TRUE;