package types

type Node interface {
	Execute(*NodeResult) (*NodeResult, error)
	AcceptTypes() []ResultType
}

type ResultType string

const (
	ResultTypeJSON   ResultType = "json"
	ResultTypeString ResultType = "string"
	ResultTypeBytes  ResultType = "bytes"
	ResultTypeNone   ResultType = "none"
)

type NodeResult struct {
	Type ResultType
	Data any
}
