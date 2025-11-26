CREATE TABLE IF NOT EXISTS recipients
(
    `user_id`    CHAR(36)     NOT NULL,
    `email`      VARCHAR(255) NULL,
    `tg`         VARCHAR(255) NULL,
    `updated_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (`user_id`),
    INDEX `idx_email` (`email`),
    INDEX `idx_tg` (`tg`)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS notifications
(
    `id`             CHAR(36)        NOT NULL,
    `recipient_id`   CHAR(36)        NOT NULL,
    `channel`        INT             NOT NULL,
    `message`        TEXT            NOT NULL,
    `status`         INT             NOT NULL DEFAULT 0,
    `failure_reason` VARCHAR(255)    NULL,
    `created_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at`     DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `sent_at`        DATETIME        NULL,
    PRIMARY KEY (`id`),
    INDEX `idx_recipient_id` (`recipient_id`),
    INDEX `idx_channel` (`channel`),
    INDEX `idx_status` (`status`),
    CONSTRAINT `fk_notifications_recipient_id` FOREIGN KEY (`recipient_id`) REFERENCES `recipients` (`user_id`) ON DELETE CASCADE
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE utf8mb4_unicode_ci;