-- +goose Up
CREATE TABLE user_credentials (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    password_hash TEXT NOT NULL,
    CONSTRAINT ck_user_credentials_password_hash CHECK (length(password_hash) >= 8)
);

CREATE TABLE user_account (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_credentials_id BIGINT NOT NULL,
    email TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_user_account_user_credentials FOREIGN KEY (user_credentials_id) REFERENCES user_credentials(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT uq_user_account_email UNIQUE (email),
    CONSTRAINT uq_user_account_user_credentials UNIQUE (user_credentials_id)
);

CREATE TABLE job (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    company TEXT NOT NULL,
    role TEXT NOT NULL,
    status TEXT NOT NULL,
    date_applied DATE NOT NULL,
    deadline DATE,
    notes TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    salary_min NUMERIC NOT NULL DEFAULT 0,
    salary_max NUMERIC NOT NULL DEFAULT 0,
    CONSTRAINT fk_job_user_account FOREIGN KEY (user_id) REFERENCES user_account(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT ck_job_status CHECK (status IN ('wishlist', 'applied', 'interview', 'offer', 'rejected')),
    CONSTRAINT ck_job_salary_range CHECK (salary_max >= salary_min)
);

CREATE TABLE contact (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id BIGINT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    outreach_method TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT '',
    outreach_date DATE NOT NULL DEFAULT CURRENT_DATE,
    followup_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    response_status TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    CONSTRAINT fk_contact_job FOREIGN KEY (job_id) REFERENCES job(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT ck_contact_outreach_method CHECK (outreach_method IN ('linkedIn', 'email', 'phone', 'referral', 'other')),
    CONSTRAINT ck_contact_response_status CHECK (response_status IN ('noResponse', 'responded', 'scheduled', 'notInterested'))
);

CREATE TABLE interview (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id BIGINT NOT NULL,
    round TEXT NOT NULL,
    scheduled_date DATE,
    notes TEXT NOT NULL DEFAULT '',
    outcome TEXT NOT NULL,
    CONSTRAINT fk_interview_job FOREIGN KEY (job_id) REFERENCES job(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT ck_interview_round CHECK (round IN ('phone_screen', 'technical', 'onsite', 'final')),
    CONSTRAINT ck_interview_outcome CHECK (outcome IN ('pending', 'passed', 'failed'))
);

CREATE INDEX idx_job_user_id ON job(user_id);
CREATE INDEX idx_contact_job_id ON contact(job_id);
CREATE INDEX idx_interview_job_id ON interview(job_id);

-- +goose Down
DROP TABLE IF EXISTS  interview, contact, job, user_account, user_credentials;