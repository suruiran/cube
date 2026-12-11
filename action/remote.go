package action

import (
	"net"
	"net/http"
	"strings"
)

type IRemoteIPProvider interface {
	Get(req *http.Request) string
}

type _HeaderRemoteIPProvider struct {
	headers []string
}

func (p *_HeaderRemoteIPProvider) Get(req *http.Request) string {
	raw := req.RemoteAddr
	for _, h := range p.headers {
		if ips := req.Header.Get(h); ips != "" {
			first, _, _ := strings.Cut(ips, ",")
			raw = strings.TrimSpace(first)
			break
		}
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		return host
	}
	return raw
}

func NewHeadersRemoteIPProvider(headers ...string) IRemoteIPProvider {
	return &_HeaderRemoteIPProvider{headers: headers}
}
