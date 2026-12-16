package xray

import (
	"context"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	"github.com/xtls/xray-core/app/router"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
	routingSession "github.com/xtls/xray-core/features/routing/session"
	coreConf "github.com/xtls/xray-core/infra/conf"
)

// 发布包会把 example/ 下的 route.json 和 custom_outbound.json 装到 /etc/V2bX/。
// 不运行配置向导、直接手写 config.json 时，xray 内核用的就是这两个文件，
// 所以它们必须能被 V2bX 加载，并且普通流量要走直连出站。
func TestExampleRouteConfig(t *testing.T) {
	dir := filepath.Join("..", "..", "example")
	// geoip:private 从这里读取 geoip.dat，线上由 AssetPath 设置同一个环境变量
	t.Setenv("XRAY_LOCATION_ASSET", dir)

	// 加载方式与 xray.go 一致
	data, err := os.ReadFile(filepath.Join(dir, "route.json"))
	if err != nil {
		t.Fatal(err)
	}
	rc := &coreConf.RouterConfig{}
	if err := json.Unmarshal(data, rc); err != nil {
		t.Fatalf("unmarshal route.json: %v", err)
	}
	rcfg, err := rc.Build()
	if err != nil {
		t.Fatalf("build route.json: %v", err)
	}

	data, err = os.ReadFile(filepath.Join(dir, "custom_outbound.json"))
	if err != nil {
		t.Fatal(err)
	}
	var outbounds []coreConf.OutboundDetourConfig
	if err := json.Unmarshal(data, &outbounds); err != nil {
		t.Fatalf("unmarshal custom_outbound.json: %v", err)
	}
	if len(outbounds) == 0 {
		t.Fatal("custom_outbound.json defines no outbound")
	}
	tags := make(map[string]bool)
	for _, o := range outbounds {
		if _, err := o.Build(); err != nil {
			t.Fatalf("build outbound %q: %v", o.Tag, err)
		}
		tags[o.Tag] = true
	}

	conds := make([]router.Condition, len(rcfg.Rule))
	for i, r := range rcfg.Rule {
		if !tags[r.GetTag()] {
			t.Errorf("rule %d routes to outbound %q, which custom_outbound.json does not define", i, r.GetTag())
		}
		if conds[i], err = r.BuildCondition(); err != nil {
			t.Fatalf("build condition of rule %d: %v", i, err)
		}
	}

	// 按顺序取第一条命中的规则，和 xray 路由的取法一致（这里不做 DNS 解析）；
	// 都不命中时走第一个出站
	route := func(dest net.Destination, protocol string) string {
		ctx := session.ContextWithOutbounds(context.Background(), []*session.Outbound{{Target: dest}})
		if protocol != "" {
			ctx = session.ContextWithContent(ctx, &session.Content{Protocol: protocol})
		}
		rctx := routingSession.AsRoutingContext(ctx)
		for i, c := range conds {
			if c.Apply(rctx) {
				return rcfg.Rule[i].GetTag()
			}
		}
		return outbounds[0].Tag
	}

	cases := []struct {
		name     string
		dest     net.Destination
		protocol string
		want     string
	}{
		{"domain goes direct", net.TCPDestination(net.DomainAddress("www.example.com"), 443), "", "IPv4_out"},
		{"public ip goes direct", net.TCPDestination(net.ParseAddress("1.1.1.1"), 443), "", "IPv4_out"},
		{"udp goes direct", net.UDPDestination(net.DomainAddress("www.example.com"), 443), "", "IPv4_out"},
		{"private ip is blocked", net.TCPDestination(net.ParseAddress("10.0.0.1"), 80), "", "block"},
		{"bittorrent is blocked", net.TCPDestination(net.DomainAddress("tracker.example.com"), 6881), "bittorrent", "block"},
	}
	for _, tc := range cases {
		if got := route(tc.dest, tc.protocol); got != tc.want {
			t.Errorf("%s: routed to %q, want %q", tc.name, got, tc.want)
		}
	}
}
