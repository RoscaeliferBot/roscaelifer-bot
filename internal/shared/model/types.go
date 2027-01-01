package model

import (
	"database/sql/driver"
	"fmt"
)

// Snowflake represents a 64-bit unsigned Discord ID stored as BIGINT in PostgreSQL
type Snowflake uint64

// Value implements the driver.Valuer interface (Go uint64 -> Postgres int64)
func (s Snowflake) Value() (driver.Value, error) {
	// Reinterprets the 64 bits as signed int64 without data loss
	return int64(s), nil
}

// Scan implements the sql.Scanner interface (Postgres int64 -> Go uint64)
func (s *Snowflake) Scan(value any) error {
	if value == nil {
		*s = 0
		return nil
	}

	switch v := value.(type) {
	case int64:
		// Reinterprets the signed int64 back to unsigned uint64
		*s = Snowflake(v)
		return nil
	default:
		return fmt.Errorf("failed to scan Snowflake: expected int64, got %T", value)
	}
}

// GormDataType tells GORM the default column type during AutoMigrate
func (Snowflake) GormDataType() string {
	return "bigint"
}
