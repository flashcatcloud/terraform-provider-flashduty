package client

import (
	"context"
	"net/http"
)

// Template represents a FlashDuty notification template.
type Template struct {
	TemplateID   string `json:"template_id"`
	TeamID       int64  `json:"team_id,omitempty"`
	TemplateName string `json:"template_name"`
	Description  string `json:"description,omitempty"`
	Email        string `json:"email,omitempty"`
	SMS          string `json:"sms,omitempty"`
	Dingtalk     string `json:"dingtalk,omitempty"`
	Wecom        string `json:"wecom,omitempty"`
	Feishu       string `json:"feishu,omitempty"`
	FeishuApp    string `json:"feishu_app,omitempty"`
	DingtalkApp  string `json:"dingtalk_app,omitempty"`
	WecomApp     string `json:"wecom_app,omitempty"`
	TeamsApp     string `json:"teams_app,omitempty"`
	SlackApp     string `json:"slack_app,omitempty"`
	Slack        string `json:"slack,omitempty"`
	Zoom         string `json:"zoom,omitempty"`
	Telegram     string `json:"telegram,omitempty"`
	Status       string `json:"status,omitempty"`
	CreatedAt    int64  `json:"created_at,omitempty"`
	UpdatedAt    int64  `json:"updated_at,omitempty"`
}

type CreateTemplateRequest struct {
	TeamID       int64  `json:"team_id,omitempty"`
	TemplateName string `json:"template_name"`
	Description  string `json:"description,omitempty"`
	Email        string `json:"email,omitempty"`
	SMS          string `json:"sms,omitempty"`
	Dingtalk     string `json:"dingtalk,omitempty"`
	Wecom        string `json:"wecom,omitempty"`
	Feishu       string `json:"feishu,omitempty"`
	FeishuApp    string `json:"feishu_app,omitempty"`
	DingtalkApp  string `json:"dingtalk_app,omitempty"`
	WecomApp     string `json:"wecom_app,omitempty"`
	TeamsApp     string `json:"teams_app,omitempty"`
	SlackApp     string `json:"slack_app,omitempty"`
	Slack        string `json:"slack,omitempty"`
	Zoom         string `json:"zoom,omitempty"`
	Telegram     string `json:"telegram,omitempty"`
}

type CreateTemplateResult struct {
	TemplateID   string `json:"template_id"`
	TemplateName string `json:"template_name"`
}

// UpdateTemplateRequest carries the practitioner's complete desired state for a
// template, so every channel is sent unconditionally — no `omitempty`. A
// channel set to "" in the configuration reaches the server as "" and is
// cleared, rather than vanishing from the request and leaving the server to
// infer what was meant. That is correct however /template/update treats an
// absent field, which is the point: the request says what the configuration
// says.
//
// TeamID is the exception, and it is a pointer for the opposite reason: the
// server already leaves the template's team alone when team_id is absent, so a
// null attribute must stay off the wire while an explicit 0 — account-wide
// scope — must reach it.
type UpdateTemplateRequest struct {
	TemplateID   string `json:"template_id"`
	TeamID       *int64 `json:"team_id,omitempty"`
	TemplateName string `json:"template_name"`
	Description  string `json:"description"`
	Email        string `json:"email"`
	SMS          string `json:"sms"`
	Dingtalk     string `json:"dingtalk"`
	Wecom        string `json:"wecom"`
	Feishu       string `json:"feishu"`
	FeishuApp    string `json:"feishu_app"`
	DingtalkApp  string `json:"dingtalk_app"`
	WecomApp     string `json:"wecom_app"`
	TeamsApp     string `json:"teams_app"`
	SlackApp     string `json:"slack_app"`
	Slack        string `json:"slack"`
	Zoom         string `json:"zoom"`
	Telegram     string `json:"telegram"`
}

type GetTemplateRequest struct {
	TemplateID string `json:"template_id"`
}

type DeleteTemplateRequest struct {
	TemplateID string `json:"template_id"`
}

type ListTemplatesRequest struct {
	Page    int     `json:"p,omitempty"`
	Limit   int     `json:"limit,omitempty"`
	Query   string  `json:"query,omitempty"`
	TeamIDs []int64 `json:"team_ids,omitempty"`
}

type ListTemplatesResult struct {
	Items       []Template `json:"items"`
	HasNextPage bool       `json:"has_next_page"`
}

func (c *Client) CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*CreateTemplateResult, error) {
	result, _, err := doRequestWithResponse[CreateTemplateResult](c, ctx, http.MethodPost, "/template/create", req)
	return result, err
}

func (c *Client) GetTemplate(ctx context.Context, req *GetTemplateRequest) (*Template, error) {
	result, _, err := doRequestWithResponse[Template](c, ctx, http.MethodPost, "/template/info", req)
	return result, err
}

func (c *Client) UpdateTemplate(ctx context.Context, req *UpdateTemplateRequest) error {
	_, _, err := doRequestWithResponse[any](c, ctx, http.MethodPost, "/template/update", req)
	return err
}

func (c *Client) DeleteTemplate(ctx context.Context, req *DeleteTemplateRequest) error {
	_, _, err := doRequestWithResponse[any](c, ctx, http.MethodPost, "/template/delete", req)
	return err
}

func (c *Client) ListTemplates(ctx context.Context, req *ListTemplatesRequest) (*ListTemplatesResult, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.Limit == 0 {
		req.Limit = 100
	}
	result, _, err := doRequestWithResponse[ListTemplatesResult](c, ctx, http.MethodPost, "/template/list", req)
	return result, err
}
