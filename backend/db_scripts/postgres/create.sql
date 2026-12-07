CREATE TABLE universities (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name_encrypted TEXT NOT NULL,
    name_hash TEXT NOT NULL UNIQUE
);

CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    pass TEXT NOT NULL,
    email_encrypted TEXT,
    email_hash TEXT,
    full_name_encrypted TEXT,
    course_encrypted TEXT,
    university_id BIGINT REFERENCES universities (id),
    role TEXT NOT NULL DEFAULT 'player'
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_hash_unique
    ON users (email_hash) WHERE email_hash IS NOT NULL;

CREATE TABLE tokens (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    refresh_token TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE
);

CREATE TABLE contents (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    data TEXT UNIQUE NOT NULL
);

CREATE TABLE methods (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    method_name TEXT UNIQUE NOT NULL
);

CREATE TABLE nodes (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    method_id BIGINT REFERENCES methods (id) ON UPDATE CASCADE,
    content_id BIGINT REFERENCES contents (id),
    symptom_complex_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE edges (
    src_id BIGINT NOT NULL REFERENCES nodes (id),
    tgt_id BIGINT NOT NULL REFERENCES nodes (id),
    PRIMARY KEY (src_id, tgt_id)
);

CREATE TABLE IF NOT EXISTS dialogs (
    dialog_id BIGINT NOT NULL,
    dialog_step BIGINT NOT NULL,
    started_at TIMESTAMP NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMP,
    user_id BIGINT NOT NULL REFERENCES users (id),
    content_id BIGINT NOT NULL REFERENCES contents (id),

    PRIMARY KEY (dialog_id, dialog_step)
);

CREATE TABLE IF NOT EXISTS dialog_sessions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    symptom_complex_id TEXT NOT NULL DEFAULT '',
    diagnosis_id TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS dialog_messages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id BIGINT NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
    step BIGINT NOT NULL,
    speaker TEXT NOT NULL,
    content_encrypted TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (session_id, step)
);

CREATE TABLE IF NOT EXISTS assessment_complexes (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS assessment_tests (
    symptom_complex_id TEXT NOT NULL,
    id TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    title TEXT NOT NULL,
    category TEXT NOT NULL,
    description TEXT NOT NULL,
    result_json TEXT NOT NULL,
    PRIMARY KEY (symptom_complex_id, id),
    FOREIGN KEY (symptom_complex_id) REFERENCES assessment_complexes (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS dialog_tests (
    session_id BIGINT NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
    test_id TEXT NOT NULL,
    symptom_complex_id TEXT NOT NULL,
    title TEXT NOT NULL,
    category TEXT NOT NULL,
    result_encrypted TEXT NOT NULL,
    selected_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (session_id, test_id)
);

CREATE INDEX IF NOT EXISTS dialog_sessions_user_started
    ON dialog_sessions (user_id, started_at DESC);
CREATE INDEX IF NOT EXISTS dialog_messages_session_step
    ON dialog_messages (session_id, step);
CREATE INDEX IF NOT EXISTS dialog_tests_session_selected
    ON dialog_tests (session_id, selected_at);