package network

import "testing"

// WAN networks store "" for ipv6_interface_type and network_group. Import must
// accept it, and an omitted value must not be defaulted to none/LAN (which an
// apply would write to the live WAN).
func TestWANEmptyFieldsRoundTrip(t *testing.T) {
	s := ResourceNetwork().Schema
	for _, k := range []string{"ipv6_interface_type", "network_group"} {
		if s[k].Default != nil {
			t.Errorf("%s: Default %v would overwrite the stored WAN value", k, s[k].Default)
		}
		if !s[k].Computed {
			t.Errorf("%s: must be Computed so an omitted value keeps the stored one", k)
		}
	}
	for _, v := range []string{"", "none", "pd", "static", "single_network"} {
		if _, errs := validateIpV6InterfaceType(v, "ipv6_interface_type"); len(errs) > 0 {
			t.Errorf("ipv6_interface_type %q rejected: %v", v, errs)
		}
	}
	if _, errs := validateIpV6InterfaceType("bogus", "ipv6_interface_type"); len(errs) == 0 {
		t.Error("ipv6_interface_type \"bogus\" accepted")
	}
}
