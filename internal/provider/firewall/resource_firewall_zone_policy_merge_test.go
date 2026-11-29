package firewall

import (
	"context"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The controller reports connection_state_type in uppercase (CUSTOM), as the
// schema validator and go-unifi document. Merge must keep connection_states
// for CUSTOM, or every CUSTOM policy shows a perpetual diff after read/import.
func TestZonePolicyMergeKeepsCustomConnectionStates(t *testing.T) {
	for _, stateType := range []string{"CUSTOM", "custom"} {
		t.Run(stateType, func(t *testing.T) {
			m := &FirewallZonePolicyModel{}
			diags := m.Merge(context.Background(), &unifi.FirewallZonePolicy{
				ID:                  "pol",
				Name:                "p",
				ConnectionStateType: stateType,
				ConnectionStates:    []string{"NEW"},
				Schedule:            unifi.FirewallZonePolicySchedule{Mode: "ALWAYS"},
			})
			if diags.HasError() {
				t.Fatalf("merge: %v", diags)
			}
			if m.ConnectionStates.IsNull() {
				t.Fatalf("connection_states read as null for %q", stateType)
			}
			var got []string
			m.ConnectionStates.ElementsAs(context.Background(), &got, false)
			if len(got) != 1 || got[0] != "NEW" {
				t.Fatalf("connection_states = %v, want [NEW]", got)
			}
		})
	}
}

func TestZonePolicyMergeNullsConnectionStatesOtherwise(t *testing.T) {
	m := &FirewallZonePolicyModel{ConnectionStates: types.ListNull(types.StringType)}
	m.Merge(context.Background(), &unifi.FirewallZonePolicy{
		ID: "pol", ConnectionStateType: "ALL", ConnectionStates: []string{"NEW"},
		Schedule: unifi.FirewallZonePolicySchedule{Mode: "ALWAYS"},
	})
	if !m.ConnectionStates.IsNull() {
		t.Fatalf("connection_states should be null for ALL, got %v", m.ConnectionStates)
	}
}
