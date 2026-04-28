CREATE DATABASE IF NOT EXISTS homework_correction 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

USE homework_correction;

CREATE TABLE IF NOT EXISTS jobs (
    id VARCHAR(36) PRIMARY KEY,
    image_url VARCHAR(2048) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'processing',
    total_questions INT DEFAULT 0,
    completed_questions INT DEFAULT 0,
    total_score DECIMAL(5,2) DEFAULT 0,
    correct_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS questions (
    id VARCHAR(36) PRIMARY KEY,
    job_id VARCHAR(36) NOT NULL,
    question_number INT NOT NULL,
    question_type VARCHAR(20),
    subject VARCHAR(20),
    question_bbox JSON,
    answer_bbox JSON,
    question_text TEXT,
    user_answer TEXT,
    standard_answer TEXT,
    answer_analysis TEXT,
    question_ocr_confidence DECIMAL(3,2),
    answer_ocr_confidence DECIMAL(3,2),
    is_correct BOOLEAN,
    score DECIMAL(5,2) DEFAULT 0,
    full_score DECIMAL(5,2) DEFAULT 1.0,
    feedback TEXT,
    difficulty VARCHAR(10),
    knowledge_points JSON,
    status VARCHAR(20) DEFAULT 'processing',
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE,
    INDEX idx_job_id (job_id),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS external_calls (
    id INT AUTO_INCREMENT PRIMARY KEY,
    job_id VARCHAR(36) NOT NULL,
    question_id VARCHAR(36),
    service_name VARCHAR(50) NOT NULL,
    request_payload JSON,
    response_payload JSON,
    duration_ms INT,
    is_success BOOLEAN,
    error_message TEXT,
    retry_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_job_id (job_id),
    INDEX idx_service (service_name),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
