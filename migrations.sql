    -- ============================================
-- FertiRice Database Migrations
-- Manual SQL Script (jika diperlukan)
-- ============================================

-- Create Database
CREATE DATABASE IF NOT EXISTS fertirice_db
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

USE fertirice_db;

-- ============================================
-- 1. Users Table
-- ============================================
CREATE TABLE IF NOT EXISTS users (
    id VARCHAR(50) PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_email (email),
    INDEX idx_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 2. Fertilizers Table
-- ============================================
CREATE TABLE IF NOT EXISTS fertilizers (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type ENUM('Nitrogen', 'Phosphorus', 'Potassium', 'NPK') NOT NULL,
    n_content DECIMAL(5,2) DEFAULT 0.00 COMMENT 'Nitrogen content (%)',
    p_content DECIMAL(5,2) DEFAULT 0.00 COMMENT 'Phosphorus content (%)',
    k_content DECIMAL(5,2) DEFAULT 0.00 COMMENT 'Potassium content (%)',
    price_per_kg DECIMAL(10,2) NOT NULL COMMENT 'Price in IDR',
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_type (type),
    INDEX idx_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 3. Recommendations Table
-- ============================================
CREATE TABLE IF NOT EXISTS recommendations (
    id VARCHAR(50) PRIMARY KEY,
    user_id VARCHAR(50) NOT NULL,
    variety_name VARCHAR(100) NOT NULL,
    land_area DECIMAL(10,2) NOT NULL COMMENT 'in hectares',
    
    -- Soil Data
    soil_ph DECIMAL(4,2),
    soil_nitrogen DECIMAL(5,2),
    soil_phosphorus DECIMAL(8,2),
    soil_potassium DECIMAL(5,2),
    soil_c_organik DECIMAL(5,2),
    soil_temperature DECIMAL(5,2),
    soil_humidity DECIMAL(5,2),
    
    -- Variety Requirements
    variety_n_requirement DECIMAL(8,2),
    variety_p_requirement DECIMAL(8,2),
    variety_k_requirement DECIMAL(8,2),
    variety_growth_duration INT,
    
    -- Results
    total_cost DECIMAL(12,2) NOT NULL,
    soil_analysis TEXT,
    
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    INDEX idx_user_id (user_id),
    INDEX idx_variety (variety_name),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 4. Recommendation Fertilizers Table
-- ============================================
CREATE TABLE IF NOT EXISTS recommendation_fertilizers (
    id INT AUTO_INCREMENT PRIMARY KEY,
    recommendation_id VARCHAR(50) NOT NULL,
    fertilizer_name VARCHAR(100) NOT NULL,
    dose_per_ha DECIMAL(10,2) NOT NULL COMMENT 'kg/ha',
    total_dose DECIMAL(10,2) NOT NULL COMMENT 'kg',
    cost DECIMAL(12,2) NOT NULL COMMENT 'IDR',
    n_content DECIMAL(5,2),
    p_content DECIMAL(5,2),
    k_content DECIMAL(5,2),
    
    FOREIGN KEY (recommendation_id) REFERENCES recommendations(id) ON DELETE CASCADE,
    INDEX idx_recommendation (recommendation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 5. Application Schedules Table
-- ============================================
CREATE TABLE IF NOT EXISTS application_schedules (
    id INT AUTO_INCREMENT PRIMARY KEY,
    recommendation_id VARCHAR(50) NOT NULL,
    phase VARCHAR(50) NOT NULL,
    days_after INT NOT NULL,
    n_percent DECIMAL(5,2),
    p_percent DECIMAL(5,2),
    k_percent DECIMAL(5,2),
    description TEXT,
    
    FOREIGN KEY (recommendation_id) REFERENCES recommendations(id) ON DELETE CASCADE,
    INDEX idx_recommendation (recommendation_id),
    INDEX idx_phase (phase)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- ============================================
-- 6. Insert Default Fertilizers
-- ============================================
INSERT INTO fertilizers (id, name, type, n_content, p_content, k_content, price_per_kg, description) VALUES
('FERT-UREA', 'Urea', 'Nitrogen', 46.00, 0.00, 0.00, 2500.00, 'Pupuk nitrogen utama untuk pertumbuhan vegetatif'),
('FERT-SP36', 'SP-36', 'Phosphorus', 0.00, 36.00, 0.00, 3200.00, 'Pupuk fosfor untuk pembungaan dan pembuahan'),
('FERT-KCL', 'KCl', 'Potassium', 0.00, 0.00, 60.00, 4500.00, 'Pupuk kalium untuk kualitas bulir'),
('FERT-NPK', 'NPK Phonska', 'NPK', 15.00, 15.00, 15.00, 3800.00, 'Pupuk majemuk lengkap')
ON DUPLICATE KEY UPDATE
    name = VALUES(name),
    type = VALUES(type),
    n_content = VALUES(n_content),
    p_content = VALUES(p_content),
    k_content = VALUES(k_content),
    price_per_kg = VALUES(price_per_kg),
    description = VALUES(description);

-- ============================================
-- Verify Tables
-- ============================================
SHOW TABLES;

-- Show table structures
DESCRIBE users;
DESCRIBE fertilizers;
DESCRIBE recommendations;
DESCRIBE recommendation_fertilizers;
DESCRIBE application_schedules;

-- Check default data
SELECT * FROM fertilizers;

-- ============================================
-- Sample Queries
-- ============================================

-- Get all users
SELECT id, username, email, created_at FROM users;

-- Get all recommendations for a user
SELECT 
    r.id,
    r.variety_name,
    r.land_area,
    r.total_cost,
    r.created_at,
    COUNT(rf.id) as fertilizer_count
FROM recommendations r
LEFT JOIN recommendation_fertilizers rf ON r.id = rf.recommendation_id
WHERE r.user_id = 'USER_ID_HERE'
GROUP BY r.id
ORDER BY r.created_at DESC;

-- Get recommendation detail with fertilizers
SELECT 
    r.*,
    rf.fertilizer_name,
    rf.dose_per_ha,
    rf.total_dose,
    rf.cost
FROM recommendations r
LEFT JOIN recommendation_fertilizers rf ON r.id = rf.recommendation_id
WHERE r.id = 'RECOMMENDATION_ID_HERE';

-- Get application schedule
SELECT * FROM application_schedules
WHERE recommendation_id = 'RECOMMENDATION_ID_HERE'
ORDER BY days_after;

-- ============================================
-- Cleanup (USE WITH CAUTION!)
-- ============================================

-- Drop all tables (reverse order due to foreign keys)
-- DROP TABLE IF EXISTS application_schedules;
-- DROP TABLE IF EXISTS recommendation_fertilizers;
-- DROP TABLE IF EXISTS recommendations;
-- DROP TABLE IF EXISTS fertilizers;
-- DROP TABLE IF EXISTS users;

-- Drop database
-- DROP DATABASE IF EXISTS fertirice_db;