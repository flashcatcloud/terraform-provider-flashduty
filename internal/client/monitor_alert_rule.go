package client

import (
	"context"
	"encoding/json"
	"net/http"
)

// MonitorAlertRule represents a Monitors alert rule.
type MonitorAlertRule struct {
	ID              int64             `json:"id,omitempty"`
	AccountID       int64             `json:"account_id,omitempty"`
	FolderID        int64             `json:"folder_id,omitempty"`
	Name            string            `json:"name,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	DSType          string            `json:"ds_type,omitempty"`
	DSList          []string          `json:"ds_list,omitempty"`
	DSIDs           []int64           `json:"ds_ids,omitempty"`
	Enabled         bool              `json:"enabled,omitempty"`
	DebugLogEnabled bool              `json:"debug_log_enabled,omitempty"`
	RuleConfigs     any               `json:"rule_configs,omitempty"`
	CronPattern     string            `json:"cron_pattern,omitempty"`
	Timezone        string            `json:"timezone,omitempty"`
	DelaySeconds    int64             `json:"delay_seconds,omitempty"`
	EnabledTimes    any               `json:"enabled_times,omitempty"`
	Annotations     map[string]string `json:"annotations,omitempty"`
	DescriptionType string            `json:"description_type,omitempty"`
	Description     string            `json:"description,omitempty"`
	ChannelIDs      []int64           `json:"channel_ids,omitempty"`
	RepeatInterval  int64             `json:"repeat_interval,omitempty"`
	RepeatTotal     int64             `json:"repeat_total,omitempty"`
	CreatorID       int64             `json:"creator_id,omitempty"`
	CreatorName     string            `json:"creator_name,omitempty"`
	UpdaterID       int64             `json:"updater_id,omitempty"`
	UpdaterName     string            `json:"updater_name,omitempty"`
	CreatedAt       int64             `json:"created_at,omitempty"`
	UpdatedAt       int64             `json:"updated_at,omitempty"`
}

type UpsertMonitorAlertRuleRequest struct {
	ID              int64             `json:"id,omitempty"`
	FolderID        int64             `json:"folder_id,omitempty"`
	Name            string            `json:"name"`
	Labels          map[string]string `json:"labels,omitempty"`
	DSType          string            `json:"ds_type"`
	DSList          []string          `json:"ds_list,omitempty"`
	DSIDs           []int64           `json:"ds_ids,omitempty"`
	Enabled         bool              `json:"enabled"`
	DebugLogEnabled bool              `json:"debug_log_enabled,omitempty"`
	RuleConfigs     any               `json:"rule_configs"`
	CronPattern     string            `json:"cron_pattern"`
	Timezone        string            `json:"timezone,omitempty"`
	DelaySeconds    int64             `json:"delay_seconds,omitempty"`
	EnabledTimes    any               `json:"enabled_times,omitempty"`
	Annotations     map[string]string `json:"annotations,omitempty"`
	DescriptionType string            `json:"description_type,omitempty"`
	Description     string            `json:"description,omitempty"`
	ChannelIDs      []int64           `json:"channel_ids,omitempty"`
	RepeatInterval  int64             `json:"repeat_interval,omitempty"`
	RepeatTotal     int64             `json:"repeat_total,omitempty"`
}

type GetMonitorAlertRuleRequest struct {
	ID int64 `json:"id"`
}

type DeleteMonitorAlertRuleRequest struct {
	ID int64 `json:"id"`
}

type ListMonitorAlertRulesRequest struct {
	FolderID int64 `json:"folder_id"`
}

type monitorAlertRuleList []MonitorAlertRule

func (l *monitorAlertRuleList) UnmarshalJSON(data []byte) error {
	var items []MonitorAlertRule
	if err := json.Unmarshal(data, &items); err == nil {
		*l = items
		return nil
	}

	var wrapper struct {
		Items []MonitorAlertRule `json:"items"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}

	*l = wrapper.Items
	return nil
}

func (c *Client) CreateMonitorAlertRule(ctx context.Context, req *UpsertMonitorAlertRuleRequest) (*MonitorAlertRule, error) {
	result, _, err := doRequestWithResponse[MonitorAlertRule](c, ctx, http.MethodPost, "/monit/rule/create", req)
	return result, err
}

func (c *Client) GetMonitorAlertRule(ctx context.Context, req *GetMonitorAlertRuleRequest) (*MonitorAlertRule, error) {
	result, _, err := doRequestWithResponse[MonitorAlertRule](c, ctx, http.MethodPost, "/monit/rule/info", req)
	return result, err
}

func (c *Client) UpdateMonitorAlertRule(ctx context.Context, req *UpsertMonitorAlertRuleRequest) (*MonitorAlertRule, error) {
	result, _, err := doRequestWithResponse[MonitorAlertRule](c, ctx, http.MethodPost, "/monit/rule/update", req)
	return result, err
}

func (c *Client) DeleteMonitorAlertRule(ctx context.Context, req *DeleteMonitorAlertRuleRequest) error {
	_, _, err := doRequestWithResponse[any](c, ctx, http.MethodPost, "/monit/rule/delete", req)
	return err
}

func (c *Client) ListMonitorAlertRules(ctx context.Context, req *ListMonitorAlertRulesRequest) ([]MonitorAlertRule, error) {
	result, _, err := doRequestWithResponse[monitorAlertRuleList](c, ctx, http.MethodPost, "/monit/rule/list/basic", req)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return []MonitorAlertRule{}, nil
	}
	return *result, nil
}
