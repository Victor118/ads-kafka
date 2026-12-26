-- The users service owns the users schema of the shared database, through its own role. Other services get no
-- right on it: they learn about users from the events of users-api, not by reading this table.
CREATE ROLE users LOGIN PASSWORD 'users';
CREATE SCHEMA users AUTHORIZATION users;

-- Created by the users role, so that it owns the table.
SET ROLE users;

CREATE TABLE users.users (
    id         UUID        PRIMARY KEY,
    nickname   TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

RESET ROLE;
