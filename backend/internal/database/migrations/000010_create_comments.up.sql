CREATE TABLE comments (
  id         BINARY(16) NOT NULL PRIMARY KEY,
  post_id    BINARY(16) NOT NULL,
  author_id  BINARY(16) NOT NULL,
  body       VARCHAR(500) NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NULL DEFAULT NULL,
  INDEX idx_comments_post_created_id (post_id, created_at, id),
  INDEX idx_comments_author (author_id),
  CONSTRAINT fk_comments_post FOREIGN KEY (post_id)
    REFERENCES posts(id) ON DELETE CASCADE,
  CONSTRAINT fk_comments_author FOREIGN KEY (author_id)
    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_comments_body CHECK (CHAR_LENGTH(body) BETWEEN 1 AND 500)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
