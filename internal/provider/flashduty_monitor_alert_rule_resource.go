package provider

import (
	"context"

	"terraform-provider-flashduty/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &MonitorAlertRuleResource{}
	_ resource.ResourceWithImportState = &MonitorAlertRuleResource{}
)

func NewMonitorAlertRuleResource() resource.Resource {
	return &MonitorAlertRuleResource{}
}

type MonitorAlertRuleResource struct {
	client *client.Client
}

type MonitorAlertRuleResourceModel struct {
	ID              types.String `tfsdk:"id"`
	FolderID        types.Int64  `tfsdk:"folder_id"`
	Name            types.String `tfsdk:"name"`
	Labels          types.String `tfsdk:"labels"`
	DSType          types.String `tfsdk:"ds_type"`
	DSList          types.List   `tfsdk:"ds_list"`
	DSIDs           types.List   `tfsdk:"ds_ids"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	DebugLogEnabled types.Bool   `tfsdk:"debug_log_enabled"`
	RuleConfigs     types.String `tfsdk:"rule_configs"`
	CronPattern     types.String `tfsdk:"cron_pattern"`
	Timezone        types.String `tfsdk:"timezone"`
	DelaySeconds    types.Int64  `tfsdk:"delay_seconds"`
	EnabledTimes    types.String `tfsdk:"enabled_times"`
	Annotations     types.String `tfsdk:"annotations"`
	DescriptionType types.String `tfsdk:"description_type"`
	Description     types.String `tfsdk:"description"`
	ChannelIDs      types.List   `tfsdk:"channel_ids"`
	RepeatInterval  types.Int64  `tfsdk:"repeat_interval"`
	RepeatTotal     types.Int64  `tfsdk:"repeat_total"`
	CreatorID       types.Int64  `tfsdk:"creator_id"`
	CreatorName     types.String `tfsdk:"creator_name"`
	UpdaterID       types.Int64  `tfsdk:"updater_id"`
	UpdaterName     types.String `tfsdk:"updater_name"`
	CreatedAt       types.Int64  `tfsdk:"created_at"`
	UpdatedAt       types.Int64  `tfsdk:"updated_at"`
}

func (r *MonitorAlertRuleResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_alert_rule"
}

func (r *MonitorAlertRuleResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Flashduty Monitors alert rule.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The unique identifier of the Monitors alert rule.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"folder_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The existing Monitors folder ID. Changing it recreates the rule because the Monitors update API does not move rules between folders.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The alert rule name.",
			},
			"labels": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Alert rule labels as a JSON object with string values.",
			},
			"ds_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The data source type, such as `prometheus`.",
			},
			"ds_list": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Data source selectors, such as [`*`].",
			},
			"ds_ids": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.Int64Type,
				MarkdownDescription: "Explicit Monitors data source IDs used by this alert rule.",
			},
			"enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "Whether the alert rule is enabled. Defaults to `true`.",
			},
			"debug_log_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				MarkdownDescription: "Whether debug logs are enabled for this rule. Defaults to `false`.",
			},
			"rule_configs": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The Monitors rule configuration as JSON. It includes query and condition configuration, and the expected shape depends on `ds_type`.",
			},
			"cron_pattern": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Cron expression with seconds, such as `0 */5 * * * *`.",
			},
			"timezone": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("UTC"),
				MarkdownDescription: "Timezone used to evaluate the cron expression. Defaults to `UTC`.",
			},
			"delay_seconds": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Evaluation delay in seconds. Defaults to `0`.",
			},
			"enabled_times": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Enabled time windows as JSON.",
			},
			"annotations": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Alert annotations as a JSON object with string values.",
			},
			"description_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("markdown"),
				MarkdownDescription: "Description format. Defaults to `markdown`.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Alert rule description.",
			},
			"channel_ids": schema.ListAttribute{
				Optional:            true,
				ElementType:         types.Int64Type,
				MarkdownDescription: "Notification channel IDs.",
			},
			"repeat_interval": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Repeat notification interval in seconds. `0` disables repeat notifications.",
			},
			"repeat_total": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
				MarkdownDescription: "Maximum repeat notification count. `0` means no repeat limit.",
			},
			"creator_id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Creator member ID.",
			},
			"creator_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Creator member name.",
			},
			"updater_id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Updater member ID.",
			},
			"updater_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Updater member name.",
			},
			"created_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The timestamp when the alert rule was created.",
			},
			"updated_at": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "The timestamp when the alert rule was last updated.",
			},
		},
	}
}

func (r *MonitorAlertRuleResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (r *MonitorAlertRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data MonitorAlertRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := buildMonitorAlertRuleRequest(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.client.CreateMonitorAlertRule(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Error Creating Monitors Alert Rule", err.Error())
		return
	}
	if result == nil {
		resp.Diagnostics.AddError("Error Creating Monitors Alert Rule", "Flashduty returned an empty response.")
		return
	}

	populateMonitorAlertRuleState(ctx, &data, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MonitorAlertRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data MonitorAlertRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(data.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Alert Rule ID", err.Error())
		return
	}

	result, err := r.client.GetMonitorAlertRule(ctx, &client.GetMonitorAlertRuleRequest{ID: id})
	if err != nil {
		if client.IsNotFoundError(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error Reading Monitors Alert Rule", err.Error())
		return
	}
	if result == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	populateMonitorAlertRuleState(ctx, &data, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MonitorAlertRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data MonitorAlertRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(data.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Alert Rule ID", err.Error())
		return
	}

	updateReq := buildMonitorAlertRuleRequest(ctx, &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	updateReq.ID = id

	result, err := r.client.UpdateMonitorAlertRule(ctx, updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Error Updating Monitors Alert Rule", err.Error())
		return
	}
	if result == nil {
		result, err = r.client.GetMonitorAlertRule(ctx, &client.GetMonitorAlertRuleRequest{ID: id})
		if err != nil {
			resp.Diagnostics.AddError("Error Reading Monitors Alert Rule After Update", err.Error())
			return
		}
	}

	populateMonitorAlertRuleState(ctx, &data, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *MonitorAlertRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data MonitorAlertRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(data.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Alert Rule ID", err.Error())
		return
	}

	if err := r.client.DeleteMonitorAlertRule(ctx, &client.DeleteMonitorAlertRuleRequest{ID: id}); err != nil {
		resp.Diagnostics.AddError("Error Deleting Monitors Alert Rule", err.Error())
		return
	}
}

func (r *MonitorAlertRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func buildMonitorAlertRuleRequest(ctx context.Context, data *MonitorAlertRuleResourceModel, diags *diag.Diagnostics) *client.UpsertMonitorAlertRuleRequest {
	req := &client.UpsertMonitorAlertRuleRequest{
		FolderID:        data.FolderID.ValueInt64(),
		Name:            data.Name.ValueString(),
		Labels:          parseMonitorStringMapAttribute("labels", data.Labels, diags),
		DSType:          data.DSType.ValueString(),
		DSList:          StringListToSlice(ctx, data.DSList, diags),
		DSIDs:           Int64ListToSlice(ctx, data.DSIDs, diags),
		Enabled:         data.Enabled.ValueBool(),
		DebugLogEnabled: data.DebugLogEnabled.ValueBool(),
		RuleConfigs:     parseMonitorJSONAttribute("rule_configs", data.RuleConfigs, diags),
		CronPattern:     data.CronPattern.ValueString(),
		Timezone:        data.Timezone.ValueString(),
		DelaySeconds:    data.DelaySeconds.ValueInt64(),
		EnabledTimes:    parseMonitorJSONAttribute("enabled_times", data.EnabledTimes, diags),
		Annotations:     parseMonitorStringMapAttribute("annotations", data.Annotations, diags),
		DescriptionType: data.DescriptionType.ValueString(),
		Description:     data.Description.ValueString(),
		ChannelIDs:      Int64ListToSlice(ctx, data.ChannelIDs, diags),
		RepeatInterval:  data.RepeatInterval.ValueInt64(),
		RepeatTotal:     data.RepeatTotal.ValueInt64(),
	}

	return req
}

func populateMonitorAlertRuleState(ctx context.Context, data *MonitorAlertRuleResourceModel, result *client.MonitorAlertRule, diags *diag.Diagnostics) {
	if result == nil {
		return
	}

	data.ID = Int64ToString(result.ID)
	data.FolderID = types.Int64Value(result.FolderID)
	data.Name = types.StringValue(result.Name)
	data.Labels = monitorStringMapJSONValue(result.Labels)
	data.DSType = types.StringValue(result.DSType)
	data.DSList = SliceToStringList(ctx, result.DSList, diags)
	data.DSIDs = SliceToInt64List(ctx, result.DSIDs, diags)
	data.Enabled = types.BoolValue(result.Enabled)
	data.DebugLogEnabled = types.BoolValue(result.DebugLogEnabled)
	data.RuleConfigs = monitorJSONValue(result.RuleConfigs)
	data.CronPattern = types.StringValue(result.CronPattern)
	data.Timezone = types.StringValue(result.Timezone)
	data.DelaySeconds = types.Int64Value(result.DelaySeconds)
	data.EnabledTimes = monitorJSONValue(result.EnabledTimes)
	data.Annotations = monitorStringMapJSONValue(result.Annotations)
	data.DescriptionType = types.StringValue(result.DescriptionType)
	data.Description = types.StringValue(result.Description)
	data.ChannelIDs = SliceToInt64List(ctx, result.ChannelIDs, diags)
	data.RepeatInterval = types.Int64Value(result.RepeatInterval)
	data.RepeatTotal = types.Int64Value(result.RepeatTotal)
	data.CreatorID = types.Int64Value(result.CreatorID)
	data.CreatorName = types.StringValue(result.CreatorName)
	data.UpdaterID = types.Int64Value(result.UpdaterID)
	data.UpdaterName = types.StringValue(result.UpdaterName)
	data.CreatedAt = types.Int64Value(result.CreatedAt)
	data.UpdatedAt = types.Int64Value(result.UpdatedAt)

	if data.Labels.IsNull() {
		data.Labels = types.StringValue("{}")
	}
	if data.Annotations.IsNull() {
		data.Annotations = types.StringValue("{}")
	}
}
