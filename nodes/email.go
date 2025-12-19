package nodes

import (
	"fmt"

	"github.com/ivikhostrup/workflow/types"
	"github.com/wneessen/go-mail"
)

type EmailParams struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
	Sender   string `json:"sender"`
	Receiver string `json:"receiver"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
}

type EmailIntegration struct {
	Parameters EmailParams
}

func (em *EmailIntegration) AcceptTypes() []types.ResultType {
	return []types.ResultType{types.ResultTypeJSON, types.ResultTypeNone}
}

// can only receive sender, receiver, subject and body from a previous node
// can only accept json format
func (em *EmailIntegration) Execute(data *types.NodeResult) (*types.NodeResult, error) {
	client, err := mail.NewClient(em.Parameters.Host, mail.WithTLSPortPolicy(mail.TLSMandatory),
		mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover), mail.WithUsername(em.Parameters.Username), mail.WithPassword(em.Parameters.Password))

	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, fmt.Errorf("failed to create mail client: %s", err)
	}

	message := mail.NewMsg()

	err = message.From(em.Parameters.Sender)

	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, fmt.Errorf("failed to set From address: %s", err)
	}

	err = message.To(em.Parameters.Receiver)

	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, fmt.Errorf("failed to set To address: %s", err)
	}

	message.Subject(em.Parameters.Subject)

	body := em.Parameters.Body
	if data != nil && data.Data != nil {
		body = fmt.Sprintf("%v", data.Data)
	}
	message.SetBodyString(mail.TypeTextPlain, body)

	err = client.DialAndSend(message)

	if err != nil {
		return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, fmt.Errorf("failed to send mail: %s", err)
	}

	return &types.NodeResult{Type: types.ResultTypeNone, Data: nil}, nil
}
