create table if not exists orders (
    order_uid VARCHAR(255) PRIMARY KEY,
    order_data JSONB NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);