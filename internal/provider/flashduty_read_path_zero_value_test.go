package provider

import (
	"context"
	"testing"

	"terraform-provider-flashduty/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// These tests guard against a class of bug where a server-side false/0 is
// mapped to a Null attribute value instead of a concrete BoolValue(false) /
// Int64Value(0). In terraform-plugin-framework, Null is the zero value of
// types.Bool / types.Int64, so an `if cond { set value }` with no else
// silently drops the case where the server's value is the type's zero
// value, producing permanent drift between state and a config that
// explicitly set the attribute to its zero value.

func TestChannelReadGroupZeroValues(t *testing.T) {
	r := &ChannelResource{}
	var diags diag.Diagnostics

	g := &client.ChannelGroup{
		Method:            "p",
		AllEqualsRequired: false,
		TimeWindow:        0,
		IScoreThreshold:   0,
	}

	result := r.readGroup(context.Background(), g, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	if result.AllEqualsRequired.IsNull() {
		t.Error("AllEqualsRequired: got Null, want BoolValue(false)")
	} else if result.AllEqualsRequired.ValueBool() != false {
		t.Errorf("AllEqualsRequired: got %v, want false", result.AllEqualsRequired.ValueBool())
	}

	if result.TimeWindow.IsNull() {
		t.Error("TimeWindow: got Null, want Int64Value(0)")
	} else if result.TimeWindow.ValueInt64() != 0 {
		t.Errorf("TimeWindow: got %v, want 0", result.TimeWindow.ValueInt64())
	}

	// IScoreThreshold has a documented valid range of 0.5-1.0, so 0 is not
	// a legal, distinct value the server would return for a configured
	// group - it stays Null on zero (not fixed).
	if !result.IScoreThreshold.IsNull() {
		t.Errorf("IScoreThreshold: got %v, want Null (0 is out of the documented 0.5-1.0 range)", result.IScoreThreshold.ValueFloat64())
	}
}

func TestRouteMapRouteToModelZeroValues(t *testing.T) {
	r := &RouteResource{}
	var diags diag.Diagnostics

	route := &client.Route{
		Cases: []client.RouteCase{
			{
				If:          []client.RouteFilter{{Key: "title", Oper: "IN", Vals: []string{"x"}}},
				Fallthrough: false,
			},
		},
	}

	model := &RouteResourceModel{}
	r.mapRouteToModel(context.Background(), route, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	got := model.Cases[0].Fallthrough
	if got.IsNull() {
		t.Error("Fallthrough: got Null, want BoolValue(false)")
	} else if got.ValueBool() != false {
		t.Errorf("Fallthrough: got %v, want false", got.ValueBool())
	}
}

func TestScheduleReadLayersZeroValues(t *testing.T) {
	r := &ScheduleResource{}
	var diags diag.Diagnostics

	layers := []client.ScheduleLayer{
		{
			LayerName:             "L1",
			Mode:                  0,
			LayerStart:            1704038400,
			RotationUnit:          "day",
			RotationValue:         1,
			FairRotation:          false,
			HandoffTime:           0,
			RestrictMode:          0,
			MaskContinuousEnabled: false,
			LayerEnd:              0,
		},
	}

	result := r.readLayers(context.Background(), layers, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if len(result) != 1 {
		t.Fatalf("got %d layers, want 1", len(result))
	}
	l := result[0]

	if l.FairRotation.IsNull() {
		t.Error("FairRotation: got Null, want BoolValue(false)")
	} else if l.FairRotation.ValueBool() != false {
		t.Errorf("FairRotation: got %v, want false", l.FairRotation.ValueBool())
	}

	if l.HandoffTime.IsNull() {
		t.Error("HandoffTime: got Null, want Int64Value(0)")
	} else if l.HandoffTime.ValueInt64() != 0 {
		t.Errorf("HandoffTime: got %v, want 0", l.HandoffTime.ValueInt64())
	}

	if l.RestrictMode.IsNull() {
		t.Error("RestrictMode: got Null, want Int64Value(0)")
	} else if l.RestrictMode.ValueInt64() != 0 {
		t.Errorf("RestrictMode: got %v, want 0", l.RestrictMode.ValueInt64())
	}

	if l.MaskContinuousEnabled.IsNull() {
		t.Error("MaskContinuousEnabled: got Null, want BoolValue(false)")
	} else if l.MaskContinuousEnabled.ValueBool() != false {
		t.Errorf("MaskContinuousEnabled: got %v, want false", l.MaskContinuousEnabled.ValueBool())
	}

	// LayerEnd is a Unix timestamp, not a duration. 0 has no meaning as a
	// real end time distinct from "no end configured", so it stays Null
	// on zero (not fixed).
	if !l.LayerEnd.IsNull() {
		t.Errorf("LayerEnd: got %v, want Null (0 is not a legal end timestamp)", l.LayerEnd.ValueInt64())
	}
}

func TestScheduleReadNotifyZeroAdvanceInTime(t *testing.T) {
	r := &ScheduleResource{}
	var diags diag.Diagnostics

	// A real notify block, explicitly configured with advance_in_time = 0,
	// but with other settings present so the server would never omit it.
	notify := &client.ScheduleNotify{
		AdvanceInTime: 0,
		By: &client.NotifyBy{
			FollowPreference: true,
		},
	}

	result := r.readNotify(context.Background(), notify, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if result == nil {
		t.Fatal("got nil ScheduleNotifyModel, want non-nil (By is set)")
	}

	if result.AdvanceInTime.IsNull() {
		t.Error("AdvanceInTime: got Null, want Int64Value(0)")
	} else if result.AdvanceInTime.ValueInt64() != 0 {
		t.Errorf("AdvanceInTime: got %v, want 0", result.AdvanceInTime.ValueInt64())
	}
}

// A genuinely empty notify block (server returns a non-nil struct with
// every field at its zero value, because the resource was never
// configured with `notify`) must still collapse to nil - it must not be
// resurrected as a non-nil block full of zero values just because
// AdvanceInTime is no longer Null-on-zero.
func TestScheduleReadNotifyFullyEmptyCollapsesToNil(t *testing.T) {
	r := &ScheduleResource{}
	var diags diag.Diagnostics

	notify := &client.ScheduleNotify{}

	result := r.readNotify(context.Background(), notify, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if result != nil {
		t.Errorf("got %+v, want nil for a fully empty notify block", result)
	}
}
