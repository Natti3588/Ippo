CREATE TABLE learning_goals (
  id            BINARY(16) NOT NULL PRIMARY KEY,
  slug          VARCHAR(64) NOT NULL UNIQUE,
  name          VARCHAR(50) NOT NULL,
  display_order INT NOT NULL,
  CONSTRAINT chk_learning_goals_slug CHECK (REGEXP_LIKE(slug, '^[a-z0-9-]+$', 'c')),
  CONSTRAINT chk_learning_goals_name CHECK (CHAR_LENGTH(name) BETWEEN 1 AND 50)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

INSERT INTO learning_goals (id, slug, name, display_order) VALUES
  (0xA1A1A1A1A1A1A1A1A1A1A1A1A1A1A1A1, 'study-abroad', '海外留学', 10),
  (0xA2A2A2A2A2A2A2A2A2A2A2A2A2A2A2A2, 'toeic', 'TOEIC', 20),
  (0xA3A3A3A3A3A3A3A3A3A3A3A3A3A3A3A3, 'eiken', '英検', 30),
  (0xA4A4A4A4A4A4A4A4A4A4A4A4A4A4A4A4, 'toefl-ielts', 'TOEFL・IELTS', 40),
  (0xA5A5A5A5A5A5A5A5A5A5A5A5A5A5A5A5, 'conversation', '英会話', 50),
  (0xA6A6A6A6A6A6A6A6A6A6A6A6A6A6A6A6, 'business', '仕事', 60),
  (0xA7A7A7A7A7A7A7A7A7A7A7A7A7A7A7A7, 'travel', '海外旅行', 70);

CREATE TABLE user_learning_goals (
  user_id BINARY(16) NOT NULL,
  goal_id BINARY(16) NOT NULL,
  PRIMARY KEY (user_id, goal_id),
  INDEX idx_user_learning_goals_goal (goal_id),
  CONSTRAINT fk_user_learning_goals_user FOREIGN KEY (user_id)
    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_user_learning_goals_goal FOREIGN KEY (goal_id)
    REFERENCES learning_goals(id) ON DELETE CASCADE
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
