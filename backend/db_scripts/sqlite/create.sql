CREATE TABLE IF NOT EXISTS universities (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name_encrypted TEXT NOT NULL,
    name_hash TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    public_id TEXT,
    name TEXT,
    pass TEXT,
    email_encrypted TEXT,
    email_hash TEXT,
    full_name_encrypted TEXT,
    course_encrypted TEXT,
    university_id INTEGER REFERENCES universities (id),
    role TEXT NOT NULL DEFAULT 'player'
);

CREATE TABLE IF NOT EXISTS tokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    refresh_token TEXT NOT NULL UNIQUE,
    expires_at INTEGER NOT NULL,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS contents (
    id INTEGER PRIMARY KEY AUTOINCREMENT ,
    data TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS methods (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    method_name TEXT UNIQUE NOT NULL
);

CREATE TABLE IF NOT EXISTS nodes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    method_id INTEGER REFERENCES methods (id) ON UPDATE CASCADE,
    content_id INTEGER REFERENCES contents (id),
    symptom_complex_id TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS edges (
    src_id INTEGER NOT NULL REFERENCES nodes (id),
    tgt_id INTEGER NOT NULL REFERENCES nodes (id),
    PRIMARY KEY (src_id, tgt_id)
);

CREATE TABLE IF NOT EXISTS dialogs (
    dialog_id INTEGER NOT NULL,
    dialog_step INTEGER NOT NULL,
    started_at INTEGER NOT NULL,
    ended_at INTEGER,
    user_id INTEGER NOT NULL REFERENCES users (id),
    content_id INTEGER NOT NULL REFERENCES contents (id),

    PRIMARY KEY (dialog_id, dialog_step)
);

CREATE TABLE IF NOT EXISTS dialog_sessions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    symptom_complex_id TEXT NOT NULL DEFAULT '',
    diagnosis_id TEXT,
    started_at INTEGER NOT NULL,
    ended_at INTEGER
);

CREATE TABLE IF NOT EXISTS dialog_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id INTEGER NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
    step INTEGER NOT NULL,
    speaker TEXT NOT NULL,
    content_encrypted TEXT NOT NULL,
    created_at INTEGER NOT NULL,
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
    session_id INTEGER NOT NULL REFERENCES dialog_sessions (id) ON DELETE CASCADE,
    test_id TEXT NOT NULL,
    symptom_complex_id TEXT NOT NULL,
    title TEXT NOT NULL,
    category TEXT NOT NULL,
    result_encrypted TEXT NOT NULL,
    selected_at INTEGER NOT NULL,
    PRIMARY KEY (session_id, test_id)
);

CREATE INDEX IF NOT EXISTS dialog_sessions_user_started
    ON dialog_sessions (user_id, started_at DESC);
CREATE INDEX IF NOT EXISTS dialog_messages_session_step
    ON dialog_messages (session_id, step);
CREATE INDEX IF NOT EXISTS dialog_tests_session_selected
    ON dialog_tests (session_id, selected_at);