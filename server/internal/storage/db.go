package storage

import (
	"database/sql"
	"log"

	pb "github.com/logflow/server/internal/proto"
	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	_, err = conn.Exec(`
		CREATE TABLE IF NOT EXISTS logs (
			id          TEXT PRIMARY KEY,
			timestamp   INTEGER,
			level       TEXT,
			source      TEXT,
			host        TEXT,
			message     TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_timestamp ON logs(timestamp);
		CREATE INDEX IF NOT EXISTS idx_level     ON logs(level);
		CREATE INDEX IF NOT EXISTS idx_host      ON logs(host);
	`)
	if err != nil {
		return nil, err
	}

	log.Println("[storage] SQLite ready at", path)
	return &DB{conn: conn}, nil
}

func (db *DB) Insert(entry *pb.LogEntry) error {
	_, err := db.conn.Exec(
		`INSERT OR IGNORE INTO logs (id, timestamp, level, source, host, message)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		entry.Id, entry.Timestamp, entry.Level,
		entry.Source, entry.Host, entry.Message,
	)
	return err
}

func (db *DB) Query(level, host, keyword string, limit int) ([]*pb.LogEntry, error) {
	query := `SELECT id, timestamp, level, source, host, message FROM logs WHERE 1=1`
	args := []any{}

	if level != "" {
		query += " AND level = ?"
		args = append(args, level)
	}
	if host != "" {
		query += " AND host = ?"
		args = append(args, host)
	}
	if keyword != "" {
		query += " AND message LIKE ?"
		args = append(args, "%"+keyword+"%")
	}

	query += " ORDER BY timestamp DESC LIMIT ?"
	args = append(args, limit)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []*pb.LogEntry
	for rows.Next() {
		e := &pb.LogEntry{}
		err := rows.Scan(&e.Id, &e.Timestamp, &e.Level, &e.Source, &e.Host, &e.Message)
		if err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}
