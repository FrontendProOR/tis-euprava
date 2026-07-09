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
-- MUP SOURCE DATA (police-owned) exposed to ZZS via API
-- ============================================

-- Raw traffic violations owned by MUP (source of truth for UC 6.1)
CREATE TABLE IF NOT EXISTS mup_traffic_violations (
    id VARCHAR(36) PRIMARY KEY,
    violation_type VARCHAR(255) NOT NULL,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    count INTEGER NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Raw crime records owned by MUP (source of truth for UC 8)
CREATE TABLE IF NOT EXISTS mup_crime_records (
    id VARCHAR(36) PRIMARY KEY,
    crime_type VARCHAR(255) NOT NULL,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    count INTEGER NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Final reports received from ZZS (UC 7)
CREATE TABLE IF NOT EXISTS zzs_reports (
    id VARCHAR(36) PRIMARY KEY,
    report_id VARCHAR(36) NOT NULL,
    title VARCHAR(255) NOT NULL,
    type VARCHAR(100) NOT NULL,
    content TEXT NOT NULL,
    received_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_mup_traffic_violations_ref_date ON mup_traffic_violations(reference_date);
CREATE INDEX IF NOT EXISTS idx_mup_traffic_violations_region ON mup_traffic_violations(region);
CREATE INDEX IF NOT EXISTS idx_mup_crime_records_ref_date ON mup_crime_records(reference_date);
CREATE INDEX IF NOT EXISTS idx_mup_crime_records_region ON mup_crime_records(region);
CREATE INDEX IF NOT EXISTS idx_zzs_reports_report_id ON zzs_reports(report_id);

-- Individual offenses committed by a specific citizen (recorded by a MUP officer).
CREATE TABLE IF NOT EXISTS mup_citizen_offenses (
    id VARCHAR(36) PRIMARY KEY,
    citizen_id VARCHAR(36) NOT NULL REFERENCES citizens(id) ON DELETE CASCADE,
    kind VARCHAR(20) NOT NULL,                       -- VIOLATION | CRIME
    offense_type VARCHAR(255) NOT NULL,
    region VARCHAR(255),
    municipality VARCHAR(255),
    description TEXT,
    fine_amount DECIMAL(10,2) NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'UNPAID',    -- UNPAID | PAID
    reference_date DATE NOT NULL,
    request_id VARCHAR(36),                          -- set when paid through a service request
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_mup_offenses_citizen ON mup_citizen_offenses(citizen_id);
CREATE INDEX IF NOT EXISTS idx_mup_offenses_kind ON mup_citizen_offenses(kind);
CREATE INDEX IF NOT EXISTS idx_mup_offenses_ref_date ON mup_citizen_offenses(reference_date);

-- ============================================
-- ZZS STATISTIKA SCHEMA
-- ============================================
-- ZZS STATISTIKA SCHEMA
-- ============================================

CREATE TABLE IF NOT EXISTS surveys (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) NOT NULL DEFAULT 'DRAFT',
    created_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    closed_at TIMESTAMP NULL
);

CREATE TABLE IF NOT EXISTS survey_questions (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    type VARCHAR(50) NOT NULL,
    required BOOLEAN NOT NULL DEFAULT false,
    order_index INT NOT NULL,
    options_json TEXT,
    min_value DOUBLE PRECISION NULL,
    max_value DOUBLE PRECISION NULL
);

CREATE TABLE IF NOT EXISTS survey_samples (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL UNIQUE REFERENCES surveys(id) ON DELETE CASCADE,
    target_population TEXT NOT NULL,
    sample_size INT NOT NULL CHECK (sample_size > 0),
    selection_method VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS sample_segments (
    id VARCHAR(36) PRIMARY KEY,
    sample_id VARCHAR(36) NOT NULL REFERENCES survey_samples(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    criteria TEXT
);

CREATE TABLE IF NOT EXISTS sample_strata (
    id VARCHAR(36) PRIMARY KEY,
    sample_id VARCHAR(36) NOT NULL REFERENCES survey_samples(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    weight DOUBLE PRECISION NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS representativeness_checks (
    id VARCHAR(36) PRIMARY KEY,
    sample_id VARCHAR(36) NOT NULL REFERENCES survey_samples(id) ON DELETE CASCADE,
    metric_name VARCHAR(255) NOT NULL,
    expected_value DOUBLE PRECISION NOT NULL,
    actual_value DOUBLE PRECISION NOT NULL,
    passed BOOLEAN NOT NULL,
    checked_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS survey_email_campaigns (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    subject VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    sent_count INT NOT NULL DEFAULT 0,
    sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS survey_responses (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    anonymous_token VARCHAR(255) NOT NULL,
    respondent_email VARCHAR(255),
    submitted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    valid BOOLEAN NOT NULL DEFAULT true,
    anonymized BOOLEAN NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS survey_answers (
    id VARCHAR(36) PRIMARY KEY,
    response_id VARCHAR(36) NOT NULL REFERENCES survey_responses(id) ON DELETE CASCADE,
    question_id VARCHAR(36) NOT NULL REFERENCES survey_questions(id) ON DELETE CASCADE,
    value TEXT
);

-- Tracks which citizen filled which survey to enforce one response per citizen.
-- Kept separate from survey_responses so identity is not linked to the anonymized answers.
CREATE TABLE IF NOT EXISTS survey_participants (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    submitted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(survey_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_survey_participants_user ON survey_participants(user_id);

CREATE TABLE IF NOT EXISTS mup_import_batches (
    id VARCHAR(36) PRIMARY KEY,
    data_type VARCHAR(50) NOT NULL,
    imported_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    source VARCHAR(100) NOT NULL DEFAULT 'MUP'
);

CREATE TABLE IF NOT EXISTS traffic_violations (
    id VARCHAR(36) PRIMARY KEY,
    source_batch_id VARCHAR(36) NOT NULL REFERENCES mup_import_batches(id) ON DELETE CASCADE,
    violation_type VARCHAR(255) NOT NULL,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    count INT NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS crime_records (
    id VARCHAR(36) PRIMARY KEY,
    source_batch_id VARCHAR(36) NOT NULL REFERENCES mup_import_batches(id) ON DELETE CASCADE,
    crime_type VARCHAR(255) NOT NULL,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    count INT NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS residence_statistics (
    id VARCHAR(36) PRIMARY KEY,
    source_batch_id VARCHAR(36) NOT NULL REFERENCES mup_import_batches(id) ON DELETE CASCADE,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    population INT NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS traffic_safety_statistics (
    id VARCHAR(36) PRIMARY KEY,
    period_from DATE NOT NULL,
    period_to DATE NOT NULL,
    region VARCHAR(255) NOT NULL,
    total_count INT NOT NULL DEFAULT 0,
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS analytics_runs (
    id VARCHAR(36) PRIMARY KEY,
    source_type VARCHAR(100) NOT NULL,
    source_id VARCHAR(255) NOT NULL,
    executed_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(50) NOT NULL DEFAULT 'COMPLETED'
);

CREATE TABLE IF NOT EXISTS aggregation_results (
    id VARCHAR(36) PRIMARY KEY,
    analytics_run_id VARCHAR(36) NOT NULL REFERENCES analytics_runs(id) ON DELETE CASCADE,
    metric_name VARCHAR(255) NOT NULL,
    metric_value TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS reports (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    type VARCHAR(100) NOT NULL,
    source_id VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    generated_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS report_dispatches (
    id VARCHAR(36) PRIMARY KEY,
    report_id VARCHAR(36) NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
    target VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    dispatched_at TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_surveys_status ON surveys(status);
CREATE INDEX IF NOT EXISTS idx_surveys_created_by ON surveys(created_by);
CREATE INDEX IF NOT EXISTS idx_survey_questions_survey_id ON survey_questions(survey_id);
CREATE INDEX IF NOT EXISTS idx_survey_samples_survey_id ON survey_samples(survey_id);
CREATE INDEX IF NOT EXISTS idx_sample_segments_sample_id ON sample_segments(sample_id);
CREATE INDEX IF NOT EXISTS idx_sample_strata_sample_id ON sample_strata(sample_id);
CREATE INDEX IF NOT EXISTS idx_representativeness_checks_sample_id ON representativeness_checks(sample_id);
CREATE INDEX IF NOT EXISTS idx_survey_email_campaigns_survey_id ON survey_email_campaigns(survey_id);
CREATE INDEX IF NOT EXISTS idx_survey_responses_survey_id ON survey_responses(survey_id);
CREATE INDEX IF NOT EXISTS idx_survey_answers_response_id ON survey_answers(response_id);
CREATE INDEX IF NOT EXISTS idx_survey_answers_question_id ON survey_answers(question_id);
CREATE INDEX IF NOT EXISTS idx_mup_import_batches_data_type ON mup_import_batches(data_type);
CREATE INDEX IF NOT EXISTS idx_traffic_violations_source_batch_id ON traffic_violations(source_batch_id);
CREATE INDEX IF NOT EXISTS idx_crime_records_source_batch_id ON crime_records(source_batch_id);
CREATE INDEX IF NOT EXISTS idx_residence_statistics_source_batch_id ON residence_statistics(source_batch_id);
CREATE INDEX IF NOT EXISTS idx_analytics_runs_source_type ON analytics_runs(source_type);
CREATE INDEX IF NOT EXISTS idx_aggregation_results_run_id ON aggregation_results(analytics_run_id);
CREATE INDEX IF NOT EXISTS idx_reports_generated_by ON reports(generated_by);
CREATE INDEX IF NOT EXISTS idx_report_dispatches_report_id ON report_dispatches(report_id);
CREATE TABLE IF NOT EXISTS surveys (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) NOT NULL DEFAULT 'DRAFT',
    created_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    closed_at TIMESTAMP NULL
);

-- survey questions
CREATE TABLE IF NOT EXISTS survey_questions (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    text TEXT NOT NULL,
    type VARCHAR(50) NOT NULL,
    required BOOLEAN NOT NULL DEFAULT false,
    order_index INTEGER NOT NULL,
    options_json TEXT NULL
);

-- survey sample configuration
CREATE TABLE IF NOT EXISTS survey_samples (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL UNIQUE REFERENCES surveys(id) ON DELETE CASCADE,
    target_population TEXT NOT NULL,
    sample_size INTEGER NOT NULL,
    selection_method VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- sample segmentation
CREATE TABLE IF NOT EXISTS sample_segments (
    id VARCHAR(36) PRIMARY KEY,
    sample_id VARCHAR(36) NOT NULL REFERENCES survey_samples(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    criteria TEXT
);

-- sample stratification
CREATE TABLE IF NOT EXISTS sample_strata (
    id VARCHAR(36) PRIMARY KEY,
    sample_id VARCHAR(36) NOT NULL REFERENCES survey_samples(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    weight DECIMAL(10,4) NOT NULL DEFAULT 0
);

-- representativeness checks
CREATE TABLE IF NOT EXISTS representativeness_checks (
    id VARCHAR(36) PRIMARY KEY,
    sample_id VARCHAR(36) NOT NULL REFERENCES survey_samples(id) ON DELETE CASCADE,
    metric_name VARCHAR(255) NOT NULL,
    expected_value DECIMAL(12,4) NOT NULL,
    actual_value DECIMAL(12,4) NOT NULL,
    passed BOOLEAN NOT NULL DEFAULT false,
    checked_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- survey email campaigns
CREATE TABLE IF NOT EXISTS survey_email_campaigns (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    subject VARCHAR(255) NOT NULL,
    body TEXT NOT NULL,
    sent_count INTEGER NOT NULL DEFAULT 0,
    sent_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- survey responses
CREATE TABLE IF NOT EXISTS survey_responses (
    id VARCHAR(36) PRIMARY KEY,
    survey_id VARCHAR(36) NOT NULL REFERENCES surveys(id) ON DELETE CASCADE,
    anonymous_token VARCHAR(255) NOT NULL,
    respondent_email VARCHAR(255) NULL,
    submitted_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    valid BOOLEAN NOT NULL DEFAULT true,
    anonymized BOOLEAN NOT NULL DEFAULT true
);

-- survey answers
CREATE TABLE IF NOT EXISTS survey_answers (
    id VARCHAR(36) PRIMARY KEY,
    response_id VARCHAR(36) NOT NULL REFERENCES survey_responses(id) ON DELETE CASCADE,
    question_id VARCHAR(36) NOT NULL REFERENCES survey_questions(id) ON DELETE CASCADE,
    value TEXT
);

-- import batches from MUP
CREATE TABLE IF NOT EXISTS mup_import_batches (
    id VARCHAR(36) PRIMARY KEY,
    data_type VARCHAR(50) NOT NULL, -- VIOLATION / CRIME / RESIDENCE
    imported_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    source VARCHAR(100) NOT NULL DEFAULT 'MUP'
);

-- traffic violations
CREATE TABLE IF NOT EXISTS traffic_violations (
    id VARCHAR(36) PRIMARY KEY,
    source_batch_id VARCHAR(36) NOT NULL REFERENCES mup_import_batches(id) ON DELETE CASCADE,
    violation_type VARCHAR(255) NOT NULL,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    count INTEGER NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- crime records
CREATE TABLE IF NOT EXISTS crime_records (
    id VARCHAR(36) PRIMARY KEY,
    source_batch_id VARCHAR(36) NOT NULL REFERENCES mup_import_batches(id) ON DELETE CASCADE,
    crime_type VARCHAR(255) NOT NULL,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    count INTEGER NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- residence statistics
CREATE TABLE IF NOT EXISTS residence_statistics (
    id VARCHAR(36) PRIMARY KEY,
    source_batch_id VARCHAR(36) NOT NULL REFERENCES mup_import_batches(id) ON DELETE CASCADE,
    region VARCHAR(255) NOT NULL,
    municipality VARCHAR(255),
    population INTEGER NOT NULL DEFAULT 0,
    reference_date DATE NOT NULL,
    imported_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- generated traffic safety statistics
CREATE TABLE IF NOT EXISTS traffic_safety_statistics (
    id VARCHAR(36) PRIMARY KEY,
    period_from DATE NOT NULL,
    period_to DATE NOT NULL,
    region VARCHAR(255) NOT NULL,
    total_count INTEGER NOT NULL DEFAULT 0,
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- analytics runs
CREATE TABLE IF NOT EXISTS analytics_runs (
    id VARCHAR(36) PRIMARY KEY,
    source_type VARCHAR(50) NOT NULL, -- SURVEY / VIOLATION / CRIME / RESIDENCE / TRAFFIC_SAFETY
    source_id VARCHAR(36) NOT NULL,
    executed_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    executed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    status VARCHAR(50) NOT NULL DEFAULT 'COMPLETED'
);

-- aggregation results
CREATE TABLE IF NOT EXISTS aggregation_results (
    id VARCHAR(36) PRIMARY KEY,
    analytics_run_id VARCHAR(36) NOT NULL REFERENCES analytics_runs(id) ON DELETE CASCADE,
    metric_name VARCHAR(255) NOT NULL,
    metric_value TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- reports
CREATE TABLE IF NOT EXISTS reports (
    id VARCHAR(36) PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    type VARCHAR(100) NOT NULL,
    source_id VARCHAR(36) NOT NULL,
    content TEXT NOT NULL,
    generated_by VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    generated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- report dispatches
CREATE TABLE IF NOT EXISTS report_dispatches (
    id VARCHAR(36) PRIMARY KEY,
    report_id VARCHAR(36) NOT NULL REFERENCES reports(id) ON DELETE CASCADE,
    target VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    dispatched_at TIMESTAMP NULL
);

-- ============================================
-- INDEXES FOR ZZS
-- ============================================

CREATE INDEX IF NOT EXISTS idx_surveys_created_by ON surveys(created_by);
CREATE INDEX IF NOT EXISTS idx_surveys_status ON surveys(status);

CREATE INDEX IF NOT EXISTS idx_survey_questions_survey_id ON survey_questions(survey_id);
CREATE INDEX IF NOT EXISTS idx_survey_samples_survey_id ON survey_samples(survey_id);

CREATE INDEX IF NOT EXISTS idx_sample_segments_sample_id ON sample_segments(sample_id);
CREATE INDEX IF NOT EXISTS idx_sample_strata_sample_id ON sample_strata(sample_id);
CREATE INDEX IF NOT EXISTS idx_represent_checks_sample_id ON representativeness_checks(sample_id);

CREATE INDEX IF NOT EXISTS idx_survey_email_campaigns_survey_id ON survey_email_campaigns(survey_id);

CREATE INDEX IF NOT EXISTS idx_survey_responses_survey_id ON survey_responses(survey_id);
CREATE INDEX IF NOT EXISTS idx_survey_answers_response_id ON survey_answers(response_id);
CREATE INDEX IF NOT EXISTS idx_survey_answers_question_id ON survey_answers(question_id);

CREATE INDEX IF NOT EXISTS idx_mup_import_batches_data_type ON mup_import_batches(data_type);
CREATE INDEX IF NOT EXISTS idx_mup_import_batches_imported_by ON mup_import_batches(imported_by);

CREATE INDEX IF NOT EXISTS idx_traffic_violations_batch_id ON traffic_violations(source_batch_id);
CREATE INDEX IF NOT EXISTS idx_traffic_violations_region ON traffic_violations(region);
CREATE INDEX IF NOT EXISTS idx_traffic_violations_reference_date ON traffic_violations(reference_date);

CREATE INDEX IF NOT EXISTS idx_crime_records_batch_id ON crime_records(source_batch_id);
CREATE INDEX IF NOT EXISTS idx_crime_records_region ON crime_records(region);
CREATE INDEX IF NOT EXISTS idx_crime_records_reference_date ON crime_records(reference_date);

CREATE INDEX IF NOT EXISTS idx_residence_statistics_batch_id ON residence_statistics(source_batch_id);
CREATE INDEX IF NOT EXISTS idx_residence_statistics_region ON residence_statistics(region);
CREATE INDEX IF NOT EXISTS idx_residence_statistics_reference_date ON residence_statistics(reference_date);

CREATE INDEX IF NOT EXISTS idx_traffic_safety_statistics_region ON traffic_safety_statistics(region);
CREATE INDEX IF NOT EXISTS idx_traffic_safety_statistics_generated_at ON traffic_safety_statistics(generated_at);

CREATE INDEX IF NOT EXISTS idx_analytics_runs_source_type ON analytics_runs(source_type);
CREATE INDEX IF NOT EXISTS idx_analytics_runs_source_id ON analytics_runs(source_id);
CREATE INDEX IF NOT EXISTS idx_analytics_runs_executed_by ON analytics_runs(executed_by);

CREATE INDEX IF NOT EXISTS idx_aggregation_results_run_id ON aggregation_results(analytics_run_id);

CREATE INDEX IF NOT EXISTS idx_reports_type ON reports(type);
CREATE INDEX IF NOT EXISTS idx_reports_generated_by ON reports(generated_by);
CREATE INDEX IF NOT EXISTS idx_reports_generated_at ON reports(generated_at);

CREATE INDEX IF NOT EXISTS idx_report_dispatches_report_id ON report_dispatches(report_id);
CREATE INDEX IF NOT EXISTS idx_report_dispatches_status ON report_dispatches(status);

-- ============================================
-- SEED USERS
-- ============================================
-- Passwords are stored as bcrypt hashes via pgcrypto.
-- Demo password for all seeded accounts: Test123!
CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO users (id, email, username, password_hash, first_name, last_name, role, active, email_verified)
VALUES
    ('11111111-1111-1111-1111-111111111111', 'ana.markovic@euprava.rs', 'ana.markovic', crypt('Test123!', gen_salt('bf')), 'Ana', 'Markovic', 'CITIZEN', true, true),
    ('22222222-2222-2222-2222-222222222222', 'marko.jovanovic@euprava.rs', 'marko.jovanovic', crypt('Test123!', gen_salt('bf')), 'Marko', 'Jovanovic', 'CITIZEN', true, true),
    ('33333333-3333-3333-3333-333333333333', 'ivana.petrovic@euprava.rs', 'ivana.petrovic', crypt('Test123!', gen_salt('bf')), 'Ivana', 'Petrovic', 'CITIZEN', true, true),
    ('44444444-4444-4444-4444-444444444444', 'nikola.mup@euprava.rs', 'nikola.mup', crypt('Test123!', gen_salt('bf')), 'Nikola', 'Stankovic', 'MUP_OFFICER', true, true),
    ('55555555-5555-5555-5555-555555555555', 'jelena.zzs@euprava.rs', 'jelena.zzs', crypt('Test123!', gen_salt('bf')), 'Jelena', 'Milosevic', 'ZZS_ANALYST', true, true)
ON CONFLICT (username) DO NOTHING;

INSERT INTO citizens (
    id, user_id, first_name, last_name, email, jmbg, date_of_birth,
    phone_number, street, number, city, postal_code, municipality
)
VALUES
    ('aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1', '11111111-1111-1111-1111-111111111111', 'Ana', 'Markovic', 'ana.markovic@euprava.rs', '0101990712345', '1990-01-01', '0601111111', 'Nemanjina', '4', 'Beograd', '11000', 'Savski venac'),
    ('aaaaaaa2-aaaa-aaaa-aaaa-aaaaaaaaaaa2', '22222222-2222-2222-2222-222222222222', 'Marko', 'Jovanovic', 'marko.jovanovic@euprava.rs', '1205993712345', '1993-05-12', '0602222222', 'Bulevar Kralja Aleksandra', '73', 'Beograd', '11000', 'Vracar'),
    ('aaaaaaa3-aaaa-aaaa-aaaa-aaaaaaaaaaa3', '33333333-3333-3333-3333-333333333333', 'Ivana', 'Petrovic', 'ivana.petrovic@euprava.rs', '2308995712345', '1995-08-23', '0603333333', 'Cara Dusana', '12', 'Novi Sad', '21000', 'Stari grad')
ON CONFLICT (jmbg) DO NOTHING;

-- ============================================
-- SEED MUP SOURCE DATA (traffic violations & crime)
-- Realistic-ish figures spread across regions and 2026 months so ZZS
-- period aggregation returns meaningful results.
-- ============================================
INSERT INTO mup_traffic_violations (id, violation_type, region, municipality, count, reference_date)
VALUES
    (gen_random_uuid(), 'PREKORACENJE_BRZINE', 'Beograd', 'Novi Beograd', 142, '2026-01-18'),
    (gen_random_uuid(), 'PREKORACENJE_BRZINE', 'Beograd', 'Vozdovac',      98, '2026-02-11'),
    (gen_random_uuid(), 'VOZNJA_POD_UTICAJEM', 'Beograd', 'Zemun',          37, '2026-02-23'),
    (gen_random_uuid(), 'NEPROPISNO_PARKIRANJE','Beograd', 'Vracar',       210, '2026-03-05'),
    (gen_random_uuid(), 'PREKORACENJE_BRZINE', 'Novi Sad', 'Stari grad',    76, '2026-01-27'),
    (gen_random_uuid(), 'VOZNJA_POD_UTICAJEM', 'Novi Sad', 'Petrovaradin',  21, '2026-03-14'),
    (gen_random_uuid(), 'PROLAZAK_KROZ_CRVENO','Nis', 'Medijana',           44, '2026-02-08'),
    (gen_random_uuid(), 'PREKORACENJE_BRZINE', 'Nis', 'Palilula',           59, '2026-03-19'),
    (gen_random_uuid(), 'NEKORISCENJE_POJASA', 'Kragujevac', 'Stari grad',  33, '2026-01-30');

INSERT INTO mup_crime_records (id, crime_type, region, municipality, count, reference_date)
VALUES
    (gen_random_uuid(), 'KRADJA', 'Beograd', 'Novi Beograd', 64, '2026-01-20'),
    (gen_random_uuid(), 'KRADJA', 'Beograd', 'Zemun',        41, '2026-02-16'),
    (gen_random_uuid(), 'RAZBOJNISTVO', 'Beograd', 'Vracar',  9, '2026-03-02'),
    (gen_random_uuid(), 'PREVARA', 'Novi Sad', 'Stari grad', 27, '2026-02-05'),
    (gen_random_uuid(), 'KRADJA', 'Novi Sad', 'Petrovaradin',18, '2026-03-11'),
    (gen_random_uuid(), 'NASILJE_U_PORODICI', 'Nis', 'Medijana', 15, '2026-01-25'),
    (gen_random_uuid(), 'KRADJA', 'Nis', 'Palilula',         22, '2026-03-21');

-- Seed a couple of individual offenses for demo citizen Ana Markovic (unpaid, payable).
INSERT INTO mup_citizen_offenses (id, citizen_id, kind, offense_type, region, municipality, description, fine_amount, status, reference_date)
VALUES
    (gen_random_uuid(), 'aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1', 'VIOLATION', 'PREKORACENJE_BRZINE', 'Beograd', 'Savski venac', 'Prekoracenje brzine za 20 km/h', 8000, 'UNPAID', '2026-05-10'),
    (gen_random_uuid(), 'aaaaaaa1-aaaa-aaaa-aaaa-aaaaaaaaaaa1', 'CRIME', 'KRADJA', 'Beograd', 'Savski venac', 'Sitna kradja u prodavnici', 15000, 'UNPAID', '2026-04-02');

COMMIT;
