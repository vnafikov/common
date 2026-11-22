package validation

import "net/netip"

func IsValidIPOrPrefix(value string) bool {
	if addr, err := netip.ParseAddr(value); err == nil {
		return addr.Zone() == ""
	}

	_, err := netip.ParsePrefix(value)
	return err == nil
}
