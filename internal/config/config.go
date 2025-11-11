package config

import (
    "database/sql"
    "fmt"
    "os"

    "github.com/joho/godotenv"
    _ "github.com/go-sql-driver/mysql"
    _ "github.com/mattn/go-sqlite3"
    _ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
    err := godotenv.Load()
    if err != nil {
        fmt.Println("⚠️  Tidak menemukan file .env, gunakan default environment.")
    }

    dbType := os.Getenv("DB_TYPE")
    var dsn string

    switch dbType {
    case "mysql":
        user := os.Getenv("DB_USER")
        pass := os.Getenv("DB_PASS")
        host := os.Getenv("DB_HOST")
        port := os.Getenv("DB_PORT")
        name := os.Getenv("DB_NAME")
        dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", user, pass, host, port, name)
        DB, err = sql.Open("mysql", dsn)

    case "sqlite":
        dsn = os.Getenv("SQLITE_PATH")
        DB, err = sql.Open("sqlite3", dsn)

    case "postgres":
        dsn = os.Getenv("POSTGRES_URL")
        DB, err = sql.Open("postgres", dsn)

    default:
        panic("❌ DB_TYPE tidak dikenal. Gunakan mysql/sqlite/postgres")
    }

    if err != nil {
        panic("❌ Gagal konek ke DB: " + err.Error())
    }

    if err := DB.Ping(); err != nil {
        panic("❌ Tidak dapat menghubungkan ke DB: " + err.Error())
    }

    fmt.Println("✅ Koneksi ke database", dbType, "berhasil!")
}
