package main

import (
	"encoding/json"
	"testing"

	mapset "github.com/deckarep/golang-set/v2"
	kubewarden_protocol "github.com/kubewarden/policy-sdk-go/protocol"
	kubewarden_testing "github.com/kubewarden/policy-sdk-go/testing"
)

func TestEmptySettingsLeadsToRequestAccepted(t *testing.T) {
	settings := Settings{
		DeniedAnnotations: mapset.NewThreadUnsafeSet[string](),
	}

	payload, err := kubewarden_testing.BuildValidationRequestFromFixture(
		"test_data/ingress.json",
		&settings)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}

	responsePayload, err := validate(payload)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}

	var response kubewarden_protocol.ValidationResponse
	unmarshalErr := json.Unmarshal(responsePayload, &response)
	if unmarshalErr != nil {
		t.Errorf("Unexpected error: %+v", unmarshalErr)
	}

	if response.Accepted != true {
		t.Error("Unexpected rejection")
	}
}

func TestRequestAcceptedWhenAnnotationNotDenied(t *testing.T) {
	settings := Settings{
		DeniedAnnotations: mapset.NewThreadUnsafeSet("nginx.ingress.kubernetes.io/bad-annotation"),
	}

	payload, err := kubewarden_testing.BuildValidationRequestFromFixture(
		"test_data/ingress.json",
		&settings)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}

	responsePayload, err := validate(payload)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}

	var response2 kubewarden_protocol.ValidationResponse
	unmarshalErr2 := json.Unmarshal(responsePayload, &response2)
	if unmarshalErr2 != nil {
		t.Errorf("Unexpected error: %+v", unmarshalErr2)
	}

	if response2.Accepted != true {
		t.Error("Unexpected rejection")
	}
}

func TestRejectionBecauseDeniedAnnotation(t *testing.T) {
	settings := Settings{
		DeniedAnnotations: mapset.NewThreadUnsafeSet("nginx.ingress.kubernetes.io/affinity"),
	}

	payload, err := kubewarden_testing.BuildValidationRequestFromFixture(
		"test_data/ingress.json",
		&settings)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}

	responsePayload, err := validate(payload)
	if err != nil {
		t.Errorf("Unexpected error: %+v", err)
	}

	var response3 kubewarden_protocol.ValidationResponse
	unmarshalErr3 := json.Unmarshal(responsePayload, &response3)
	if unmarshalErr3 != nil {
		t.Errorf("Unexpected error: %+v", unmarshalErr3)
	}

	if response3.Accepted != false {
		t.Error("Unexpected accept response")
	}

	expectedMessage := "The following annotations are not allowed: nginx.ingress.kubernetes.io/affinity"
	if *response3.Message != expectedMessage {
		t.Errorf("Got '%s' instead of '%s'", *response3.Message, expectedMessage)
	}
}
