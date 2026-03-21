-- Intentionally no index on posts.user_id to demonstrate slow queries.
CREATE TABLE users (
    id         SERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    email      TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE posts (
    id         SERIAL PRIMARY KEY,
    user_id    INTEGER     NOT NULL REFERENCES users (id),
    title      TEXT        NOT NULL,
    body       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO users (name, email)
SELECT
    'user_' || i,
    'user_' || i || '@example.com'
FROM generate_series(1, 100) AS i;

INSERT INTO posts (user_id, title, body)
SELECT
    u.id,
    'Post ' || p || ' by ' || u.name,
    'Lorem ipsum dolor sit amet, consectetur adipiscing elit. '
        || 'Sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. '
        || 'Post number ' || p || ' for user ' || u.name || '.'
FROM
    users u,
    generate_series(1, 5 + (hashtext(u.name) & 15)) AS p;
