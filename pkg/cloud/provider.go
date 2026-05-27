// Package cloud defines the interface for cloud security group operations.
package cloud

// AddIngressRuleReq carries the parameters needed to add an inbound rule.
type AddIngressRuleReq struct {
	AccessKeyID     string
	AccessKeySecret string
	// IP is the source IP in CIDR notation, e.g. "1.2.3.4/32".
	IP          string
	Description string
}

// Provider is the interface that each cloud vendor must implement.
type Provider interface {
	// Name returns the display name of the provider.
	Name() string
	// AddIngressRule adds an allow-inbound rule for the given IP to all
	// security groups accessible by the credentials.
	AddIngressRule(req AddIngressRuleReq) error
}
