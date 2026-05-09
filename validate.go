package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/kubewarden/gjson"
	kubewarden "github.com/kubewarden/policy-sdk-go"
	kubewarden_protocol "github.com/kubewarden/policy-sdk-go/protocol"
)

const badRequestStatusCode = 400

func validate(payload []byte) ([]byte, error) {
	// Create a ValidationRequest instance from the incoming payload
	validationRequest := kubewarden_protocol.ValidationRequest{}
	err := json.Unmarshal(payload, &validationRequest)
	if err != nil {
		return kubewarden.RejectRequest(
			kubewarden.Message(err.Error()),
			kubewarden.Code(badRequestStatusCode))
	}

	settings, err := NewSettingsFromValidationReq(validationRequest)
	if err != nil {
		return kubewarden.RejectRequest(
			kubewarden.Message(err.Error()),
			kubewarden.Code(badRequestStatusCode))
	}

	data := gjson.GetBytes(
		payload,
		"request.object.metadata.annotations")

	deniedAnnotationsViolations := []string{}

	data.ForEach(func(key, _ gjson.Result) bool {
		annotation := key.String()

		if settings.DeniedAnnotations.Contains(annotation) {
			deniedAnnotationsViolations = append(deniedAnnotationsViolations, annotation)
		}

		return true
	})

	if len(deniedAnnotationsViolations) > 0 {
		return kubewarden.RejectRequest(
			kubewarden.Message(fmt.Sprintf(
				"The following annotations are not allowed: %s",
				strings.Join(deniedAnnotationsViolations, ","),
			)),
			kubewarden.NoCode)
	}

	return kubewarden.AcceptRequest()
}
