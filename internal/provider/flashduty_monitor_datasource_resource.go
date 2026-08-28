package provider

import (
	"context"

	"terraform-provider-flashduty/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &MonitorDataSourceResource{}
	_ resource.ResourceWithImportState = &MonitorDataSourceResource{}
)

func NewMonitorDataSourceResource() resource.Resource {
	return &MonitorDataSourceResource{}
}

type MonitorDataSourceResource struct {
	client *client.Client
}

type MonitorDataSourceResourceModel struct {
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

func (r *MonitorDataSourceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_datasource"
}

func (r *MonitorDataSourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Flashduty Monitors data source.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier of the Monitors data source.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"type_ident": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The data source type identifier, such as `prometheus`.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The data source name.",
			},
			"enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether the data source is enabled. The Monitors update API does not currently allow changing this value.",
			},
			"note": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "A note for the data source.",
			},
			"address": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The data source address.",
			},
			"payload": schema.StringAttribute{
				Required:            true,
				Sensitive:           true,
				MarkdownDescription: "The data source payload as JSON. The expected shape depends on `type_ident`.",
			},
			"edge_cluster_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The existing edge cluster name used by Monitors to connect to this data source.",
			},
			"updated_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The timestamp when the data source was last updated.",
			},
		},
	}
}

func (r *MonitorDataSourceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (r *MonitorDataSourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data MonitorDataSourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	payload := parseMonitorJSONAttribute("payload", data.Payload, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.CreateMonitorDataSource(ctx, &client.CreateMonitorDataSourceRequest{
		TypeIdent:       data.TypeIdent.ValueString(),
		Name:            data.Name.ValueString(),
		Enabled:         true,
		Note:            data.Note.ValueString(),
		Address:         data.Address.ValueString(),
		Payload:         payload,
		EdgeClusterName: data.EdgeClusterName.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Monitors Data Source", err.Error())
		return
	}
	if result == nil {
		resp.Diagnostics.AddError("Error Creating Monitors Data Source", "Flashduty returned an empty response.")
		return
	}

	r.populateState(&data, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MonitorDataSourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MonitorDataSourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(data.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Data Source ID", err.Error())
		return
	}

	result, err := r.client.GetMonitorDataSource(ctx, &client.GetMonitorDataSourceRequest{ID: id})
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Monitors Data Source", err.Error())
		return
	}
	if result == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	r.populateState(&data, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MonitorDataSourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data MonitorDataSourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(data.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Data Source ID", err.Error())
		return
	}

	payload := parseMonitorJSONAttribute("payload", data.Payload, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.UpdateMonitorDataSource(ctx, &client.UpdateMonitorDataSourceRequest{
		ID:              id,
		TypeIdent:       data.TypeIdent.ValueString(),
		Name:            data.Name.ValueString(),
		Note:            data.Note.ValueString(),
		Address:         data.Address.ValueString(),
		Payload:         payload,
		EdgeClusterName: data.EdgeClusterName.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Monitors Data Source", err.Error())
		return
	}
	if result == nil {
		result, err = r.client.GetMonitorDataSource(ctx, &client.GetMonitorDataSourceRequest{ID: id})
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Monitors Data Source After Update", err.Error())
			return
		}
	}

	r.populateState(&data, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MonitorDataSourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data MonitorDataSourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(data.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Data Source ID", err.Error())
		return
	}

	if err := r.client.DeleteMonitorDataSource(ctx, &client.DeleteMonitorDataSourceRequest{ID: id}); err != nil {
		resp.Diagnostics.AddError("Error Deleting Monitors Data Source", err.Error())
		return
	}
}

func (r *MonitorDataSourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *MonitorDataSourceResource) populateState(data *MonitorDataSourceResourceModel, result *client.MonitorDataSource, diags *diag.Diagnostics) {
	if result == nil {
		return
	}

	data.ID = Int64ToString(result.ID)
	data.TypeIdent = types.StringValue(result.TypeIdent)
	data.Name = types.StringValue(result.Name)
	data.Enabled = types.BoolValue(result.Enabled)
	data.Note = types.StringValue(result.Note)
	data.Address = types.StringValue(result.Address)
	if result.Payload != nil {
		data.Payload = monitorJSONValue(result.Payload)
	} else {
		data.Payload = canonicalMonitorJSONString("payload", data.Payload, diags)
	}
	data.EdgeClusterName = types.StringValue(result.EdgeClusterName)
	data.UpdatedAt = types.Int64Value(result.UpdatedAt)
}
