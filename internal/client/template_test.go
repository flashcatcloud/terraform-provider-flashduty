package client

import (
	"encoding/json"
	"strings"
	"testing"
)

// The provider always holds the practitioner's complete desired state, so every
// channel has to reach the wire. A channel the encoder drops is a channel whose
// value the server has to infer, and the moment it infers "leave it alone"
// instead of "clear it" the resource stops converging.
func TestUpdateTemplateRequestSendsEveryChannel(t *testing.T) {
	body, err := json.Marshal(&UpdateTemplateRequest{
		TemplateID:   "t-1",
		TemplateName: "kept",
		Feishu:       "{{ .IncidentName }}",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{
		"description", "email", "sms", "dingtalk", "wecom", "feishu", "feishu_app",
		"dingtalk_app", "wecom_app", "teams_app", "slack_app", "slack", "zoom", "telegram",
	} {
		if !strings.Contains(string(body), `"`+key+`":`) {
			t.Errorf("%q missing from the request body — Terraform could not clear it; body = %s", key, body)
		}
	}
}

// team_id is the one field the practitioner may genuinely leave alone: a null
// attribute must not move the template, while an explicit 0 must reach the
// server as account-wide scope.
func TestUpdateTemplateRequestTeamScope(t *testing.T) {
	unset, err := json.Marshal(&UpdateTemplateRequest{TemplateID: "t-1", TemplateName: "kept"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(unset), `"team_id"`) {
		t.Errorf("an unset team_id must stay off the wire; body = %s", unset)
	}

	accountWide := int64(0)
	set, err := json.Marshal(&UpdateTemplateRequest{TemplateID: "t-1", TemplateName: "kept", TeamID: &accountWide})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(set), `"team_id":0`) {
		t.Errorf("team_id = 0 must reach the server as account-wide scope; body = %s", set)
	}
}
