package main

import (
	"encoding/json"
	"testing"

	kubewarden_protocol "github.com/kubewarden/policy-sdk-go/protocol"
)

func TestParseValidSettings(t *testing.T) {
	settingsJSON := []byte(`
	{
		"denied_annotations": [ "foo", "bar" ]
	}`)

	settings := Settings{}
	err := json.Unmarshal(settingsJSON, &settings)
	if err != nil {
		t.Errorf("Unexpected error %+v", err)
	}

	expectedDeniedAnnotations := []string{"foo", "bar"}
	for _, exp := range expectedDeniedAnnotations {
		if !settings.DeniedAnnotations.Contains(exp) {
			t.Errorf("Missing denied annotation %s", exp)
		}
	}
}

func TestParseEmptySettings(t *testing.T) {
	settingsJSON := []byte(`{}`)

	settings := Settings{}
	err := json.Unmarshal(settingsJSON, &settings)
	if err != nil {
		t.Errorf("Unexpected error %+v", err)
	}

	if settings.DeniedAnnotations.Cardinality() != 0 {
		t.Errorf("Expected empty denied annotations set")
	}
}

func TestDetectValidSettings(t *testing.T) {
	request := `
	{
		"denied_annotations": [ "foo", "bar" ]
	}
	`
	rawRequest := []byte(request)
	responsePayload, err := validateSettings(rawRequest)
	if err != nil {
		t.Errorf("Unexpected error %+v", err)
	}

	var response kubewarden_protocol.SettingsValidationResponse
	unmarshalErr := json.Unmarshal(responsePayload, &response)
	if unmarshalErr != nil {
		t.Errorf("Unexpected error: %+v", unmarshalErr)
	}

	if !response.Valid {
		t.Errorf("Expected settings to be valid: %s", *response.Message)
	}
}
