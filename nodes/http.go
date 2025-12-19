package nodes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ivikhostrup/workflow/types"
)

type HttpParams struct {
	Url     string            `json:"url"`
	Method  string            `json:"method"`
	Headers map[string]string `json:"headers"`
	Body    map[string]any    `json:"body"`
}

type HttpIntegration struct {
	Parameters HttpParams
}

func (hi *HttpIntegration) AcceptTypes() []types.ResultType {
	return []types.ResultType{types.ResultTypeJSON, types.ResultTypeNone}
}

func (hi *HttpIntegration) Execute(input *types.NodeResult) (*types.NodeResult, error) {
	var body io.Reader

	if input != nil && input.Data != nil {
		jsonData, err := json.Marshal(input.Data)
		if err != nil {
			return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, err
		}
		body = bytes.NewReader(jsonData)
	} else if hi.Parameters.Body != nil {
		jsonData, err := json.Marshal(hi.Parameters.Body)
		if err != nil {
			return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, err
		}
		body = bytes.NewReader(jsonData)
	}

	request, err := http.NewRequest(hi.Parameters.Method, hi.Parameters.Url, body)
	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, err
	}

	for key, value := range hi.Parameters.Headers {
		request.Header.Add(key, value)
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	response, err := client.Do(request)
	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, err
	}
	defer response.Body.Close()

	if response.StatusCode != 200 {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, fmt.Errorf("request failed with status: %d", response.StatusCode)
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, err
	}

	var data map[string]any
	err = json.Unmarshal(bodyBytes, &data)
	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, err
	}

	return &types.NodeResult{Type: types.ResultTypeJSON, Data: data}, nil
}
