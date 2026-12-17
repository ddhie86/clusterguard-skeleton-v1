-- Copyright (c) 2026 ClusterGuard Contributors
-- Licensed under the Apache License, Version 2.0.

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE households(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), unit_label text NOT NULL);
CREATE TABLE household_members(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), household_id uuid NOT NULL REFERENCES households, full_name text NOT NULL, face_ref_path text);
CREATE TABLE household_vehicles(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), household_id uuid NOT NULL REFERENCES households, plate_number text UNIQUE NOT NULL);
CREATE TABLE roles(id serial PRIMARY KEY, name text UNIQUE NOT NULL);
CREATE TABLE permissions(code text PRIMARY KEY);
CREATE TABLE role_permissions(role_id int REFERENCES roles, code text REFERENCES permissions, PRIMARY KEY(role_id,code));
CREATE TABLE users(id uuid PRIMARY KEY DEFAULT gen_random_uuid(), email text UNIQUE NOT NULL, password_hash text NOT NULL, role_id int NOT NULL REFERENCES roles, household_id uuid REFERENCES households);
CREATE TABLE cctv_spots(id serial PRIMARY KEY, name text NOT NULL);
CREATE TABLE cctv_recordings(id bigserial PRIMARY KEY, cctv_spot_id int NOT NULL REFERENCES cctv_spots, relative_video_path text NOT NULL, start_at timestamptz NOT NULL, end_at timestamptz NOT NULL, duration_sec int, file_size_bytes bigint, is_purged bool NOT NULL DEFAULT false, created_at timestamptz DEFAULT now());
CREATE TABLE cctv_activities(id bigserial PRIMARY KEY, cctv_spot_id int NOT NULL REFERENCES cctv_spots, recording_id bigint REFERENCES cctv_recordings, relative_image_path text NOT NULL, recorded_at timestamptz NOT NULL, recognition_meta jsonb NOT NULL DEFAULT '{}', is_purged bool NOT NULL DEFAULT false, created_at timestamptz DEFAULT now());
CREATE INDEX ON cctv_activities(cctv_spot_id, recorded_at DESC);
CREATE INDEX ON cctv_activities USING gin(recognition_meta);
CREATE INDEX ON cctv_recordings(start_at, end_at);
CREATE TABLE iot_devices(id text PRIMARY KEY, name text NOT NULL, category text NOT NULL);
CREATE TABLE iot_schedules(id serial PRIMARY KEY, iot_device_id text REFERENCES iot_devices, on_time time, off_time time);
CREATE TABLE iot_command_logs(id bigserial PRIMARY KEY, iot_device_id text REFERENCES iot_devices, user_id uuid REFERENCES users, command text NOT NULL, status text NOT NULL DEFAULT 'PENDING', executed_at timestamptz DEFAULT now());
CREATE INDEX ON iot_command_logs(iot_device_id, executed_at DESC);
CREATE TABLE wifi_access_configs(id serial PRIMARY KEY, ssid text NOT NULL, is_active bool DEFAULT true);
CREATE TABLE announcements(id serial PRIMARY KEY, title text NOT NULL, published_at timestamptz);
CREATE TABLE contributions(id serial PRIMARY KEY, household_id uuid REFERENCES households, amount bigint NOT NULL, period date NOT NULL);
CREATE UNIQUE INDEX ON cctv_activities(relative_image_path);
CREATE UNIQUE INDEX ON cctv_recordings(relative_video_path);
CREATE UNIQUE INDEX ON iot_schedules(iot_device_id);
