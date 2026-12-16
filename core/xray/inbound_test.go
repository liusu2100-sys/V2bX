package xray

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/InazumaV/V2bX/api/panel"
	"github.com/InazumaV/V2bX/conf"
	"github.com/xtls/xray-core/proxy/vless/inbound"
)

// testKey 生成一个 32 字节的 base64url 密钥，满足 xray-core 对 decryption 密钥长度的校验
func testKey(t *testing.T) string {
	t.Helper()
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func TestBuildVlessDecryption(t *testing.T) {
	key := testKey(t)
	cases := []struct {
		name    string
		node    panel.VAllssNode
		want    string
		wantErr bool
	}{
		{name: "encryption off", node: panel.VAllssNode{}, want: "none"},
		{name: "xboard none", node: panel.VAllssNode{Decryption: "none"}, want: "none"},
		{
			name: "xboard full string trimmed",
			node: panel.VAllssNode{Decryption: " mlkem768x25519plus.native.600s." + key + "\n"},
			want: "mlkem768x25519plus.native.600s." + key,
		},
		{
			name: "v2board joined",
			node: panel.VAllssNode{
				Encryption: "mlkem768x25519plus",
				EncryptionSettings: panel.EncSettings{
					Mode:          "xorpub",
					Ticket:        "300-600s",
					ServerPadding: "100-111-1111",
					PrivateKey:    key,
				},
			},
			want: "mlkem768x25519plus.xorpub.300-600s.100-111-1111." + key,
		},
		{name: "v2board none", node: panel.VAllssNode{Encryption: "none"}, want: "none"},
		{name: "v2board unsupported", node: panel.VAllssNode{Encryption: "aes-128-gcm"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildVlessDecryption(&tc.node)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// xboardVlessNode 模拟 Xboard（ServerService::buildNodeConfig）下发的 VLESS 配置，经面板客户端解析成 NodeInfo
func xboardVlessNode(t *testing.T, decryption string) *panel.NodeInfo {
	t.Helper()
	body := `{"protocol":"vless","listen_ip":"0.0.0.0","server_port":443,"network":"tcp","networkSettings":null,"tls":0,"flow":"","decryption":` +
		decryption + `,"tls_settings":null,"base_config":{"push_interval":60,"pull_interval":60}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c, err := panel.New(&conf.ApiConfig{APIHost: srv.URL, Key: "token", NodeType: "vless", NodeID: 1})
	if err != nil {
		t.Fatal(err)
	}
	node, err := c.GetNodeInfo()
	if err != nil {
		t.Fatal(err)
	}
	return node
}

// vlessConfig 构建入站并取出 xray-core 解析后的 VLESS 配置
func vlessConfig(t *testing.T, option *conf.Options, node *panel.NodeInfo) *inbound.Config {
	t.Helper()
	in, err := buildInbound(option, node, "test")
	if err != nil {
		t.Fatalf("buildInbound: %v", err)
	}
	inst, err := in.ProxySettings.GetInstance()
	if err != nil {
		t.Fatal(err)
	}
	cfg, ok := inst.(*inbound.Config)
	if !ok {
		t.Fatalf("unexpected proxy settings %T", inst)
	}
	return cfg
}

func TestBuildInbound_XboardVlessDecryption(t *testing.T) {
	key := testKey(t)
	option := &conf.Options{ListenIP: "0.0.0.0", XrayOptions: conf.NewXrayOptions()}

	t.Run("encryption on", func(t *testing.T) {
		cfg := vlessConfig(t, option, xboardVlessNode(t, `"mlkem768x25519plus.xorpub.600s.`+key+`"`))
		// xray-core 解析后：xorpub 对应 XorMode 1，600s 对应 SecondsFrom 600，剩下的是密钥
		if cfg.XorMode != 1 || cfg.SecondsFrom != 600 || cfg.Decryption != key {
			t.Fatalf("got XorMode=%d SecondsFrom=%d Decryption=%q", cfg.XorMode, cfg.SecondsFrom, cfg.Decryption)
		}
	})

	t.Run("encryption off", func(t *testing.T) {
		cfg := vlessConfig(t, option, xboardVlessNode(t, "null"))
		if cfg.Decryption != "none" {
			t.Fatalf("Decryption = %q, want none", cfg.Decryption)
		}
	})

	t.Run("invalid string rejected by xray-core", func(t *testing.T) {
		node := xboardVlessNode(t, `"mlkem768x25519plus.native.600s.this-is-not-a-valid-key"`)
		if _, err := buildInbound(option, node, "test"); err == nil {
			t.Fatal("expected error for invalid decryption")
		}
	})

	t.Run("fallback runs without encryption", func(t *testing.T) {
		// xray-core 不允许 fallbacks 与 decryption 同时使用，开启回落时按不加密构建（同时记录警告）
		fallback := &conf.Options{ListenIP: "0.0.0.0", XrayOptions: conf.NewXrayOptions()}
		fallback.XrayOptions.EnableFallback = true
		fallback.XrayOptions.FallBackConfigs = []conf.FallBackConfigForXray{{Dest: "80"}}
		cfg := vlessConfig(t, fallback, xboardVlessNode(t, `"mlkem768x25519plus.native.600s.`+key+`"`))
		if cfg.Decryption != "none" || len(cfg.Fallbacks) != 1 {
			t.Fatalf("got Decryption=%q fallbacks=%d", cfg.Decryption, len(cfg.Fallbacks))
		}
	})
}
