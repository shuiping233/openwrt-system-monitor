package routers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"openwrt-diskio-api/backend/dns"
	"openwrt-diskio-api/backend/model"

	"github.com/danielgtaylor/huma/v2"
)

var dnsQueryService *dns.DnsQueryService

type DnsQueryInput struct {
	IP []string `query:"ip,explode" required:"true" doc:"Target IP addresses (supports repeated ip params or comma-separated values)"`
}

type DnsQueryOutput struct {
	Body model.DnsResult
}

func InitDnsQueryService(dnsServerIp string, dnsQueryTimeout time.Duration) {
	dnsQueryService = dns.NewDnsQueryService(
		dnsServerIp,
		dnsQueryTimeout,
	)
}

func StartDnsQueryService(ctx context.Context) {
	if dnsQueryService != nil {
		dnsQueryService.Start(ctx)
	}
}

func RegisterDnsRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "query-dns-ptr",
		Method:      http.MethodGet,
		Path:        "/dns/query",
		Summary:     "Reverse DNS lookup for IP addresses",
		Tags:        []string{"DNS"},
	}, func(ctx context.Context, input *DnsQueryInput) (*DnsQueryOutput, error) {
		finalIps := make([]string, 0, len(input.IP))
		for _, item := range input.IP {
			for part := range strings.SplitSeq(item, ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" {
					finalIps = append(finalIps, trimmed)
				}
			}
		}

		if len(finalIps) == 0 {
			return nil, huma.Error400BadRequest(`"ip" parameter is empty`)
		}

		lookupCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()

		results, err := dnsQueryService.LookupAddrContext(lookupCtx, finalIps)
		if err != nil {
			return nil, huma.Error500InternalServerError(err.Error())
		}

		return &DnsQueryOutput{Body: results}, nil
	})
}
