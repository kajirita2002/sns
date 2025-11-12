CREATE TABLE IF NOT EXISTS Posts
(
  Id          text    PRIMARY KEY,
  Title text    NOT NULL UNIQUE,
  Body text    NOT NULL UNIQUE,
  CreatedAt   bigint  NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
  UpdatedAt   bigint  NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
  DeletedAt   bigint  NOT NULL DEFAULT 0
);
