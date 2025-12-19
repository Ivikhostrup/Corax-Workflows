package main

import (
	"encoding/json"
	"fmt"

	"github.com/ivikhostrup/workflow/nodes"
	"github.com/ivikhostrup/workflow/workflow"
)

func main() {
	job := make(chan workflow.WorkflowJob)
	result := make(chan workflow.WorkflowResult)

	go workflow.Worker(job, result)

	job <- workflow.WorkflowJob{
		ID: "test-workflow-1",
		Nodes: []nodes.NodeConfig{
			{
				Type: "http",
				Params: json.RawMessage(`{
					"url": "https://api.open-meteo.com/v1/forecast?latitude=56.15&longitude=10.21&current_weather=true",
					"method": "GET",
					"headers": {},
					"body": null
				}`),
			},
			{
				Type: "json_extract",
				Params: json.RawMessage(`{
					"path": "current_weather.temperature"
				}`),
			},
			{
				Type: "email",
				Params: json.RawMessage(`{
					"host": "smtp.gmail.com",
					"username": "Ivikhostrup94@gmail.com",
					"password": "kopr byfb utzs ddvt",
					"sender": "Ivikhostrup94@gmail.com",
					"receiver": "Ivikhostrup94@gmail.com",
					"subject": "Temperaturen i Aarhus",
					"body": ""
				}`),
			},
		},
	}
	// Wait for result
	res := <-result

	if res.Err != nil {
		fmt.Println("Error:", res.Err)
	} else {
		fmt.Println("Success:", res.Result)
	}
}
