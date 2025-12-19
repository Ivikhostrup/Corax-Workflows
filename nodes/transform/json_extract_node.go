package transform

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ivikhostrup/workflow/types"
)

// input: string, bytes
// Output: json

type JsonExtractParams struct {
	Path string `json:"path"`
}

type JsonExtractTransformation struct {
	Parameters JsonExtractParams // now contains  "data.users[0].email" i.e. a specification as to how it should parse the incoming data
}

func (jet *JsonExtractTransformation) AcceptTypes() []types.ResultType {
	return []types.ResultType{types.ResultTypeJSON}
}

func (jet *JsonExtractTransformation) Execute(inputData *types.NodeResult) (*types.NodeResult, error) {
	data, ok := inputData.Data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("input data must be JSON")
	}

	configPath := strings.Split(jet.Parameters.Path, ".")

	var currentValue any = data
	for _, pathSegment := range configPath {
		if strings.Contains(pathSegment, "[") {
			keyAndIndex := strings.Split(pathSegment, "[")
			key := keyAndIndex[0]
			indexStr := strings.TrimSuffix(keyAndIndex[1], "]")
			index, err := strconv.Atoi(indexStr)

			if err != nil {
				return nil, fmt.Errorf("invalid array index: %s", indexStr)
			}

			currentMap, ok := currentValue.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("expected object at path segment: %s", key)
			}

			value := currentMap[key]
			items, ok := value.([]any)
			if !ok {
				return nil, fmt.Errorf("expected array at path segment: %s", key)
			}

			currentValue = items[index]
		} else {
			currentLevel, ok := currentValue.(map[string]any)

			if !ok {
				return nil, fmt.Errorf("expected object at path segment: %s", pathSegment)
			}

			currentValue = currentLevel[pathSegment]
		}
	}

	finalResult := types.NodeResult{
		Type: types.ResultTypeJSON,
		Data: currentValue,
	}

	return &finalResult, nil
}

// {
//   "type": "json_extract",
//   "params": {
//     "path": "data.users[0].email"
//   }
// }
