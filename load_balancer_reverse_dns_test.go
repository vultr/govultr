package govultr

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestLoadBalancerReverseDNS(t *testing.T) {
	setup()
	defer teardown()
	const path = "/v2/load-balancers/lb/reverse-dns"
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			t.Errorf("unexpected %s", r.Method)
		}
		fmt.Fprint(w, `{"ipv4":["a.example.com"],"ipv6":[{"ip":"2001:db8::1","domain":"b.example.com"}]}`)
	})
	mux.HandleFunc(path+"/", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		var want string
		switch r.Method + " " + r.URL.Path {
		case "PUT " + path + "/ipv4":
			want = `{"v4":"a.example.com"}`
		case "POST " + path + "/ipv6":
			want = `{"v6":[{"ip":"2001:db8::1","domain":"b.example.com"}]}`
		case "DELETE " + path + "/ipv6/2001:db8::1":
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if strings.TrimSpace(string(body)) != want {
			t.Errorf("got %s, want %s", body, want)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	lb := client.LoadBalancer
	dns, _, err := lb.GetReverseDNS(ctx, "lb")
	if err != nil || len(dns.IPV4) != 1 || dns.IPV4[0] != "a.example.com" || len(dns.IPV6) != 1 || dns.IPV6[0] != (LBReverseIPV6{IP: "2001:db8::1", Domain: "b.example.com"}) {
		t.Fatalf("got %+v, %v", dns, err)
	}
	if err := lb.UpdateReverseIPV4(ctx, "lb", dns.IPV4[0]); err != nil {
		t.Fatal(err)
	}
	if err := lb.AddReverseIPV6(ctx, "lb", dns.IPV6); err != nil {
		t.Fatal(err)
	}
	if err := lb.DeleteReverseIPV6(ctx, "lb", dns.IPV6[0].IP); err != nil {
		t.Fatal(err)
	}
	if _, _, err := lb.GetReverseDNS(ctx, "unknown"); err == nil {
		t.Fatal("missing API error")
	}
}
