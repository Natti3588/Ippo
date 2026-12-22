CREATE TABLE conversations (
  id           BINARY(16) NOT NULL PRIMARY KEY,
  user_low_id  BINARY(16) NOT NULL,
  user_high_id BINARY(16) NOT NULL,
  created_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uq_conversations_users (user_low_id, user_high_id),
  INDEX idx_conversations_user_high (user_high_id),
  CONSTRAINT fk_conversations_user_low FOREIGN KEY (user_low_id)
    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_conversations_user_high FOREIGN KEY (user_high_id)
    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_conversations_user_order CHECK (user_low_id < user_high_id)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

CREATE TABLE conversation_members (
  user_id              BINARY(16) NOT NULL,
  conversation_id      BINARY(16) NOT NULL,
  last_read_message_id BINARY(16) NOT NULL DEFAULT 0x00000000000000000000000000000000,
  PRIMARY KEY (user_id, conversation_id),
  INDEX idx_conversation_members_conversation (conversation_id),
  CONSTRAINT fk_conversation_members_user FOREIGN KEY (user_id)
    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_conversation_members_conversation FOREIGN KEY (conversation_id)
    REFERENCES conversations(id) ON DELETE CASCADE
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;

CREATE TABLE messages (
  id              BINARY(16) NOT NULL PRIMARY KEY,
  conversation_id BINARY(16) NOT NULL,
  sender_id       BINARY(16) NOT NULL,
  body            VARCHAR(500) NOT NULL,
  created_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_messages_conversation_id (conversation_id, id),
  INDEX idx_messages_sender (sender_id),
  CONSTRAINT fk_messages_conversation FOREIGN KEY (conversation_id)
    REFERENCES conversations(id) ON DELETE CASCADE,
  CONSTRAINT fk_messages_sender FOREIGN KEY (sender_id)
    REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT chk_messages_body CHECK (CHAR_LENGTH(body) BETWEEN 1 AND 500)
) DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
