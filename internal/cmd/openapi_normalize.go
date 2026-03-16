package cmd

import (
	"strings"

	"github.com/gogf/gf/v2/net/goai"
)

func normalizeOpenAPISpec(spec *goai.OpenApiV3) {
	if spec == nil {
		return
	}
	visited := make(map[*goai.Schema]struct{})
	spec.Components.Schemas.Iterator(func(_ string, ref goai.SchemaRef) bool {
		normalizeSchemaRef(spec, &ref, visited)
		return true
	})
	for path, item := range spec.Paths {
		normalizeOperation(spec, item.Connect, visited)
		normalizeOperation(spec, item.Delete, visited)
		normalizeOperation(spec, item.Get, visited)
		normalizeOperation(spec, item.Head, visited)
		normalizeOperation(spec, item.Options, visited)
		normalizeOperation(spec, item.Patch, visited)
		normalizeOperation(spec, item.Post, visited)
		normalizeOperation(spec, item.Put, visited)
		normalizeOperation(spec, item.Trace, visited)
		spec.Paths[path] = item
	}
}

func normalizeOperation(spec *goai.OpenApiV3, operation *goai.Operation, visited map[*goai.Schema]struct{}) {
	if operation == nil {
		return
	}
	if operation.RequestBody != nil && operation.RequestBody.Value != nil {
		for _, mediaType := range operation.RequestBody.Value.Content {
			normalizeSchemaRef(spec, mediaType.Schema, visited)
		}
	}
	for _, responseRef := range operation.Responses {
		if responseRef.Value == nil {
			continue
		}
		for _, mediaType := range responseRef.Value.Content {
			normalizeSchemaRef(spec, mediaType.Schema, visited)
		}
	}
}

func normalizeSchemaRef(spec *goai.OpenApiV3, ref *goai.SchemaRef, visited map[*goai.Schema]struct{}) {
	if ref == nil {
		return
	}
	if ref.Ref != "" {
		if target := spec.Components.Schemas.Get(ref.Ref); target != nil && target.Value != nil {
			normalizeSchema(spec, target.Value, visited)
		}
	}
	if ref.Value != nil {
		normalizeSchema(spec, ref.Value, visited)
	}
}

func normalizeSchema(spec *goai.OpenApiV3, schema *goai.Schema, visited map[*goai.Schema]struct{}) {
	if schema == nil {
		return
	}
	if _, ok := visited[schema]; ok {
		return
	}
	visited[schema] = struct{}{}

	switch schema.Type {
	case goai.TypeFile:
		schema.Type = goai.TypeString
		schema.Format = goai.FormatBinary
	case goai.TypeArray:
		if strings.Contains(schema.Format, "UploadFile") {
			schema.Format = ""
		}
	}

	if schema.Items != nil {
		normalizeSchemaRef(spec, schema.Items, visited)
	}
	if schema.Properties != nil {
		schema.Properties.Iterator(func(_ string, ref goai.SchemaRef) bool {
			normalizeSchemaRef(spec, &ref, visited)
			return true
		})
	}
	if schema.AdditionalProperties != nil {
		normalizeSchemaRef(spec, schema.AdditionalProperties, visited)
	}
	for index := range schema.OneOf {
		normalizeSchemaRef(spec, &schema.OneOf[index], visited)
	}
	for index := range schema.AnyOf {
		normalizeSchemaRef(spec, &schema.AnyOf[index], visited)
	}
	for index := range schema.AllOf {
		normalizeSchemaRef(spec, &schema.AllOf[index], visited)
	}
	if schema.Not != nil {
		normalizeSchemaRef(spec, schema.Not, visited)
	}
}
