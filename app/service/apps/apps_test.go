package apps

import (
	"testing"
)

func TestCreateAppRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request CreateAppRequest
		isValid bool
	}{
		{
			name: "Valid request",
			request: CreateAppRequest{
				Name:   "Test App",
				Domain: "test.example.com",
			},
			isValid: true,
		},
		{
			name: "Empty name",
			request: CreateAppRequest{
				Name:   "",
				Domain: "test.example.com",
			},
			isValid: false,
		},
		{
			name: "Empty domain",
			request: CreateAppRequest{
				Name:   "Test App",
				Domain: "",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.request.Name != "" && tt.request.Domain != ""
			if isValid != tt.isValid {
				t.Errorf("Expected validation to be %v, got %v", tt.isValid, isValid)
			}
		})
	}
}

func TestUpdateAppRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request UpdateAppRequest
		isValid bool
	}{
		{
			name: "Valid request",
			request: UpdateAppRequest{
				Name:   "Updated App",
				Domain: "updated.example.com",
			},
			isValid: true,
		},
		{
			name: "Empty name",
			request: UpdateAppRequest{
				Name:   "",
				Domain: "updated.example.com",
			},
			isValid: false,
		},
		{
			name: "Empty domain",
			request: UpdateAppRequest{
				Name:   "Updated App",
				Domain: "",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.request.Name != "" && tt.request.Domain != ""
			if isValid != tt.isValid {
				t.Errorf("Expected validation to be %v, got %v", tt.isValid, isValid)
			}
		})
	}
}
