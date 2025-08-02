package data

var BasicSchema = `{
    "$schema": "https://json-schema.org/draft/2020-12/schema",
    "$id": "https://example.com/product.schema.json",
    "title": "Product",
    "description": "A product from Acme's catalog",
    "type": "object",
    "properties": {
        "productId": {
            "description": "The unique identifier for a product",
            "type": "integer"
        },
        "productName": {
            "description": "Name of the product",
            "type": "string"
        },
        "price": {
            "description": "The price of the product",
            "type": "number",
            "exclusiveMinimum": 0
        },
        "tags": {
            "description": "Tags for the product",
            "type": "array",
            "items": {
                "type": "string"
            },
            "minItems": 1,
            "uniqueItems": true
        }
    },
    "required": [
        "productId",
        "productName",
        "price"
    ]
}`

var BasicData = `{
    "productId": 1,
    "productName": "An ice sculpture",
    "price": 12.5,
    "tags": [
        "cold",
        "ice"
    ]
}`

var StartedSchema = `{
    "$schema": "https://json-schema.org/draft/2020-12/schema",
    "$id": "https://example.com/product.schema.json",
    "title": "Product",
    "description": "A product from Acme's catalog",
    "type": "object",
    "properties": {
        "productId": {
            "description": "The unique identifier for a product",
            "type": "integer"
        },
        "productName": {
            "description": "Name of the product",
            "type": "string"
        },
        "price": {
            "description": "The price of the product",
            "type": "number",
            "exclusiveMinimum": 0
        },
        "tags": {
            "description": "Tags for the product",
            "type": "array",
            "items": {
                "type": "string"
            },
            "minItems": 1,
            "uniqueItems": true
        },
        "dimensions": {
            "type": "object",
            "properties": {
                "length": {
                    "type": "number"
                },
                "width": {
                    "type": "number"
                },
                "height": {
                    "type": "number"
                }
            },
            "required": [
                "length",
                "width",
                "height"
            ]
        }
    },
    "required": [
        "productId",
        "productName",
        "price"
    ]
}`

var StartedData = `{
    "productId": 1,
    "productName": "An ice sculpture",
    "price": 12.5,
    "tags": [
        "cold",
        "ice"
    ],
    "dimensions": {
        "length": 7,
        "width": 12,
        "height": 9.5
    }
}`

var EnumSchema = `{
    "$id": "https://example.com/enumerated-values.schema.json",
    "$schema": "https://json-schema.org/draft/2020-12/schema",
    "title": "Enumerated Values",
    "type": "object",
    "properties": {
        "data": {
            "enum": [
                42,
                true,
                "hello",
                null,
                [
                    1,
                    2,
                    3
                ]
            ]
        }
    }
}`

var EnumData = `{
    "data": [
        1,
        2,
        3
    ]
}`

var AppSchema = `{
        "$schema": "http://json-schema.org/draft-07/schema",
        "description": "这是一个测试的描述",
		"$id": "https://example.com/product.schema.json",
		"title": "Product",
        "items": {
            "description": "",
            "properties": {
                "attr_id": {
                    "description": "111",
                    "type": "integer"
                },
                "attr_key": {
                    "description": "",
                    "type": "string"
                },
				"attr_key3": {
                    "description": "",
                    "type": "string"
                }
            },
            "required": [
                "attr_id",
                "attr_key"
            ],
            "type": "object"
        },
        "type": "array"
    }`

var AppData = `[
        {
            "attr_id": 1001,
            "attr_key": "m_tag_favorites"
        },
        {
            "attr_id": 1002,
            "attr_key": "m_tag_stars"
        }
    ]`
