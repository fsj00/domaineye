package constant

import "testing"

func TestTaskTypes(t *testing.T) {
	if TaskTypeDNSHealthCheck != "dns:health_check" {
		t.Errorf("Expected TaskTypeDNSHealthCheck to be 'dns:health_check', got %s", TaskTypeDNSHealthCheck)
	}

	if TaskTypeResolveDomain != "dns:resolve_domain" {
		t.Errorf("Expected TaskTypeResolveDomain to be 'dns:resolve_domain', got %s", TaskTypeResolveDomain)
	}
}
