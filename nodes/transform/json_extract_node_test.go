package transform

import (
	"testing"

	"github.com/ivikhostrup/workflow/types"
)

func TestExtractSimpleKey(t *testing.T) {

	node := &JsonExtractTransformation{Parameters: JsonExtractParams{Path: "email"}}

	input := &types.NodeResult{
		Type: types.ResultTypeJSON,
		Data: map[string]any{"email": "test@example.com"},
	}

	result, err := node.Execute(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Data != "test@example.com" {
		t.Errorf("expected 'test@example.com', got %v", result.Data)
	}
}

func TestExtractNested(t *testing.T) {

	node := &JsonExtractTransformation{Parameters: JsonExtractParams{Path: "Data.users[0].email"}}

	input := &types.NodeResult{
		Type: types.ResultTypeJSON,
		Data: map[string]any{
			"Data": map[string]any{
				"users": []any{
					map[string]any{"email": "test@example.com"},
					map[string]any{"email": "jane@example.com"},
				},
			},
		},
	}

	result, err := node.Execute(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Data != "test@example.com" {
		t.Errorf("expected 'test@example.com', got %v", result.Data)
	}
}
