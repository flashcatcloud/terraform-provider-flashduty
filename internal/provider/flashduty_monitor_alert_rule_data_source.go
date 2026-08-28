package provider

import (
	"context"
	"fmt"

	"terraform-provider-flashduty/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &MonitorAlertRuleDataSource{}
	_ datasource.DataSourceWithConfigure = &MonitorAlertRuleDataSource{}
)

func NewMonitorAlertRuleDataSource() datasource.DataSource {
	return &MonitorAlertRuleDataSource{}
}

type MonitorAlertRuleDataSource struct {
	client *client.Client
}

type MonitorAlertRuleDataSourceModel struct {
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

func (d *MonitorAlertRuleDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_alert_rule"
}

func (d *MonitorAlertRuleDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves a Flashduty Monitors alert rule.",
		Attributes:          monitorAlertRuleDataSourceAttributes(true),
	}
}

func (d *MonitorAlertRuleDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (d *MonitorAlertRuleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state MonitorAlertRuleDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := StringToInt64(state.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Monitors Alert Rule ID", err.Error())
		return
	}

	result, err := d.client.GetMonitorAlertRule(ctx, &client.GetMonitorAlertRuleRequest{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitors Alert Rule", fmt.Sprintf("Could not read Monitors alert rule: %s", err))
		return
	}
	if result == nil {
		resp.Diagnostics.AddError("Error Reading Monitors Alert Rule", "Flashduty returned an empty response.")
		return
	}

	populateMonitorAlertRuleDataSourceState(ctx, &state, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

var (
	_ datasource.DataSource              = &MonitorAlertRulesDataSource{}
	_ datasource.DataSourceWithConfigure = &MonitorAlertRulesDataSource{}
)

func NewMonitorAlertRulesDataSource() datasource.DataSource {
	return &MonitorAlertRulesDataSource{}
}

type MonitorAlertRulesDataSource struct {
	client *client.Client
}

type MonitorAlertRulesDataSourceModel struct {
	FolderID types.Int64                        `tfsdk:"folder_id"`
	Rules    []MonitorAlertRuleListElementModel `tfsdk:"rules"`
}

type MonitorAlertRuleListElementModel struct {
	ID              types.String `tfsdk:"id"`
	FolderID        types.Int64  `tfsdk:"folder_id"`
	Name            types.String `tfsdk:"name"`
	Labels          types.String `tfsdk:"labels"`
	DSType          types.String `tfsdk:"ds_type"`
	DSList          types.List   `tfsdk:"ds_list"`
	DSIDs           types.List   `tfsdk:"ds_ids"`
	Enabled         types.Bool   `tfsdk:"enabled"`
	DebugLogEnabled types.Bool   `tfsdk:"debug_log_enabled"`
	CronPattern     types.String `tfsdk:"cron_pattern"`
	Timezone        types.String `tfsdk:"timezone"`
	DelaySeconds    types.Int64  `tfsdk:"delay_seconds"`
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

func (d *MonitorAlertRulesDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_monitor_alert_rules"
}

func (d *MonitorAlertRulesDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attrs := monitorAlertRuleDataSourceAttributes(false)
	delete(attrs, "rule_configs")
	delete(attrs, "enabled_times")

	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves Flashduty Monitors alert rules from a folder.",
		Attributes: map[string]schema.Attribute{
			"folder_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The Monitors folder ID.",
			},
			"rules": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of Monitors alert rules.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: attrs,
				},
			},
		},
	}
}

func (d *MonitorAlertRulesDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (d *MonitorAlertRulesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state MonitorAlertRulesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.client.ListMonitorAlertRules(ctx, &client.ListMonitorAlertRulesRequest{
		FolderID: state.FolderID.ValueInt64(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error Reading Monitors Alert Rules", fmt.Sprintf("Could not read Monitors alert rules: %s", err))
		return
	}

	state.Rules = make([]MonitorAlertRuleListElementModel, 0, len(result))
	for _, item := range result {
		state.Rules = append(state.Rules, monitorAlertRuleListElement(ctx, item, &resp.Diagnostics))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func monitorAlertRuleDataSourceAttributes(idRequired bool) map[string]schema.Attribute {
	idAttr := schema.StringAttribute{
		Computed:            true,
		MarkdownDescription: "The unique identifier of the Monitors alert rule.",
	}
	if idRequired {
		idAttr = schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "The unique identifier of the Monitors alert rule.",
		}
	}

	return map[string]schema.Attribute{
		"id": idAttr,
		"folder_id": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "The Monitors folder ID.",
		},
		"name": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "The alert rule name.",
		},
		"labels": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Alert rule labels as a JSON object with string values.",
		},
		"ds_type": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "The data source type.",
		},
		"ds_list": schema.ListAttribute{
			Computed:            true,
			ElementType:         types.StringType,
			MarkdownDescription: "Data source selectors.",
		},
		"ds_ids": schema.ListAttribute{
			Computed:            true,
			ElementType:         types.Int64Type,
			MarkdownDescription: "Explicit Monitors data source IDs used by this alert rule.",
		},
		"enabled": schema.BoolAttribute{
			Computed:            true,
			MarkdownDescription: "Whether the alert rule is enabled.",
		},
		"debug_log_enabled": schema.BoolAttribute{
			Computed:            true,
			MarkdownDescription: "Whether debug logs are enabled for this rule.",
		},
		"rule_configs": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "The Monitors rule configuration as JSON.",
		},
		"cron_pattern": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Cron expression with seconds.",
		},
		"timezone": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Timezone used to evaluate the cron expression.",
		},
		"delay_seconds": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "Evaluation delay in seconds.",
		},
		"enabled_times": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Enabled time windows as JSON.",
		},
		"annotations": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Alert annotations as a JSON object with string values.",
		},
		"description_type": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Description format.",
		},
		"description": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Alert rule description.",
		},
		"channel_ids": schema.ListAttribute{
			Computed:            true,
			ElementType:         types.Int64Type,
			MarkdownDescription: "Notification channel IDs.",
		},
		"repeat_interval": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "Repeat notification interval in seconds.",
		},
		"repeat_total": schema.Int64Attribute{
			Computed:            true,
			MarkdownDescription: "Maximum repeat notification count.",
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
	}
}

func populateMonitorAlertRuleDataSourceState(ctx context.Context, state *MonitorAlertRuleDataSourceModel, result *client.MonitorAlertRule, diags *diag.Diagnostics) {
	state.ID = Int64ToString(result.ID)
	state.FolderID = types.Int64Value(result.FolderID)
	state.Name = types.StringValue(result.Name)
	state.Labels = monitorStringMapJSONValue(result.Labels)
	state.DSType = types.StringValue(result.DSType)
	state.DSList = SliceToStringList(ctx, result.DSList, diags)
	state.DSIDs = SliceToInt64List(ctx, result.DSIDs, diags)
	state.Enabled = types.BoolValue(result.Enabled)
	state.DebugLogEnabled = types.BoolValue(result.DebugLogEnabled)
	state.RuleConfigs = monitorJSONValue(result.RuleConfigs)
	state.CronPattern = types.StringValue(result.CronPattern)
	state.Timezone = types.StringValue(result.Timezone)
	state.DelaySeconds = types.Int64Value(result.DelaySeconds)
	state.EnabledTimes = monitorJSONValue(result.EnabledTimes)
	state.Annotations = monitorStringMapJSONValue(result.Annotations)
	state.DescriptionType = types.StringValue(result.DescriptionType)
	state.Description = types.StringValue(result.Description)
	state.ChannelIDs = SliceToInt64List(ctx, result.ChannelIDs, diags)
	state.RepeatInterval = types.Int64Value(result.RepeatInterval)
	state.RepeatTotal = types.Int64Value(result.RepeatTotal)
	state.CreatorID = types.Int64Value(result.CreatorID)
	state.CreatorName = types.StringValue(result.CreatorName)
	state.UpdaterID = types.Int64Value(result.UpdaterID)
	state.UpdaterName = types.StringValue(result.UpdaterName)
	state.CreatedAt = types.Int64Value(result.CreatedAt)
	state.UpdatedAt = types.Int64Value(result.UpdatedAt)

	if state.Labels.IsNull() {
		state.Labels = types.StringValue("{}")
	}
	if state.Annotations.IsNull() {
		state.Annotations = types.StringValue("{}")
	}
}

func monitorAlertRuleListElement(ctx context.Context, item client.MonitorAlertRule, diags *diag.Diagnostics) MonitorAlertRuleListElementModel {
	element := MonitorAlertRuleListElementModel{
		ID:              Int64ToString(item.ID),
		FolderID:        types.Int64Value(item.FolderID),
		Name:            types.StringValue(item.Name),
		Labels:          monitorStringMapJSONValue(item.Labels),
		DSType:          types.StringValue(item.DSType),
		DSList:          SliceToStringList(ctx, item.DSList, diags),
		DSIDs:           SliceToInt64List(ctx, item.DSIDs, diags),
		Enabled:         types.BoolValue(item.Enabled),
		DebugLogEnabled: types.BoolValue(item.DebugLogEnabled),
		CronPattern:     types.StringValue(item.CronPattern),
		Timezone:        types.StringValue(item.Timezone),
		DelaySeconds:    types.Int64Value(item.DelaySeconds),
		Annotations:     monitorStringMapJSONValue(item.Annotations),
		DescriptionType: types.StringValue(item.DescriptionType),
		Description:     types.StringValue(item.Description),
		ChannelIDs:      SliceToInt64List(ctx, item.ChannelIDs, diags),
		RepeatInterval:  types.Int64Value(item.RepeatInterval),
		RepeatTotal:     types.Int64Value(item.RepeatTotal),
		CreatorID:       types.Int64Value(item.CreatorID),
		CreatorName:     types.StringValue(item.CreatorName),
		UpdaterID:       types.Int64Value(item.UpdaterID),
		UpdaterName:     types.StringValue(item.UpdaterName),
		CreatedAt:       types.Int64Value(item.CreatedAt),
		UpdatedAt:       types.Int64Value(item.UpdatedAt),
	}

	if element.Labels.IsNull() {
		element.Labels = types.StringValue("{}")
	}
	if element.Annotations.IsNull() {
		element.Annotations = types.StringValue("{}")
	}

	return element
}
