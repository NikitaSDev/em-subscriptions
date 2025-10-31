CREATE TABLE IF NOT EXISTS subscriptions (
    id INTEGER PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    service_name VARCHAR(128) NOT NULL,
    user_id      VARCHAR(128) NOT NULL,
    price        INTEGER NOT NULL,
    start_date   VARCHAR(8) NOT NULL,
    finish_date  VARCHAR(8)
);