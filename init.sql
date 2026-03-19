-- ============================================
-- E-UPRAVA DATABASE INITIALIZATION SCRIPT
-- ============================================

BEGIN;

-- ============================================
-- SSO AUTH SCHEMA
-- ============================================

-- CREATE users table
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(36) PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    role VARCHAR(50) NOT NULL DEFAULT 'CITIZEN',
    active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- CREATE sessions table
CREATE TABLE IF NOT EXISTS sessions (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    revoked_at TIMESTAMP NULL
);

-- CREATE indexes for sessions
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

-- ============================================
-- MUP GRADJANI SCHEMA
-- ============================================

-- CREATE citizens table
CREATE TABLE IF NOT EXISTS citizens (
    id VARCHAR(36) PRIMARY KEY,
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    email VARCHAR(255),
    jmbg VARCHAR(13) UNIQUE,
    date_of_birth DATE,
    phone_number VARCHAR(20),
    street VARCHAR(255),
    number VARCHAR(10),
    city VARCHAR(255),
    postal_code VARCHAR(10),
    municipality VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- CREATE requests table (service_requests - used by code)
CREATE TABLE IF NOT EXISTS service_requests (
    id VARCHAR(36) PRIMARY KEY,
    citizen_id VARCHAR(36) NOT NULL REFERENCES citizens(id) ON DELETE CASCADE,
    type VARCHAR(100) NOT NULL,
    status VARCHAR(50) DEFAULT 'SUBMITTED',
    submitted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    processed_at TIMESTAMP NULL,
    document_data JSON,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- CREATE appointments table
CREATE TABLE IF NOT EXISTS appointments (
    id VARCHAR(36) PRIMARY KEY,
    citizen_id VARCHAR(36) NOT NULL REFERENCES citizens(id) ON DELETE CASCADE,
    request_id VARCHAR(36) NOT NULL REFERENCES service_requests(id) ON DELETE CASCADE,
    date_time TIMESTAMP NOT NULL,
    police_station VARCHAR(255),
    status VARCHAR(50) DEFAULT 'SCHEDULED',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- CREATE payments table
CREATE TABLE IF NOT EXISTS payments (
    id VARCHAR(36) PRIMARY KEY,
    request_id VARCHAR(36) NOT NULL REFERENCES service_requests(id) ON DELETE CASCADE,
    amount DECIMAL(10, 2) NOT NULL,
    reference VARCHAR(255),
    status VARCHAR(50) DEFAULT 'PENDING',
    paid_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- CREATE certificates table
CREATE TABLE IF NOT EXISTS certificates (
    id VARCHAR(36) PRIMARY KEY,
    request_id VARCHAR(36) NOT NULL REFERENCES service_requests(id) ON DELETE CASCADE,
    issued_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    pdf BYTEA,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- CREATE indexes for faster queries
CREATE INDEX IF NOT EXISTS idx_citizens_user_id ON citizens(user_id);
CREATE INDEX IF NOT EXISTS idx_citizens_jmbg ON citizens(jmbg);
CREATE INDEX IF NOT EXISTS idx_requests_citizen_id ON service_requests(citizen_id);
CREATE INDEX IF NOT EXISTS idx_requests_status ON service_requests(status);
CREATE INDEX IF NOT EXISTS idx_appointments_citizen_id ON appointments(citizen_id);
CREATE INDEX IF NOT EXISTS idx_appointments_request_id ON appointments(request_id);
CREATE INDEX IF NOT EXISTS idx_appointments_date_time ON appointments(date_time);
CREATE INDEX IF NOT EXISTS idx_payments_request_id ON payments(request_id);
CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
CREATE INDEX IF NOT EXISTS idx_certificates_request_id ON certificates(request_id);

-- ============================================
-- ZZS STATISTIKA SCHEMA (Currently not implemented)
-- ============================================

-- Placeholder for ZZS schema when ready
-- CREATE TABLE IF NOT EXISTS statistics (...);

-- ============================================
-- ============================================
-- COMMIT
-- ============================================

COMMIT;
