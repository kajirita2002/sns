CREATE TABLE IF NOT EXISTS Users
(
  Id          text    PRIMARY KEY,
  Username text    NOT NULL UNIQUE,
  Email text    NOT NULL UNIQUE,
  Bio text    NOT NULL,
  FlowerCount int64 NOT NULL DEFAULT 0,
  FlowingCount int64 NOT NULL DEFAULT 0,
  CreatedAt   bigint  NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
  UpdatedAt   bigint  NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
  DeletedAt   bigint  NOT NULL DEFAULT 0
);
