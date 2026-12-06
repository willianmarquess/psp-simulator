package pixspec

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

type Validator struct {
	cobCreate   *openapi3.Schema
	cobGenerate *openapi3.Schema
	cobRevise   *openapi3.Schema
}

func NewValidator(spec []byte) (*Validator, error) {
	document, err := openapi3.NewLoader().LoadFromData(spec)
	if err != nil {
		return nil, fmt.Errorf("load OpenAPI validator: %w", err)
	}
	if document.Components != nil {
		normalizeSchemaPatterns(document.Components.Schemas)
	}
	if document.Paths == nil {
		return nil, fmt.Errorf("load Cob creation schema: paths not found")
	}
	path := document.Paths.Find("/cob/{txid}")
	if path == nil || path.Put == nil || path.Put.RequestBody == nil || path.Put.RequestBody.Value == nil {
		return nil, fmt.Errorf("load Cob creation schema: request body not found")
	}
	createMedia := path.Put.RequestBody.Value.Content.Get("application/json")
	if createMedia == nil || createMedia.Schema == nil || createMedia.Schema.Value == nil {
		return nil, fmt.Errorf("load Cob creation schema: application/json schema not found")
	}
	if err := createMedia.Schema.Value.Validate(context.Background(), openapi3.DisableSchemaDefaultsValidation(), openapi3.DisableExamplesValidation()); err != nil {
		return nil, fmt.Errorf("validate Cob creation schema: %w", err)
	}
	if path.Patch == nil || path.Patch.RequestBody == nil || path.Patch.RequestBody.Value == nil {
		return nil, fmt.Errorf("load Cob revision schema: request body not found")
	}
	reviseMedia := path.Patch.RequestBody.Value.Content.Get("application/json")
	if reviseMedia == nil || reviseMedia.Schema == nil || reviseMedia.Schema.Value == nil {
		return nil, fmt.Errorf("load Cob revision schema: application/json schema not found")
	}
	if err := reviseMedia.Schema.Value.Validate(context.Background(), openapi3.DisableSchemaDefaultsValidation(), openapi3.DisableExamplesValidation()); err != nil {
		return nil, fmt.Errorf("validate Cob revision schema: %w", err)
	}
	collectionPath := document.Paths.Find("/cob")
	if collectionPath == nil || collectionPath.Post == nil || collectionPath.Post.RequestBody == nil || collectionPath.Post.RequestBody.Value == nil {
		return nil, fmt.Errorf("load generated Cob creation schema: request body not found")
	}
	generateMedia := collectionPath.Post.RequestBody.Value.Content.Get("application/json")
	if generateMedia == nil || generateMedia.Schema == nil || generateMedia.Schema.Value == nil {
		return nil, fmt.Errorf("load generated Cob creation schema: application/json schema not found")
	}
	if err := generateMedia.Schema.Value.Validate(context.Background(), openapi3.DisableSchemaDefaultsValidation(), openapi3.DisableExamplesValidation()); err != nil {
		return nil, fmt.Errorf("validate generated Cob creation schema: %w", err)
	}

	return &Validator{cobCreate: createMedia.Schema.Value, cobGenerate: generateMedia.Schema.Value, cobRevise: reviseMedia.Schema.Value}, nil
}

func normalizeSchemaPatterns(schemas openapi3.Schemas) {
	// PayloadLocationCob requires an undeclared tipoCob which the generated
	// request model cannot represent. The location's persisted type is authoritative.
	if ref := schemas["PayloadLocationCob"]; ref != nil && ref.Value != nil {
		ref.Value.Required = []string{"id"}
		kind := openapi3.NewStringSchema()
		kind.Enum = []any{"cob"}
		ref.Value.Properties["tipoCob"] = &openapi3.SchemaRef{Value: kind}
	}
	visited := make(map[*openapi3.Schema]struct{})
	var walkRef func(*openapi3.SchemaRef)
	var walk func(*openapi3.Schema)
	walkRef = func(ref *openapi3.SchemaRef) {
		if ref != nil {
			walk(ref.Value)
		}
	}
	walk = func(schema *openapi3.Schema) {
		if schema == nil {
			return
		}
		if _, ok := visited[schema]; ok {
			return
		}
		visited[schema] = struct{}{}
		// The official withdrawal oneOf lacks required group names. Without
		// these, both branches match a valid single group. Adapt only the
		// loaded schema; preserve the original document and its checksum.
		if len(schema.OneOf) == 2 {
			first, second := schema.OneOf[0].Value, schema.OneOf[1].Value
			if first != nil && second != nil && first.Properties["saque"] != nil && second.Properties["troco"] != nil {
				first.Required = []string{"saque"}
				second.Required = []string{"troco"}
				// A payload containing both groups must match neither branch.
				first.Not = &openapi3.SchemaRef{Value: &openapi3.Schema{Required: []string{"troco"}}}
				second.Not = &openapi3.SchemaRef{Value: &openapi3.Schema{Required: []string{"saque"}}}
			}
		}
		if strings.HasPrefix(schema.Pattern, "/^") && strings.HasSuffix(schema.Pattern, "$/") {
			schema.Pattern = strings.TrimSuffix(strings.TrimPrefix(schema.Pattern, "/"), "/")
		}
		for _, refs := range []openapi3.SchemaRefs{schema.OneOf, schema.AnyOf, schema.AllOf, schema.PrefixItems} {
			for _, ref := range refs {
				walkRef(ref)
			}
		}
		for _, refs := range []openapi3.Schemas{schema.Properties, schema.PatternProperties, schema.DependentSchemas, schema.Defs} {
			for _, ref := range refs {
				walkRef(ref)
			}
		}
		for _, ref := range []*openapi3.SchemaRef{schema.Not, schema.Items, schema.Contains, schema.PropertyNames, schema.If, schema.Then, schema.Else, schema.ContentSchema, schema.AdditionalProperties.Schema} {
			walkRef(ref)
		}
	}
	for _, ref := range schemas {
		walkRef(ref)
	}
}

func (v *Validator) ValidateCobGenerate(body []byte) (CobSolicitada, error) {
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return CobSolicitada{}, fmt.Errorf("decode generated Cob creation body: %w", err)
	}
	if err := v.cobGenerate.VisitJSON(value); err != nil {
		return CobSolicitada{}, fmt.Errorf("validate generated Cob creation body: %w", err)
	}

	var request CobSolicitada
	if err := json.Unmarshal(body, &request); err != nil {
		return CobSolicitada{}, fmt.Errorf("bind generated Cob creation body: %w", err)
	}
	return request, nil
}

func (v *Validator) ValidateCobRevise(body []byte) (CobRevisada, error) {
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return CobRevisada{}, fmt.Errorf("decode Cob revision body: %w", err)
	}
	if err := v.cobRevise.VisitJSON(value); err != nil {
		return CobRevisada{}, fmt.Errorf("validate Cob revision body: %w", err)
	}

	var request CobRevisada
	if err := json.Unmarshal(body, &request); err != nil {
		return CobRevisada{}, fmt.Errorf("bind Cob revision body: %w", err)
	}
	return request, nil
}

func (v *Validator) ValidateCobCreate(body []byte) (CobSolicitada, error) {
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		return CobSolicitada{}, fmt.Errorf("decode Cob creation body: %w", err)
	}
	if err := v.cobCreate.VisitJSON(value); err != nil {
		return CobSolicitada{}, fmt.Errorf("validate Cob creation body: %w", err)
	}

	var request CobSolicitada
	if err := json.Unmarshal(body, &request); err != nil {
		return CobSolicitada{}, fmt.Errorf("bind Cob creation body: %w", err)
	}
	return request, nil
}
