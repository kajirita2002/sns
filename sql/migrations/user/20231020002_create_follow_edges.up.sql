CREATE TABLE IF NOT EXISTS FollowEdges
(
  Id          text    PRIMARY KEY,
  Follower text    NOT NULL REFERENCES Users(Id),
  Followee text    NOT NULL REFERENCES Users(Id),
  CreatedAt   bigint  NOT NULL DEFAULT EXTRACT(EPOCH FROM NOW()),
  DeletedAt   bigint  NOT NULL DEFAULT 0
);
