package client

import (
	"context"
	"encoding/json"
	"net/http"
)

// MonitorDataSource represents a Monitors data source.
type MonitorDataSource struct {
	ID              int64  `json:"id,omitempty"`
	AccountID       int64  `json:"account_id,omitempty"`
	TypeIdent       string `json:"type_ident,omitempty"`
	Name            string `json:"name,omitempty"`
	Enabled         bool   `json:"enabled,omitempty"`
	Note            string `json:"note,omitempty"`
	Address         string `json:"address,omitempty"`
	Payload         any    `json:"payload,omitempty"`
	EdgeClusterName string `json:"edge_cluster_name,omitempty"`
	UpdatedAt       int64  `json:"updated_at,omitempty"`
}

type CreateMonitorDataSourceRequest struct {
	TypeIdent       string `json:"type_ident"`
	Name            string `json:"name"`
	Enabled         bool   `json:"enabled"`
	Note            string `json:"note,omitempty"`
	Address         string `json:"address"`
	Payload         any    `json:"payload"`
	EdgeClusterName string `json:"edge_cluster_name"`
}

type UpdateMonitorDataSourceRequest struct {
	ID              int64  `json:"id"`
	TypeIdent       string `json:"type_ident"`
	Name            string `json:"name"`
	Note            string `json:"note,omitempty"`
	Address         string `json:"address"`
	Payload         any    `json:"payload"`
	EdgeClusterName string `json:"edge_cluster_name"`
}

type GetMonitorDataSourceRequest struct {
	ID int64 `json:"id"`
}

type DeleteMonitorDataSourceRequest struct {
	ID int64 `json:"id"`
}

type ListMonitorDataSourcesRequest struct {
	TypeIdent string `json:"type,omitempty"`
}

type monitorDataSourceList []MonitorDataSource

func (l *monitorDataSourceList) UnmarshalJSON(data []byte) error {
	var items []MonitorDataSource
	if err := json.Unmarshal(data, &items); err == nil {
		*l = items
		return nil
	}

	var wrapper struct {
		Items []MonitorDataSource `json:"items"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return err
	}

	*l = wrapper.Items
	return nil
}

func (c *Client) CreateMonitorDataSource(ctx context.Context, req *CreateMonitorDataSourceRequest) (*MonitorDataSource, error) {
	result, _, err := doRequestWithResponse[MonitorDataSource](c, ctx, http.MethodPost, "/monit/datasource/create", req)
	return result, err
}

func (c *Client) GetMonitorDataSource(ctx context.Context, req *GetMonitorDataSourceRequest) (*MonitorDataSource, error) {
	result, _, err := doRequestWithResponse[MonitorDataSource](c, ctx, http.MethodPost, "/monit/datasource/info", req)
	return result, err
}

func (c *Client) UpdateMonitorDataSource(ctx context.Context, req *UpdateMonitorDataSourceRequest) (*MonitorDataSource, error) {
	result, _, err := doRequestWithResponse[MonitorDataSource](c, ctx, http.MethodPost, "/monit/datasource/update", req)
	return result, err
}

func (c *Client) DeleteMonitorDataSource(ctx context.Context, req *DeleteMonitorDataSourceRequest) error {
	_, _, err := doRequestWithResponse[any](c, ctx, http.MethodPost, "/monit/datasource/delete", req)
	return err
}

func (c *Client) ListMonitorDataSources(ctx context.Context, req *ListMonitorDataSourcesRequest) ([]MonitorDataSource, error) {
	result, _, err := doRequestWithResponse[monitorDataSourceList](c, ctx, http.MethodPost, "/monit/datasource/list", req)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return []MonitorDataSource{}, nil
	}
	return *result, nil
}
