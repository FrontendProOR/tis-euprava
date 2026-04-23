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
    options_json TEXT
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

COMMIT;
