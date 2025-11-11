package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// Подключение к БД
func InitDB() (*sql.DB, error) {
	// Читаем параметры из переменных окружения или используем дефолтные
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "postgres")
	dbname := getEnv("DB_NAME", "orgon_map")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Проверяем подключение
	if err := db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}

// Создание таблиц
func CreateTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS peers (
		id SERIAL PRIMARY KEY,
		host VARCHAR(255) NOT NULL,
		port INTEGER NOT NULL,
		node_id VARCHAR(255),
		active BOOLEAN DEFAULT false,
		manual_added BOOLEAN DEFAULT false,
		last_checked TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(host, port)
	);

	CREATE INDEX IF NOT EXISTS idx_peers_host_port ON peers(host, port);
	CREATE INDEX IF NOT EXISTS idx_peers_last_checked ON peers(last_checked);
	`

	_, err := db.Exec(query)
	return err
}

// Получить все пиры
func GetAllPeers(db *sql.DB) ([]Peer, error) {
	query := `SELECT id, host, port, node_id, active, manual_added, last_checked, created_at, updated_at 
	          FROM peers ORDER BY created_at DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var peers []Peer
	for rows.Next() {
		var p Peer
		var nodeID sql.NullString
		err := rows.Scan(&p.ID, &p.Host, &p.Port, &nodeID, &p.Active, &p.ManualAdded, 
			&p.LastChecked, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		if nodeID.Valid {
			p.NodeID = nodeID.String
		}
		peers = append(peers, p)
	}

	return peers, nil
}

// Добавить пир
func AddPeer(db *sql.DB, host string, port int, manualAdded bool) error {
	// Убираем "/" в начале если есть
	host = strings.TrimPrefix(host, "/")
	
	// Игнорируем localhost и локальные адреса
	if host == "127.0.0.1" || host == "localhost" || strings.HasPrefix(host, "10.") {
		return nil
	}

	query := `
		INSERT INTO peers (host, port, manual_added, updated_at) 
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (host, port) 
		DO UPDATE SET 
			manual_added = CASE WHEN peers.manual_added = true THEN true ELSE EXCLUDED.manual_added END,
			updated_at = EXCLUDED.updated_at
	`

	_, err := db.Exec(query, host, port, manualAdded, time.Now())
	return err
}

// Обновить информацию о пире после проверки
func UpdatePeerInfo(db *sql.DB, host string, port int, nodeID string, active bool) error {
	host = strings.TrimPrefix(host, "/")
	
	query := `
		UPDATE peers 
		SET node_id = $1, active = $2, last_checked = $3, updated_at = $4
		WHERE host = $5 AND port = $6
	`

	_, err := db.Exec(query, nodeID, active, time.Now(), time.Now(), host, port)
	return err
}

// Удалить пир
func DeletePeer(db *sql.DB, host string, port int) error {
	host = strings.TrimPrefix(host, "/")
	
	query := `DELETE FROM peers WHERE host = $1 AND port = $2`
	_, err := db.Exec(query, host, port)
	return err
}

// Проверить существует ли пир
func PeerExists(db *sql.DB, host string, port int) (bool, error) {
	host = strings.TrimPrefix(host, "/")
	
	query := `SELECT EXISTS(SELECT 1 FROM peers WHERE host = $1 AND port = $2)`
	var exists bool
	err := db.QueryRow(query, host, port).Scan(&exists)
	return exists, err
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

