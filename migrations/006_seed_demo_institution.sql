INSERT INTO institutions (id, name, cnpj, status)
VALUES ('transfer-origin', 'Transfer Origin', NULL, 'active')
ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, cnpj = EXCLUDED.cnpj, status = EXCLUDED.status;
