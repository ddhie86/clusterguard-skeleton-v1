-- Copyright (c) 2026 ClusterGuard Contributors
-- Licensed under the Apache License, Version 2.0.

-- Development data only.
INSERT INTO households(unit_label) VALUES('Rumah A1');
INSERT INTO roles(name) VALUES('admin');
INSERT INTO permissions VALUES('cctv:view'),('iot:control'),('household:manage'),('rbac:manage');
INSERT INTO role_permissions SELECT 1, code FROM permissions;
INSERT INTO users(email,password_hash,role_id,household_id) SELECT 'admin@cluster.local', crypt('admin123',gen_salt('bf')),1,id FROM households;
INSERT INTO iot_devices VALUES('gate-main','Main Gate','GATE');
INSERT INTO permissions VALUES('household:self_manage');
INSERT INTO role_permissions VALUES(1,'household:self_manage');
INSERT INTO iot_devices VALUES('lamp-main','Main Street Light','STREET_LIGHT');
INSERT INTO cctv_spots(name) VALUES('Main Gate');
