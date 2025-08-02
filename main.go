package main

import (
	"fmt"
	schema_data "github.com/tdfxlyh/json-schema-test/data"
	schema_util "github.com/tdfxlyh/json-schema-test/schema"
)

func goJsonSchemaMatchMethod(schema, data string) {
	if match, errMsg := schema_util.ValidateJsonSchemaMatch(schema, data); match {
		fmt.Println("---match---")
	} else {
		fmt.Println("---not match---")
		fmt.Println(errMsg)
	}
}

func getAndMatchJsonSchema(jsonStr string) {
	_, schemaStr, err := schema_util.GetSchemaFromJSON(jsonStr)
	if err != nil {
		fmt.Println(fmt.Sprintf("gen schema failed, err=%+v", err))
		return
	}
	fmt.Println("\nget schema_str:\n", schemaStr)
	if match, errMsg := schema_util.ValidateJsonSchemaMatch(schemaStr, jsonStr); match {
		fmt.Println("---match---")
	} else {
		fmt.Println("---not match---")
		fmt.Println(errMsg)
	}
}
func getAndMatchJsonSchemaWithOtherSchema(data, otherSchemaStr string) {
	_, schemaStr, err := schema_util.GenSchemaFromJSONWithOtherSchema(data, otherSchemaStr)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("\n", schemaStr)
	if match, errMsg := schema_util.ValidateJsonSchemaMatch(schemaStr, data); match {
		fmt.Println("---match---")
	} else {
		fmt.Println("---not match---")
		fmt.Println(errMsg)
	}
}

func main() {
	tempSchema, tempData := "", ""
	//tempSchema, tempData = schema_data.BasicSchema, schema_data.BasicData
	//tempSchema, tempData = schema_data.StartedSchema, schema_data.StartedData
	//tempSchema, tempData = schema_data.EnumSchema, schema_data.EnumData
	tempSchema, tempData = schema_data.AppSchema, schema_data.AppData

	// 验证是否匹配
	goJsonSchemaMatchMethod(tempSchema, tempData)
	// 根绝json生成schema,然后验证是否匹配
	getAndMatchJsonSchema(schema_data.AppData)
	// 使用其他schema的一些公共数据
	//getAndMatchJsonSchemaWithOtherSchema(tempData, tempSchema)
}
