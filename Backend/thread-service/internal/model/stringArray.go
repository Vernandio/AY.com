package model

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type StringArray []string

func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = StringArray{}
		return nil
	}

	strValue, ok := value.(string)
	if !ok {
		return fmt.Errorf("failed to scan value %v into StringArray", value)
	}

	strValue = strings.Trim(strValue, "{}")
	if strValue == "" {
		*s = StringArray{}
		return nil
	}

	*s = strings.Split(strValue, ",")
	return nil
}

func (s StringArray) Value() (driver.Value, error) {
	return "{" + strings.Join(s, ",") + "}", nil
}
