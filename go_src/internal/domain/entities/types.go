package entities

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type JSON map[string]interface{}

func (j JSON) Value() (driver.Value, error) {
	return json.Marshal(j)
}

func (j *JSON) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, j)
}

type PaginationFilter struct {
	Limit  int
	Offset int
}

func NewPaginationFilter(limit, offset *int) PaginationFilter {
	limDefault := 20
	if limit == nil {
		limit = &limDefault
	}
	offsetDefault := 0
	if offset == nil {
		offset = &offsetDefault
	}
	return PaginationFilter{
		Limit:  *limit,
		Offset: *offset,
	}
}

type FieldType string

const (
	FieldTypeString  FieldType = "string"
	FieldTypeNumber  FieldType = "number"
	FieldTypeDate    FieldType = "date"
	FieldTypeBoolean FieldType = "bool"
)

var TargetingFields map[FieldType]FieldType = map[FieldType]FieldType{
	FieldTypeString:  FieldTypeString,
	FieldTypeNumber:  FieldTypeNumber,
	FieldTypeDate:    FieldTypeDate,
	FieldTypeBoolean: FieldTypeBoolean,
}

type TargetingField struct {
	Fields map[string]FieldType `json:"fields" msgpack:"fields"`
}
type TimeSeriesPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Value     float64   `json:"value"`
	Variant   string    `json:"variant"`
}

func NewTargetingField(fieldType map[string]FieldType) (*TargetingField, error) {
	result := TargetingField{Fields: make(map[string]FieldType)}
	for k, v := range fieldType {
		switch v {
		case FieldTypeString:
			result.Fields[k] = FieldTypeString
		case FieldTypeNumber:
			result.Fields[k] = FieldTypeNumber
		case FieldTypeDate:
			result.Fields[k] = FieldTypeDate
		case FieldTypeBoolean:
			result.Fields[k] = FieldTypeBoolean
		default:
			return nil, &DomainError{
				Err:     ErrInvalidValue,
				Message: fmt.Sprintf("Unknown field type: %s", v),
			}
		}
	}
	return &result, nil
}
