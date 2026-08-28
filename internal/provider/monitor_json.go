package provider

import (
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func parseMonitorJSONAttribute(attrName string, value types.String, diags *diag.Diagnostics) any {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}

	var result any
	if err := json.Unmarshal([]byte(value.ValueString()), &result); err != nil {
		diags.AddError(
			fmt.Sprintf("Invalid JSON for %s", attrName),
			fmt.Sprintf("%s must be a valid JSON value: %s", attrName, err),
		)
		return nil
	}

	return result
}

func parseMonitorStringMapAttribute(attrName string, value types.String, diags *diag.Diagnostics) map[string]string {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return nil
	}

	var result map[string]string
	if err := json.Unmarshal([]byte(value.ValueString()), &result); err != nil {
		diags.AddError(
			fmt.Sprintf("Invalid JSON object for %s", attrName),
			fmt.Sprintf("%s must be a JSON object with string values: %s", attrName, err),
		)
		return nil
	}

	return result
}

func canonicalMonitorJSONString(attrName string, value types.String, diags *diag.Diagnostics) types.String {
	if value.IsNull() || value.IsUnknown() || value.ValueString() == "" {
		return types.StringNull()
	}

	parsed := parseMonitorJSONAttribute(attrName, value, diags)
	if diags.HasError() {
		return value
	}

	return monitorJSONValue(parsed)
}

func monitorJSONValue(value any) types.String {
	if value == nil {
		return types.StringNull()
	}

	jsonValue, err := json.Marshal(value)
	if err != nil || string(jsonValue) == "null" {
		return types.StringNull()
	}

	return types.StringValue(string(jsonValue))
}

func monitorStringMapJSONValue(value map[string]string) types.String {
	if value == nil {
		return types.StringNull()
	}

	return monitorJSONValue(value)
}
