package govultr

import (
	"context"
	"net/http"
	"net/url"
)

// LoadBalancerReverseDNS contains the PTR records on a load balancer.
type LoadBalancerReverseDNS struct {
	IPV4 []string        `json:"ipv4"`
	IPV6 []LBReverseIPV6 `json:"ipv6"`
}

// LBReverseIPV6 maps a full IPv6 address to its PTR target.
type LBReverseIPV6 struct {
	IP     string `json:"ip"`
	Domain string `json:"domain"`
}

func lbReversePath(id string) string {
	return lbPath + "/" + url.PathEscape(id) + "/reverse-dns"
}

// GetReverseDNS retrieves IPv4 and IPv6 PTR records.
func (l *LoadBalancerHandler) GetReverseDNS(ctx context.Context, lbID string) (*LoadBalancerReverseDNS, *http.Response, error) {
	req, err := l.client.NewRequest(ctx, http.MethodGet, lbReversePath(lbID), nil)
	if err != nil {
		return nil, nil, err
	}
	var records LoadBalancerReverseDNS
	resp, err := l.client.DoWithContext(ctx, req, &records)
	if err != nil {
		return nil, resp, err
	}
	return &records, resp, nil
}

// UpdateReverseIPV4 sets the PTR target for the load balancer's IPv4 address.
func (l *LoadBalancerHandler) UpdateReverseIPV4(ctx context.Context, lbID, domain string) error {
	return l.writeReverseDNS(ctx, http.MethodPut, lbReversePath(lbID)+"/ipv4", map[string]string{"v4": domain})
}

// AddReverseIPV6 sets PTR targets for addresses within the load balancer's subnet.
func (l *LoadBalancerHandler) AddReverseIPV6(ctx context.Context, lbID string, records []LBReverseIPV6) error {
	return l.writeReverseDNS(ctx, http.MethodPost, lbReversePath(lbID)+"/ipv6", map[string][]LBReverseIPV6{"v6": records})
}

// DeleteReverseIPV6 removes one IPv6 PTR record.
func (l *LoadBalancerHandler) DeleteReverseIPV6(ctx context.Context, lbID, ip string) error {
	return l.writeReverseDNS(ctx, http.MethodDelete, lbReversePath(lbID)+"/ipv6/"+url.PathEscape(ip), nil)
}

func (l *LoadBalancerHandler) writeReverseDNS(ctx context.Context, method, path string, body interface{}) error {
	req, err := l.client.NewRequest(ctx, method, path, body)
	if err != nil {
		return err
	}
	_, err = l.client.DoWithContext(ctx, req, nil)
	return err
}
