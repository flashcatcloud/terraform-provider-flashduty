package provider

import (
	"context"
	"fmt"

	"terraform-provider-flashduty/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &MonitorDataSource{}
	_ datasource.DataSourceWithConfigure = &MonitorDataSource{}
)

func NewMonitorDataSource() datasource.DataSource {
	return &MonitorDataSource{}
}

type MonitorDataSource struct {
	client *client.Client
}

type MonitorDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	TypeIdent       types.String `tfsdk:"type_ident"`
	Name            types.String `tfsdk:"name"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	Note            types.String `tfsdk:"note"`
	Address         types.String `tfsdk:"address"`
	Payload         types.String `tfsdk:"payload"`
	EdgeClusterName types.String `tfsdk:"edge_cluster_name"`
	UpdatedAt       types.Int64  `tfsdk:"updated_at"`
}

func (d *MonitorDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_datasource"
}

func (d *MonitorDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves a Flashduty Monitors data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The unique identifier of the Monitors data source.",
			},
			"type_ident": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The data source type identifier.",
			},
			"name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The data source name.",
			},
			"enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the data source is enabled.",
			},
			"note": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "A note for the data source.",
			},
			"address": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The data source address.",
			},
			"payload": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "The data source payload as JSON.",
			},
			"edge_cluster_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The edge cluster name used by this data source.",
			},
			"updated_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The timestamp when the data source was last updated.",
			},
		},
	}
}

func (d *MonitorDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (d *MonitorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state MonitorDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(state.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Data Source ID", err.Error())
		return
	}

	result, err := d.client.GetMonitorDataSource(ctx, &client.GetMonitorDataSourceRequest{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitors Data Source", fmt.Sprintf("Could not read Monitors data source: %s", err))
		return
	}
	if result == nil {
		resp.Diagnostics.AddError("Error Reading Monitors Data Source", "Flashduty returned an empty response.")
		return
	}

	state.ID = Int64ToString(result.ID)
	state.TypeIdent = types.StringValue(result.TypeIdent)
	state.Name = types.StringValue(result.Name)
	state.Enabled = types.BoolValue(result.Enabled)
	state.Note = types.StringValue(result.Note)
	state.Address = types.StringValue(result.Address)
	state.Payload = monitorJSONValue(result.Payload)
	state.EdgeClusterName = types.StringValue(result.EdgeClusterName)
	state.UpdatedAt = types.Int64Value(result.UpdatedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = &MonitorDataSourcesDataSource{}
	_ datasource.DataSourceWithConfigure = &MonitorDataSourcesDataSource{}
)

func NewMonitorDataSourcesDataSource() datasource.DataSource {
	return &MonitorDataSourcesDataSource{}
}

type MonitorDataSourcesDataSource struct {
	client *client.Client
}

type MonitorDataSourcesDataSourceModel struct {
	TypeIdent   types.String                   `tfsdk:"type_ident"`
	DataSources []MonitorDataSourceListElement `tfsdk:"datasources"`
}

type MonitorDataSourceListElement struct {
	ID              types.String `tfsdk:"id"`
	TypeIdent       types.String `tfsdk:"type_ident"`
	Name            types.String `tfsdk:"name"`
	Note            types.String `tfsdk:"note"`
	Address         types.String `tfsdk:"address"`
	EdgeClusterName types.String `tfsdk:"edge_cluster_name"`
	UpdatedAt       types.Int64  `tfsdk:"updated_at"`
}

func (d *MonitorDataSourcesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_datasources"
}

func (d *MonitorDataSourcesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves Flashduty Monitors data sources.",
		Attributes: map[string]schema.Attribute{
			"type_ident": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional data source type identifier filter.",
			},
			"datasources": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of Monitors data sources.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The unique identifier of the Monitors data source.",
						},
						"type_ident": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The data source type identifier.",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The data source name.",
						},
						"note": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "A note for the data source.",
						},
						"address": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The data source address.",
						},
						"edge_cluster_name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The edge cluster name used by this data source.",
						},
						"updated_at": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "The timestamp when the data source was last updated.",
						},
					},
				},
			},
		},
	}
}

func (d *MonitorDataSourcesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (d *MonitorDataSourcesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state MonitorDataSourcesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.client.ListMonitorDataSources(ctx, &client.ListMonitorDataSourcesRequest{
		TypeIdent: state.TypeIdent.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitors Data Sources", fmt.Sprintf("Could not read Monitors data sources: %s", err))
		return
	}

	state.DataSources = make([]MonitorDataSourceListElement, 0, len(result))
	for _, item := range result {
		state.DataSources = append(state.DataSources, MonitorDataSourceListElement{
			ID:              Int64ToString(item.ID),
			TypeIdent:       types.StringValue(item.TypeIdent),
			Name:            types.StringValue(item.Name),
			Note:            types.StringValue(item.Note),
			Address:         types.StringValue(item.Address),
			EdgeClusterName: types.StringValue(item.EdgeClusterName),
			UpdatedAt:       types.Int64Value(item.UpdatedAt),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
