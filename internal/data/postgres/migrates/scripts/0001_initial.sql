-- +migrate Up

CREATE TABLE user_roles
(
    role_id BIGSERIAL NOT NULL PRIMARY KEY,
    name    TEXT      NOT NULL
);

CREATE TABLE users
(
    user_id     BIGSERIAL NOT NULL PRIMARY KEY,
    role_id     BIGINT    NOT NULL REFERENCES user_roles (role_id),
    name        TEXT      NOT NULL,
    surname     TEXT      NOT NULL,
    username    TEXT      NOT NULL UNIQUE,
    email       TEXT      NOT NULL UNIQUE,
    password    TEXT      NOT NULL,
    avatar_link TEXT
);

CREATE TABLE followers
(
    source_id BIGINT NOT NULL REFERENCES users (user_id),
    target_id BIGINT NOT NULL REFERENCES users (user_id),
    PRIMARY KEY (source_id, target_id),
    CHECK (source_id != target_id)
);

CREATE TABLE posts
(
    post_id        BIGSERIAL             NOT NULL PRIMARY KEY,
    user_id        BIGINT                NOT NULL REFERENCES users (user_id),
    source_post_id BIGINT,
    message        TEXT                  NOT NULL,
    creation_date  BIGINT                NOT NULL,
    is_deleted     BOOLEAN DEFAULT FALSE NOT NULL
);

CREATE TABLE likes
(
    post_id BIGINT NOT NULL REFERENCES posts (post_id),
    user_id BIGINT NOT NULL REFERENCES users (user_id),
    PRIMARY KEY (post_id, user_id)
);

-- +migrate Down

DROP TABLE likes;
DROP TABLE posts;
DROP TABLE followers;
DROP TABLE users;
DROP TABLE user_roles;
