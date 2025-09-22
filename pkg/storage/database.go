// pkg/storage/database.go
package storage

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/lib/pq"
	_ "github.com/go-sql-driver/mysql"
	"github.com/sirupsen/logrus"
	"github.com/yourusername/quicsync/pkg/config"
	"github.com/yourusername/quicsync/pkg/types"
)

type Database struct {
	db     *sql.DB
	driver string
	logger *logrus.Logger
}

func NewDatabase(cfg config.DatabaseConfig, logger *logrus.Logger) (*Database, error) {
	var dsn string
	
	switch cfg.Driver {
	case "postgres":
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode)
	case "mysql":
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s",
			cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", cfg.Driver)
	}

	db, err := sql.Open(cfg.Driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Database{
		db:     db,
		driver: cfg.Driver,
		logger: logger,
	}, nil
}

func (d *Database) ApplyChange(change types.ChangeEvent) error {
	switch change.Operation {
	case "INSERT":
		return d.insert(change)
	case "UPDATE":
		return d.update(change)
	case "DELETE":
		return d.delete(change)
	default:
		return fmt.Errorf("unsupported operation: %s", change.Operation)
	}
}

func (d *Database) insert(change types.ChangeEvent) error {
	if change.NewData == nil {
		return fmt.Errorf("no new data for INSERT operation")
	}

	columns := make([]string, 0, len(change.NewData))
	placeholders := make([]string, 0, len(change.NewData))
	values := make([]interface{}, 0, len(change.NewData))

	i := 1
	for col, val := range change.NewData {
		columns = append(columns, col)
		if d.driver == "postgres" {
			placeholders = append(placeholders, fmt.Sprintf("$%d", i))
		} else {
			placeholders = append(placeholders, "?")
		}
		values = append(values, val)
		i++
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		change.Table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "))

	d.logger.Debugf("Executing INSERT: %s with values: %v", query, values)

	_, err := d.db.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to execute INSERT: %w", err)
	}

	return nil
}

func (d *Database) update(change types.ChangeEvent) error {
	if change.NewData == nil || change.PrimaryKey == nil {
		return fmt.Errorf("missing data for UPDATE operation")
	}

	setParts := make([]string, 0, len(change.NewData))
	whereParts := make([]string, 0, len(change.PrimaryKey))
	values := make([]interface{}, 0, len(change.NewData)+len(change.PrimaryKey))

	i := 1
	// SET clause
	for col, val := range change.NewData {
		if d.driver == "postgres" {
			setParts = append(setParts, fmt.Sprintf("%s = $%d", col, i))
		} else {
			setParts = append(setParts, fmt.Sprintf("%s = ?", col))
		}
		values = append(values, val)
		i++
	}

	// WHERE clause
	for col, val := range change.PrimaryKey {
		if d.driver == "postgres" {
			whereParts = append(whereParts, fmt.Sprintf("%s = $%d", col, i))
		} else {
			whereParts = append(whereParts, fmt.Sprintf("%s = ?", col))
		}
		values = append(values, val)
		i++
	}

	query := fmt.Sprintf("UPDATE %s SET %s WHERE %s",
		change.Table,
		strings.Join(setParts, ", "),
		strings.Join(whereParts, " AND "))

	d.logger.Debugf("Executing UPDATE: %s with values: %v", query, values)

	result, err := d.db.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to execute UPDATE: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		d.logger.Warnf("UPDATE affected 0 rows for table %s", change.Table)
	}

	return nil
}

func (d *Database) delete(change types.ChangeEvent) error {
	if change.PrimaryKey == nil {
		return fmt.Errorf("missing primary key for DELETE operation")
	}

	whereParts := make([]string, 0, len(change.PrimaryKey))
	values := make([]interface{}, 0, len(change.PrimaryKey))

	i := 1
	for col, val := range change.PrimaryKey {
		if d.driver == "postgres" {
			whereParts = append(whereParts, fmt.Sprintf("%s = $%d", col, i))
		} else {
			whereParts = append(whereParts, fmt.Sprintf("%s = ?", col))
		}
		values = append(values, val)
		i++
	}

	query := fmt.Sprintf("DELETE FROM %s WHERE %s",
		change.Table,
		strings.Join(whereParts, " AND "))

	d.logger.Debugf("Executing DELETE: %s with values: %v", query, values)

	result, err := d.db.Exec(query, values...)
	if err != nil {
		return fmt.Errorf("failed to execute DELETE: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		d.logger.Warnf("DELETE affected 0 rows for table %s", change.Table)
	}

	return nil
}

func (d *Database) GetTableSchema(tableName string) (map[string]string, error) {
	var query string
	schema := make(map[string]string)

	switch d.driver {
	case "postgres":
		query = `
			SELECT column_name, data_type 
			FROM information_schema.columns 
			WHERE table_name = $1 
			ORDER BY ordinal_position`
	case "mysql":
		query = `
			SELECT column_name, data_type 
			FROM information_schema.columns 
			WHERE table_name = ? 
			ORDER BY ordinal_position`
	default:
		return nil, fmt.Errorf("unsupported driver for schema query: %s", d.driver)
	}

	rows, err := d.db.Query(query, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query table schema: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var columnName, dataType string
		if err := rows.Scan(&columnName, &dataType); err != nil {
			return nil, fmt.Errorf("failed to scan schema row: %w", err)
		}
		schema[columnName] = dataType
	}

	return schema, nil
}

func (d *Database) GetPrimaryKeyColumns(tableName string) ([]string, error) {
	var query string
	var columns []string

	switch d.driver {
	case "postgres":
		query = `
			SELECT kcu.column_name
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu 
				ON tc.constraint_name = kcu.constraint_name
			WHERE tc.constraint_type = 'PRIMARY KEY'
				AND tc.table_name = $1
			ORDER BY kcu.ordinal_position`
	case "mysql":
		query = `
			SELECT column_name
			FROM information_schema.key_column_usage
			WHERE constraint_name = 'PRIMARY'
				AND table_name = ?
			ORDER BY ordinal_position`
	default:
		return nil, fmt.Errorf("unsupported driver for primary key query: %s", d.driver)
	}

	rows, err := d.db.Query(query, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to query primary keys: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var columnName string
		if err := rows.Scan(&columnName); err != nil {
			return nil, fmt.Errorf("failed to scan primary key row: %w", err)
		}
		columns = append(columns, columnName)
	}

	return columns, nil
}

func (d *Database) Close() error {
	return d.db.Close()
}

// Helper function to check if a table exists
func (d *Database) TableExists(tableName string) (bool, error) {
	var query string
	var exists bool

	switch d.driver {
	case "postgres":
		query = "SELECT EXISTS (SELECT FROM information_schema.tables WHERE table_name = $1)"
	case "mysql":
		query = "SELECT EXISTS (SELECT * FROM information_schema.tables WHERE table_name = ?)"
	default:
		return false, fmt.Errorf("unsupported driver: %s", d.driver)
	}

	err := d.db.QueryRow(query, tableName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check table existence: %w", err)
	}

	return exists, nil
}