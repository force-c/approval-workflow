package model

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// JSONMap 用于保存任意 JSON 对象，并按数据库方言自动选择 JSON 列类型。
type JSONMap map[string]any

// Value 实现 driver.Valuer。
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(m)
}

// Scan 实现 sql.Scanner。
func (m *JSONMap) Scan(value any) error {
	if value == nil {
		*m = JSONMap{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("scan JSONMap failed: unsupported type %T", value)
	}

	if len(data) == 0 {
		*m = JSONMap{}
		return nil
	}
	return json.Unmarshal(data, m)
}

// GormDataType 标记通用逻辑数据类型。
func (JSONMap) GormDataType() string {
	return "json"
}

// GormDBDataType 按数据库方言返回物理列类型。
func (JSONMap) GormDBDataType(db *gorm.DB, _ *schema.Field) string {
	switch db.Dialector.Name() {
	case "postgres":
		return "JSONB"
	case "mysql":
		return "JSON"
	default:
		return "JSON"
	}
}

// GormValue 确保写库时按 JSON 序列化。
func (m JSONMap) GormValue(_ context.Context, _ *gorm.DB) clause.Expr {
	value, _ := m.Value()
	return clause.Expr{SQL: "?", Vars: []any{value}}
}

// JSONStrings 用于保存字符串数组，并按数据库方言自动选择 JSON 列类型。
type JSONStrings []string

// Value 实现 driver.Valuer。
func (s JSONStrings) Value() (driver.Value, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(s)
}

// Scan 实现 sql.Scanner。
func (s *JSONStrings) Scan(value any) error {
	if value == nil {
		*s = JSONStrings{}
		return nil
	}

	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("scan JSONStrings failed: unsupported type %T", value)
	}

	if len(data) == 0 {
		*s = JSONStrings{}
		return nil
	}
	return json.Unmarshal(data, s)
}

// GormDataType 标记通用逻辑数据类型。
func (JSONStrings) GormDataType() string {
	return "json"
}

// GormDBDataType 按数据库方言返回物理列类型。
func (JSONStrings) GormDBDataType(db *gorm.DB, _ *schema.Field) string {
	switch db.Dialector.Name() {
	case "postgres":
		return "JSONB"
	case "mysql":
		return "JSON"
	default:
		return "JSON"
	}
}

// GormValue 确保写库时按 JSON 序列化。
func (s JSONStrings) GormValue(_ context.Context, _ *gorm.DB) clause.Expr {
	value, _ := s.Value()
	return clause.Expr{SQL: "?", Vars: []any{value}}
}
