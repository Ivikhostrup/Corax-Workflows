package nodes

import (
	"encoding/json"
	"fmt"

	"github.com/ivikhostrup/workflow/nodes/transform"
	"github.com/ivikhostrup/workflow/types"
)

type NodeType string

const (
	NodeTypeEmail       NodeType = "email"
	NodeTypeHTTP        NodeType = "http"
	NodeTypeJsonExtract NodeType = "json_extract"
)

type NodeConfig struct {
	Type   NodeType        `json:"type"`
	Params json.RawMessage `json:"params"`
}

func ParseNode(config NodeConfig) (types.Node, error) {
	switch config.Type {
	case NodeTypeEmail:
		var params EmailParams
		err := json.Unmarshal(config.Params, &params)
		if err != nil {
			return nil, err
		}

		return &EmailIntegration{Parameters: params}, nil
	case NodeTypeHTTP:
		var params HttpParams
		err := json.Unmarshal(config.Params, &params)
		if err != nil {
			return nil, err
		}

		return &HttpIntegration{Parameters: params}, nil
	case NodeTypeJsonExtract:
		var params transform.JsonExtractParams
		err := json.Unmarshal(config.Params, &params)
		if err != nil {
			return nil, err
		}

		return &transform.JsonExtractTransformation{Parameters: params}, nil
	default:
		return nil, fmt.Errorf("unknown node type: %s", config.Type)
	}
}
