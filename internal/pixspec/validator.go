package pixspec

import (
	"context"
	"encoding/json"
	"fmt"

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
