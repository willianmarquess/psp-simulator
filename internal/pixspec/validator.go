package pixspec

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
)

type Validator struct {
	cobCreate *openapi3.Schema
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
	media := path.Put.RequestBody.Value.Content.Get("application/json")
	if media == nil || media.Schema == nil || media.Schema.Value == nil {
		return nil, fmt.Errorf("load Cob creation schema: application/json schema not found")
	}
	if err := media.Schema.Value.Validate(context.Background(), openapi3.DisableSchemaDefaultsValidation(), openapi3.DisableExamplesValidation()); err != nil {
		return nil, fmt.Errorf("validate Cob creation schema: %w", err)
	}

	return &Validator{cobCreate: media.Schema.Value}, nil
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
