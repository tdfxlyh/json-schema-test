package schema

import (
	"encoding/json"
	"fmt"
	"github.com/xeipuuv/gojsonschema"
)

func ValidateJsonSchemaMatch(schema, jsonData string) (res bool, err error) {
	// 验证参数是否为合法json字符串
	if legal, err := validateJsonLegal(schema); !legal {
		return false, fmt.Errorf("schema invalid, %+v", err)
	}
	if legal, err := validateJsonLegal(jsonData); !legal {
		return false, fmt.Errorf("json string invalid, %+v", err)
	}
	// 匹配验证
	schemaLoader := gojsonschema.NewStringLoader(schema)
	dataLoader := gojsonschema.NewStringLoader(jsonData)
	result, err := gojsonschema.Validate(schemaLoader, dataLoader)
	if err != nil {
		return false, fmt.Errorf("validate failed, %+v", err)
	}
	if result.Valid() {
		return true, nil
	}
	errMsg := ""
	for _, desc := range result.Errors() {
		errMsg += fmt.Sprintf("- %s\n", desc)
	}
	return false, fmt.Errorf("%s", errMsg)
}

func validateJsonLegal(jsonStr string) (bool, error) {
	if jsonStr == "" {
		return false, EmptyString
	}
	var data json.RawMessage
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return false, err
	}
	return true, nil
}
