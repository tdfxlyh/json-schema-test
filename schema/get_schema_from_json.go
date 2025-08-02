package schema

import (
	"encoding/json"
	"fmt"
	"github.com/invopop/jsonschema"
	orderedmap "github.com/wk8/go-ordered-map/v2"
	"reflect"
)

// GetSchemaFromJSON 从JSON字符串生成精确的JSON Schema
func GetSchemaFromJSON(jsonStr string) (schema *jsonschema.Schema, schemaStr string, err error) {
	if jsonStr == "" {
		return nil, "", EmptyString
	}
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, "", fmt.Errorf("failed to parse JSON: %v", err)
	}
	// 递归构建Schema
	schema = buildSchema(data)
	// 补充version信息
	schema.Version = "https://json-schema.org/draft/2020-12/schema"
	return schema, marshalString(schema), nil
}

// GenSchemaFromJSONWithOtherSchema 从JSON字符串生成精确的JSON Schema,公共信息使用另一个schema的信息
func GenSchemaFromJSONWithOtherSchema(jsonStr string, otherSchemaStr string) (schema *jsonschema.Schema, schemaStr string, err error) {
	if err = json.Unmarshal([]byte(otherSchemaStr), &schema); err != nil {
		return nil, "", fmt.Errorf("other_schema_str failed to parse JSON: %v", err)
	}
	var data interface{}
	if err = json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, "", fmt.Errorf("json_str failed to parse JSON: %v", err)
	}
	// 递归构建Schema
	newSchema := buildSchema(data)
	// 更新关键数据
	schema.Properties = newSchema.Properties
	schema.Items = newSchema.Items
	schema.Type = newSchema.Type

	return schema, marshalString(schema), nil
}

// 递归根据值类型构建Schema
func buildSchema(data interface{}) (schema *jsonschema.Schema) {
	defer func() {
		// 为每个字段加上必选
		schemaRequired(schema, data)
	}()
	if data == nil {
		return &jsonschema.Schema{Type: "null"}
	}
	valType := reflect.TypeOf(data).Kind()
	switch valType {
	case reflect.String:
		return &jsonschema.Schema{Type: "string"}
	case reflect.Bool:
		return &jsonschema.Schema{Type: "boolean"}
	case reflect.Float64:
		// 区分整数和浮点数（JSON数字默认解析为float64）
		num := data.(float64)
		if num == float64(int(num)) {
			return &jsonschema.Schema{Type: "integer"}
		}
		return &jsonschema.Schema{Type: "number"}
	case reflect.Map:
		// 处理JSON对象（map[string]interface{}）
		props := orderedmap.New[string, *jsonschema.Schema]()
		propsMap := data.(map[string]interface{})
		for k, v := range propsMap {
			propSchema := buildSchema(v)
			props.Set(k, propSchema)
		}
		return &jsonschema.Schema{
			Type:       "object",
			Properties: props,
		}
	case reflect.Slice:
		// 处理JSON数组（[]interface{}）
		itemsSlice := data.([]interface{})
		if len(itemsSlice) == 0 {
			// 空数组默认元素类型为any
			return &jsonschema.Schema{
				Type:  "array",
				Items: &jsonschema.Schema{Type: "object"},
			}
		}
		// 推断数组元素的公共类型
		itemSchema := buildSchema(itemsSlice[0])
		for _, item := range itemsSlice[1:] {
			nextItemSchema := buildSchema(item)
			// 如果元素类型不一致，用oneOf兼容多种类型
			if !isSameSchema(itemSchema, nextItemSchema) {
				itemSchema = &jsonschema.Schema{
					OneOf: []*jsonschema.Schema{itemSchema, nextItemSchema},
				}
			}
		}
		return &jsonschema.Schema{
			Type:  "array",
			Items: itemSchema,
		}
	default:
		return &jsonschema.Schema{Type: "object"}
	}
}

// 简单两个Schema是否相同
func isSameSchema(a, b *jsonschema.Schema) bool {
	// 目前只根据type判断，后续可根据需要扩展展更多判断条件
	if a.Type != b.Type {
		return false
	}
	return true
}

// 每个字段都设置为必选
func schemaRequired(schema *jsonschema.Schema, data interface{}) {
	if obj, ok := data.(map[string]interface{}); ok {
		schema.Required = make([]string, 0, len(obj))
		for k := range obj {
			schema.Required = append(schema.Required, k)
		}
	}
}

func marshalString(data interface{}) (res string) {
	byteData, _ := json.Marshal(data)
	return string(byteData)
}
