CREATE TABLE IF NOT EXISTS social_accounts (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    provider VARCHAR(32) NOT NULL,
    account_name VARCHAR(255),
    external_account_id VARCHAR(255),
    access_token_encrypted TEXT,
    refresh_token_encrypted TEXT,
    scopes TEXT,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    config JSONB NOT NULL DEFAULT '{}',
    token_expires_at TIMESTAMPTZ,
    last_sync_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_social_accounts_tenant_id ON social_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_social_accounts_provider ON social_accounts(provider);
CREATE INDEX IF NOT EXISTS idx_social_accounts_status ON social_accounts(status);

CREATE TABLE IF NOT EXISTS social_posts (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    external_post_id VARCHAR(255) NOT NULL,
    title TEXT,
    cover_url TEXT,
    post_url TEXT,
    published_at TIMESTAMPTZ,
    last_comment_sync_at TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE(account_id, external_post_id)
);

CREATE INDEX IF NOT EXISTS idx_social_posts_account_id ON social_posts(account_id);
CREATE INDEX IF NOT EXISTS idx_social_posts_provider ON social_posts(provider);

CREATE TABLE IF NOT EXISTS social_comments (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    post_id UUID REFERENCES social_posts(id),
    provider VARCHAR(32) NOT NULL,
    external_comment_id VARCHAR(255) NOT NULL,
    parent_external_comment_id VARCHAR(255),
    external_user_id VARCHAR(255),
    user_nickname VARCHAR(255),
    content TEXT NOT NULL,
    intent VARCHAR(64),
    sentiment VARCHAR(64),
    status VARCHAR(32) NOT NULL DEFAULT 'new',
    raw_payload JSONB NOT NULL DEFAULT '{}',
    commented_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE(account_id, external_comment_id)
);

CREATE INDEX IF NOT EXISTS idx_social_comments_account_id ON social_comments(account_id);
CREATE INDEX IF NOT EXISTS idx_social_comments_post_id ON social_comments(post_id);
CREATE INDEX IF NOT EXISTS idx_social_comments_status ON social_comments(status);
CREATE INDEX IF NOT EXISTS idx_social_comments_intent ON social_comments(intent);

CREATE TABLE IF NOT EXISTS reply_rules (
    id UUID PRIMARY KEY,
    tenant_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    provider VARCHAR(32),
    keywords TEXT,
    intent VARCHAR(64),
    reply_template TEXT NOT NULL,
    priority INT NOT NULL DEFAULT 100,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_reply_rules_tenant_id ON reply_rules(tenant_id);
CREATE INDEX IF NOT EXISTS idx_reply_rules_enabled ON reply_rules(enabled);
CREATE INDEX IF NOT EXISTS idx_reply_rules_priority ON reply_rules(priority);

CREATE TABLE IF NOT EXISTS reply_tasks (
    id UUID PRIMARY KEY,
    comment_id UUID NOT NULL REFERENCES social_comments(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    reply_type VARCHAR(32) NOT NULL DEFAULT 'public_comment',
    reply_text TEXT NOT NULL,
    generated_by VARCHAR(32) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
    error_message TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_reply_tasks_account_id ON reply_tasks(account_id);
CREATE INDEX IF NOT EXISTS idx_reply_tasks_status ON reply_tasks(status);
CREATE INDEX IF NOT EXISTS idx_reply_tasks_comment_id ON reply_tasks(comment_id);

CREATE TABLE IF NOT EXISTS lead_records (
    id UUID PRIMARY KEY,
    comment_id UUID REFERENCES social_comments(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    external_user_id VARCHAR(255),
    nickname VARCHAR(255),
    intent VARCHAR(64),
    lead_score INT NOT NULL DEFAULT 0,
    source_post_id UUID REFERENCES social_posts(id),
    guide_keyword VARCHAR(64),
    guide_reply_text TEXT,
    private_message_status VARCHAR(32) NOT NULL DEFAULT 'awaiting_user',
    status VARCHAR(32) NOT NULL DEFAULT 'new',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_lead_records_account_id ON lead_records(account_id);
CREATE INDEX IF NOT EXISTS idx_lead_records_status ON lead_records(status);
CREATE INDEX IF NOT EXISTS idx_lead_records_external_user_id ON lead_records(external_user_id);

CREATE TABLE IF NOT EXISTS private_message_sessions (
    id UUID PRIMARY KEY,
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    external_user_id VARCHAR(255) NOT NULL,
    user_nickname VARCHAR(255),
    source_comment_id UUID REFERENCES social_comments(id),
    source_post_id UUID REFERENCES social_posts(id),
    lead_id UUID REFERENCES lead_records(id),
    status VARCHAR(32) NOT NULL DEFAULT 'open',
    bot_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    bot_turn_count INT NOT NULL DEFAULT 0,
    last_message_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE(account_id, external_user_id)
);

CREATE INDEX IF NOT EXISTS idx_private_message_sessions_account_id ON private_message_sessions(account_id);
CREATE INDEX IF NOT EXISTS idx_private_message_sessions_status ON private_message_sessions(status);
CREATE INDEX IF NOT EXISTS idx_private_message_sessions_external_user_id ON private_message_sessions(external_user_id);

CREATE TABLE IF NOT EXISTS private_messages (
    id UUID PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES private_message_sessions(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    direction VARCHAR(32) NOT NULL,
    sender_type VARCHAR(32) NOT NULL,
    message_type VARCHAR(32) NOT NULL DEFAULT 'text',
    content TEXT,
    raw_payload JSONB NOT NULL DEFAULT '{}',
    external_message_id VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_private_messages_session_id ON private_messages(session_id);
CREATE INDEX IF NOT EXISTS idx_private_messages_account_id ON private_messages(account_id);
CREATE INDEX IF NOT EXISTS idx_private_messages_created_at ON private_messages(created_at);

CREATE TABLE IF NOT EXISTS direct_message_reply_tasks (
    id UUID PRIMARY KEY,
    session_id UUID NOT NULL REFERENCES private_message_sessions(id),
    inbound_message_id UUID REFERENCES private_messages(id),
    account_id UUID NOT NULL REFERENCES social_accounts(id),
    provider VARCHAR(32) NOT NULL,
    reply_text TEXT,
    generated_by VARCHAR(32) NOT NULL DEFAULT 'llm',
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    risk_level VARCHAR(32) NOT NULL DEFAULT 'low',
    error_message TEXT,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_dm_reply_tasks_session_id ON direct_message_reply_tasks(session_id);
CREATE INDEX IF NOT EXISTS idx_dm_reply_tasks_account_id ON direct_message_reply_tasks(account_id);
CREATE INDEX IF NOT EXISTS idx_dm_reply_tasks_status ON direct_message_reply_tasks(status);

CREATE TABLE IF NOT EXISTS outbox_jobs (
    id UUID PRIMARY KEY,
    job_type VARCHAR(64) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    retry_count INT NOT NULL DEFAULT 0,
    max_retry_count INT NOT NULL DEFAULT 5,
    next_retry_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_outbox_jobs_status ON outbox_jobs(status);
CREATE INDEX IF NOT EXISTS idx_outbox_jobs_job_type ON outbox_jobs(job_type);
CREATE INDEX IF NOT EXISTS idx_outbox_jobs_next_retry_at ON outbox_jobs(next_retry_at);
