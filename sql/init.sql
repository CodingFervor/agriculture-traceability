CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY, username VARCHAR(50) UNIQUE NOT NULL, password VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL, role VARCHAR(20) DEFAULT 'farm_owner' CHECK (role IN ('admin','farm_owner','inspector','distributor')),
    status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE farms (
    id BIGSERIAL PRIMARY KEY, name VARCHAR(100) NOT NULL, code VARCHAR(20) UNIQUE NOT NULL,
    owner VARCHAR(100), address TEXT, region VARCHAR(50), area DECIMAL(10,2),
    latitude DECIMAL(10,7), longitude DECIMAL(10,7),
    type VARCHAR(20) DEFAULT 'crop' CHECK (type IN ('crop','livestock','aquaculture')),
    status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE products (
    id BIGSERIAL PRIMARY KEY, name VARCHAR(100) NOT NULL, code VARCHAR(20) UNIQUE NOT NULL,
    category VARCHAR(20) DEFAULT 'vegetable' CHECK (category IN ('vegetable','fruit','grain','meat','dairy','seafood')),
    origin VARCHAR(100), unit VARCHAR(20) DEFAULT 'kg', shelf_life INT DEFAULT 7,
    status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE batches (
    id BIGSERIAL PRIMARY KEY, batch_no VARCHAR(50) UNIQUE NOT NULL,
    product_id BIGINT NOT NULL REFERENCES products(id), farm_id BIGINT NOT NULL REFERENCES farms(id),
    quantity DECIMAL(10,2) NOT NULL, unit VARCHAR(20) DEFAULT 'kg',
    production_date DATE NOT NULL, expiry_date DATE NOT NULL,
    trace_code VARCHAR(100) UNIQUE, qrcode_url VARCHAR(500),
    status VARCHAR(20) DEFAULT 'produced' CHECK (status IN ('produced','processing','shipped','sold','recalled')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_batches_product ON batches(product_id);
CREATE INDEX idx_batches_trace ON batches(trace_code);

CREATE TABLE trace_records (
    id BIGSERIAL PRIMARY KEY, batch_id BIGINT NOT NULL REFERENCES batches(id),
    stage VARCHAR(20) NOT NULL CHECK (stage IN ('planting','harvesting','processing','packaging','shipping','retail')),
    action VARCHAR(200) NOT NULL, location VARCHAR(200),
    operator_id BIGINT REFERENCES users(id), images JSONB DEFAULT '[]',
    notes TEXT, timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_trace_batch ON trace_records(batch_id);

CREATE TABLE inspections (
    id BIGSERIAL PRIMARY KEY, batch_id BIGINT NOT NULL REFERENCES batches(id),
    inspector_id BIGINT NOT NULL REFERENCES users(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('pesticide','heavy_metal','microbiology','quality')),
    result VARCHAR(20) DEFAULT 'pending' CHECK (result IN ('passed','failed','pending')),
    score DECIMAL(5,2), report_url VARCHAR(500), remarks TEXT,
    inspected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE cold_chain_logs (
    id BIGSERIAL PRIMARY KEY, batch_id BIGINT NOT NULL REFERENCES batches(id),
    temperature DECIMAL(5,2) NOT NULL, humidity DECIMAL(5,2),
    location VARCHAR(200), device_id VARCHAR(50),
    recorded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_coldchain_batch ON cold_chain_logs(batch_id);

CREATE TABLE certifications (
    id BIGSERIAL PRIMARY KEY, farm_id BIGINT NOT NULL REFERENCES farms(id),
    product_id BIGINT REFERENCES products(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('organic','gap','green','pollution_free')),
    cert_no VARCHAR(50) UNIQUE NOT NULL, issuer VARCHAR(100),
    issue_date DATE NOT NULL, expiry_date DATE NOT NULL,
    status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE recalls (
    id BIGSERIAL PRIMARY KEY, batch_id BIGINT NOT NULL REFERENCES batches(id),
    reason TEXT NOT NULL, level VARCHAR(10) DEFAULT 'medium' CHECK (level IN ('low','medium','high','critical')),
    status VARCHAR(20) DEFAULT 'initiated' CHECK (status IN ('initiated','in_progress','completed')),
    affected_qty DECIMAL(10,2), notes TEXT, initiated_by BIGINT REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP, updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE suppliers (
    id BIGSERIAL PRIMARY KEY, name VARCHAR(100) NOT NULL, code VARCHAR(20) UNIQUE NOT NULL,
    contact VARCHAR(100), phone VARCHAR(20), address TEXT,
    status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE distributors (
    id BIGSERIAL PRIMARY KEY, name VARCHAR(100) NOT NULL, code VARCHAR(20) UNIQUE NOT NULL,
    contact VARCHAR(100), phone VARCHAR(20), region VARCHAR(50),
    status VARCHAR(20) DEFAULT 'active', created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (username, password, name, role) VALUES
('admin', '$2a$10$dummyhash', 'Admin', 'admin');
