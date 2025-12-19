package workflow

import (
	"fmt"
	"slices"

	"github.com/ivikhostrup/workflow/nodes"
	"github.com/ivikhostrup/workflow/types"
)

type WorkFlowRequest struct {
	Nodes []nodes.NodeConfig `json:"nodes"`
}

type WorkflowResult struct {
	ID     string
	Result *types.NodeResult
	Err    error
}

type WorkflowJob struct {
	ID    string
	Nodes []nodes.NodeConfig
}

// each node has a set of accepted types of data and we check for this.
// some nodes may not make sense to have first so we represent this by not including the none type as an accepted type
// now i need to handle what each node does when it gets data from its previous node and what data it can actually accept
// currently working on the email node
func Worker(job <-chan WorkflowJob, result chan<- WorkflowResult) {
	for configNodes := range job {
		var lastResult *types.NodeResult
		var workflowerr error

		for _, node := range configNodes.Nodes {
			parsedNode, err := nodes.ParseNode(node)
			if err != nil {
				workflowerr = fmt.Errorf("failed to parse nodes: %w", err)
				break
			}

			var typeToCheck types.ResultType
			if lastResult == nil {
				typeToCheck = types.ResultTypeNone
			} else {
				typeToCheck = lastResult.Type
			}

			if slices.Contains(parsedNode.AcceptTypes(), typeToCheck) {
				nodeResult, err := parsedNode.Execute(lastResult)
				if err != nil {
					workflowerr = fmt.Errorf("failed to execute node: %w", err)
					break
				}
				lastResult = nodeResult
			} else {
				workflowerr = fmt.Errorf("node does not accept input type: %s", typeToCheck)
				break
			}
		}

		result <- WorkflowResult{ID: configNodes.ID, Result: lastResult, Err: workflowerr}
	}
}
