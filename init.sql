CREATE TABLE IF NOT EXISTS devices (
    sn VARCHAR(50) PRIMARY KEY,
    status VARCHAR(20) NOT NULL DEFAULT 'OFFLINE',
    version VARCHAR(20) NOT NULL DEFAULT 'v1.0'
);

-- Seed initial device data
INSERT INTO devices (sn, status, version) VALUES
('SN001', 'ONLINE', 'v1.0'),
('SN002', 'OFFLINE', 'v1.0'),
('SN003', 'ONLINE', 'v1.1')
ON CONFLICT (sn) DO NOTHING;

CREATE TABLE IF NOT EXISTS users (
    username VARCHAR(50) PRIMARY KEY,
    password VARCHAR(100) NOT NULL
);

-- Seed initial user data
INSERT INTO users (username, password) VALUES
('admin', 'admin123')
ON CONFLICT (username) DO NOTHING;

