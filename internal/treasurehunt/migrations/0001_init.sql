CREATE TABLE `users` (`id` integer PRIMARY KEY AUTOINCREMENT,`email` text NOT NULL,`first_name` text NOT NULL DEFAULT "",`last_name` text NOT NULL DEFAULT "",`password_hash` text NOT NULL,`admin` numeric NOT NULL DEFAULT false,`flagged_at` datetime,`flag_reason` text NOT NULL DEFAULT "",`created_at` datetime,`updated_at` datetime);

CREATE UNIQUE INDEX `idx_users_email` ON `users`(`email`);

CREATE TABLE `locations` (`id` integer PRIMARY KEY AUTOINCREMENT,`name` text NOT NULL,`city` text NOT NULL,`country` text NOT NULL,`lat` real NOT NULL,`long` real NOT NULL,`description` text NOT NULL DEFAULT "",`reasoning` text NOT NULL DEFAULT "",`difficulty` text NOT NULL DEFAULT "easy",`unlock_radius` integer,`avg_player_lat` real,`avg_player_lng` real,`confidence_score` real NOT NULL DEFAULT 0.5,`usage_count` integer NOT NULL DEFAULT 0,`verification_state` text NOT NULL DEFAULT "ai_generated",`tags` text NOT NULL DEFAULT '[]',`created_at` datetime,`updated_at` datetime);

CREATE INDEX `idx_locations_lat_long` ON `locations`(`lat`,`long`);

CREATE INDEX `idx_locations_country` ON `locations`(`country`);

CREATE INDEX `idx_locations_city` ON `locations`(`city`);

CREATE TABLE `hunts` (`id` integer PRIMARY KEY AUTOINCREMENT,`name` text NOT NULL,`description` text NOT NULL DEFAULT "",`status` text NOT NULL DEFAULT "draft",`difficulty` text NOT NULL DEFAULT "easy",`hunt_type` text NOT NULL DEFAULT "for_fun",`language` text NOT NULL DEFAULT "en",`estimated_duration_min` integer,`completion_message` text NOT NULL DEFAULT "",`treasure_location` text NOT NULL DEFAULT "",`treasure_access_code` text NOT NULL DEFAULT "",`treasure_hint` text NOT NULL DEFAULT "",`treasure_image_key` text NOT NULL DEFAULT "",`treasure_image_type` text NOT NULL DEFAULT "",`treasure_claimed_at` datetime,`treasure_claimed_by` text NOT NULL DEFAULT "",`tags` text NOT NULL DEFAULT '[]',`created_at` datetime,`updated_at` datetime);

CREATE INDEX `idx_hunts_status` ON `hunts`(`status`);

CREATE TABLE `clues` (`id` integer PRIMARY KEY AUTOINCREMENT,`hunt_id` integer NOT NULL,`location_id` integer NOT NULL,`title` text NOT NULL DEFAULT "",`riddle` text NOT NULL DEFAULT "",`description` text NOT NULL DEFAULT "",`difficulty` text NOT NULL DEFAULT "easy",`hints` text NOT NULL DEFAULT '[]',`fun_fact` text NOT NULL DEFAULT "",`reasoning` text NOT NULL DEFAULT "",`created_at` datetime,`updated_at` datetime,CONSTRAINT `fk_clues_hunt` FOREIGN KEY (`hunt_id`) REFERENCES `hunts`(`id`) ON DELETE CASCADE,CONSTRAINT `fk_clues_location` FOREIGN KEY (`location_id`) REFERENCES `locations`(`id`) ON DELETE CASCADE);

CREATE INDEX `idx_clues_location_id` ON `clues`(`location_id`);

CREATE UNIQUE INDEX `idx_clues_hunt_location` ON `clues`(`hunt_id`,`location_id`);

CREATE INDEX `idx_clues_hunt_id` ON `clues`(`hunt_id`);

CREATE TABLE `adventures` (`id` integer PRIMARY KEY AUTOINCREMENT,`user_id` integer NOT NULL,`hunt_id` integer NOT NULL,`status` text NOT NULL DEFAULT "in_progress",`current_clue_id` integer,`solved_clue_ids` text NOT NULL DEFAULT '[]',`revealed_hints` text NOT NULL DEFAULT '[]',`hints_used` integer NOT NULL DEFAULT 0,`last_hint_revealed_at` datetime,`claim_token` text NOT NULL DEFAULT "",`claim_token_expires_at` datetime,`last_check_at` datetime,`last_check_lat` real,`last_check_long` real,`last_check_accuracy` real,`created_at` datetime,`updated_at` datetime,CONSTRAINT `fk_adventures_user` FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE,CONSTRAINT `fk_adventures_hunt` FOREIGN KEY (`hunt_id`) REFERENCES `hunts`(`id`) ON DELETE CASCADE,CONSTRAINT `fk_adventures_current_clue` FOREIGN KEY (`current_clue_id`) REFERENCES `clues`(`id`) ON DELETE SET NULL);

CREATE INDEX `idx_adventures_current_clue_id` ON `adventures`(`current_clue_id`);

CREATE INDEX `idx_adventures_status` ON `adventures`(`status`);

CREATE INDEX `idx_adventures_hunt_id` ON `adventures`(`hunt_id`);

CREATE INDEX `idx_adventures_user_id` ON `adventures`(`user_id`);

CREATE TABLE `teams` (`id` integer PRIMARY KEY AUTOINCREMENT,`name` text NOT NULL,`invite_code` text NOT NULL,`created_at` datetime,`updated_at` datetime);

CREATE UNIQUE INDEX `idx_teams_invite_code` ON `teams`(`invite_code`);

CREATE UNIQUE INDEX `idx_teams_lower_name` ON `teams`(lower(name));

CREATE TABLE `team_memberships` (`id` integer PRIMARY KEY AUTOINCREMENT,`team_id` integer NOT NULL,`user_id` integer NOT NULL,`created_at` datetime,`updated_at` datetime,CONSTRAINT `fk_team_memberships_team` FOREIGN KEY (`team_id`) REFERENCES `teams`(`id`) ON DELETE CASCADE,CONSTRAINT `fk_team_memberships_user` FOREIGN KEY (`user_id`) REFERENCES `users`(`id`) ON DELETE CASCADE);

CREATE UNIQUE INDEX `idx_team_memberships_user_id` ON `team_memberships`(`user_id`);

CREATE INDEX `idx_team_memberships_team_id` ON `team_memberships`(`team_id`);


CREATE UNIQUE INDEX `idx_adventures_one_in_progress` ON `adventures`(`user_id`,`hunt_id`) WHERE status = 'in_progress';

