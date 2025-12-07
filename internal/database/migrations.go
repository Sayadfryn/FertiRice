package database

import (
	"database/sql"
	"fmt"
	"log"
)

type DB = sql.DB

type Migration struct {
	Version     int
	Description string
	Up          string
	Down        string
}


func getMigrations() []Migration {
	return []Migration{
		{
			Version:     1,
			Description: "Create users table",
			Up: `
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
			`,
			Down: "DROP TABLE IF EXISTS users;",
		},
		{
			Version:     2,
			Description: "Create fertilizers table",
			Up: `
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
			`,
			Down: "DROP TABLE IF EXISTS fertilizers;",
		},
		{
			Version:     3,
			Description: "Create recommendations table",
			Up: `
				CREATE TABLE IF NOT EXISTS recommendations (
					id VARCHAR(50) PRIMARY KEY,
					user_id VARCHAR(50) NOT NULL,
					variety_name VARCHAR(100) NOT NULL,
					land_area DECIMAL(10,2) NOT NULL COMMENT 'in hectares',
					
					soil_ph DECIMAL(4,2),
					soil_nitrogen DECIMAL(5,2),
					soil_phosphorus DECIMAL(8,2),
					soil_potassium DECIMAL(5,2),
					soil_c_organik DECIMAL(5,2),
					soil_temperature DECIMAL(5,2),
					soil_humidity DECIMAL(5,2),
					
					variety_n_requirement DECIMAL(8,2),
					variety_p_requirement DECIMAL(8,2),
					variety_k_requirement DECIMAL(8,2),
					variety_growth_duration INT,
					
					total_cost DECIMAL(12,2) NOT NULL,
					soil_analysis TEXT,
					
					created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
					
					FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
					INDEX idx_user_id (user_id),
					INDEX idx_variety (variety_name),
					INDEX idx_created_at (created_at)
				) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
			`,
			Down: "DROP TABLE IF EXISTS recommendations;",
		},
		{
			Version:     4,
			Description: "Create recommendation_fertilizers table",
			Up: `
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
			`,
			Down: "DROP TABLE IF EXISTS recommendation_fertilizers;",
		},
		{
			Version:     5,
			Description: "Create application_schedules table",
			Up: `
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
			`,
			Down: "DROP TABLE IF EXISTS application_schedules;",
		},
		{
			Version:     6,
			Description: "Insert default fertilizers",
			Up: `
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
			`,
			Down: "DELETE FROM fertilizers WHERE id IN ('FERT-UREA', 'FERT-SP36', 'FERT-KCL', 'FERT-NPK');",
		},
	}
}


func RunMigrations(db *DB) error {
	// Create migrations table jika belum ada
	if err := createMigrationsTable(db); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get migrations
	migrations := getMigrations()

	// Execute each migration
	for _, migration := range migrations {
		if err := executeMigration(db, migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", migration.Version, err)
		}
	}

	log.Println("All migrations completed successfully")
	return nil
}

func createMigrationsTable(db *DB) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INT PRIMARY KEY,
			description VARCHAR(255),
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`
	_, err := db.Exec(query)
	return err
}

func executeMigration(db *DB, migration Migration) error {
	if isMigrationApplied(db, migration.Version) {
		log.Printf("⏭️  Migration %d: %s (already applied)", migration.Version, migration.Description)
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	log.Printf("Running migration %d: %s", migration.Version, migration.Description)
	if _, err := tx.Exec(migration.Up); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	if err := recordMigration(tx, migration); err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("✅ Migration %d completed: %s", migration.Version, migration.Description)
	return nil
}

func isMigrationApplied(db *DB, version int) bool {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&count)
	return err == nil && count > 0
}

func recordMigration(tx *sql.Tx, migration Migration) error {
	query := "INSERT INTO schema_migrations (version, description) VALUES (?, ?)"
	_, err := tx.Exec(query, migration.Version, migration.Description)
	return err
}

func RollbackMigration(db *DB, version int) error {
	migrations := getMigrations()

	var migration *Migration
	for _, m := range migrations {
		if m.Version == version {
			migration = &m
			break
		}
	}

	if migration == nil {
		return fmt.Errorf("migration %d not found", version)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	log.Printf("⏮Rolling back migration %d: %s", version, migration.Description)
	if _, err := tx.Exec(migration.Down); err != nil {
		return fmt.Errorf("failed to rollback migration: %w", err)
	}

	if _, err := tx.Exec("DELETE FROM schema_migrations WHERE version = ?", version); err != nil {
		return fmt.Errorf("failed to remove migration record: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("✅ Migration %d rolled back successfully", version)
	return nil
}

func RollbackAll(db *DB) error {
	migrations := getMigrations()

	for i := len(migrations) - 1; i >= 0; i-- {
		if err := RollbackMigration(db, migrations[i].Version); err != nil {
			return err
		}
	}

	return nil
}


func GetMigrationStatus(db *DB) ([]MigrationStatus, error) {
	migrations := getMigrations()
	statuses := make([]MigrationStatus, len(migrations))

	for i, migration := range migrations {
		applied := isMigrationApplied(db, migration.Version)
		statuses[i] = MigrationStatus{
			Version:     migration.Version,
			Description: migration.Description,
			Applied:     applied,
		}
	}

	return statuses, nil
}

type MigrationStatus struct {
	Version     int
	Description string
	Applied     bool
}

func PrintMigrationStatus(db *DB) error {
	statuses, err := GetMigrationStatus(db)
	if err != nil {
		return err
	}

	log.Println("📋 Migration Status:")
	log.Println("=" + string(make([]byte, 60)) + "=")
	
	for _, status := range statuses {
		statusStr := "Not Applied"
		if status.Applied {
			statusStr = "Applied"
		}
		log.Printf("  %d. %s - %s", status.Version, status.Description, statusStr)
	}
	
	log.Println("=" + string(make([]byte, 60)) + "=")
	return nil
}