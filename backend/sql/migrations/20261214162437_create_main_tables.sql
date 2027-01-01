-- +goose Up
CREATE TABLE user_account(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email TEXT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_user_account_email UNIQUE (email)
);

CREATE TABLE user_credentials(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_user_credentials_user_account FOREIGN KEY (user_id)
	REFERENCES user_account(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT uq_user_credentials_user_id UNIQUE (user_id),
    CONSTRAINT ck_user_credentials_password_hash CHECK (length(trim(password_hash)) > 0)
);

CREATE TABLE refresh_token(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    token_hash TEXT NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (CURRENT_TIMESTAMP + INTERVAL '7 days'),
    CONSTRAINT fk_refresh_token_user_account FOREIGN KEY (user_id) REFERENCES
	user_account(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT uq_refresh_token_token_hash UNIQUE (token_hash)
);

CREATE TABLE job(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    company TEXT NOT NULL,
    role TEXT NOT NULL,
    status TEXT NOT NULL,
    date_applied DATE NOT NULL,
    deadline DATE,
    notes TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    salary_min NUMERIC(12, 2) NOT NULL DEFAULT 0,
    salary_max NUMERIC(12, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_job_user_account FOREIGN KEY (user_id) REFERENCES
	user_account(id) ON DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT ck_job_status CHECK (status IN ('wishlist', 'applied',
	'interview', 'offer', 'rejected')),
    CONSTRAINT ck_job_salary_range CHECK (salary_min >= 0 AND salary_max >= salary_min)
);

CREATE TABLE contact(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id BIGINT NOT NULL,
    name TEXT NOT NULL DEFAULT '',
    outreach_method TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT '',
    outreach_date DATE NOT NULL DEFAULT CURRENT_DATE,
    followup_date DATE,
    response_status TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_contact_job FOREIGN KEY (job_id) REFERENCES job(id) ON DELETE
	CASCADE ON UPDATE CASCADE,
    CONSTRAINT ck_contact_outreach_method CHECK (outreach_method IN
	('linkedin', 'email', 'phone', 'referral',
	'other')),
    CONSTRAINT ck_contact_response_status CHECK (response_status IN
	('no_response', 'responded', 'scheduled', 'not_interested'))
);

CREATE TABLE interview(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_id BIGINT NOT NULL,
    round TEXT NOT NULL,
    scheduled_date DATE,
    notes TEXT NOT NULL DEFAULT '',
    outcome TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_interview_job FOREIGN KEY (job_id) REFERENCES job(id) ON
	DELETE CASCADE ON UPDATE CASCADE,
    CONSTRAINT ck_interview_round CHECK (round IN ('phone_screen',
	'technical', 'onsite', 'final')),
    CONSTRAINT ck_interview_outcome CHECK (outcome IN ('pending',
	'passed', 'failed'))
);

CREATE INDEX idx_job_user_id ON job(user_id);

CREATE INDEX idx_refresh_token_user_id ON refresh_token(user_id);

CREATE INDEX idx_contact_job_id ON contact(job_id);

CREATE INDEX idx_interview_job_id ON interview(job_id);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trigger_set_timestamp()
    RETURNS TRIGGER
    AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$
LANGUAGE plpgsql;

-- +goose StatementEnd
CREATE TRIGGER set_timestamp_user_credentials
    BEFORE UPDATE ON user_credentials
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_user_account
    BEFORE UPDATE ON user_account
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_job
    BEFORE UPDATE ON job
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_contact
    BEFORE UPDATE ON contact
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

CREATE TRIGGER set_timestamp_interview
    BEFORE UPDATE ON interview
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

ALTER TABLE job ENABLE ROW LEVEL SECURITY;

CREATE POLICY job_owner_policy ON job
    FOR ALL
    USING (user_id = current_setting('app.current_user_id', TRUE)::BIGINT)
    WITH CHECK (user_id = current_setting('app.current_user_id', TRUE)::BIGINT);

ALTER TABLE contact ENABLE ROW LEVEL SECURITY;

CREATE POLICY contact_owner_policy ON contact
    FOR ALL
    USING (EXISTS (
        SELECT
            1
        FROM
            job
        WHERE
            job.id = contact.job_id
            AND job.user_id = current_setting('app.current_user_id', TRUE)::BIGINT))
    WITH CHECK (EXISTS (
        SELECT
            1
        FROM
            job
        WHERE
            job.id = contact.job_id
            AND job.user_id = current_setting('app.current_user_id', TRUE)::BIGINT));

ALTER TABLE user_account ENABLE ROW LEVEL SECURITY;

CREATE POLICY user_account_self_policy ON user_account
    FOR ALL
    USING (id = current_setting('app.current_user_id', TRUE)::BIGINT)
    WITH CHECK (id = current_setting('app.current_user_id', TRUE)::BIGINT);

-- +goose Down
DROP TABLE IF EXISTS interview, contact, job, user_account, user_credentials;

DROP FUNCTION IF EXISTS trigger_set_timestamp();
