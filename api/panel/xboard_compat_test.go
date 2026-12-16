package panel

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/InazumaV/V2bX/conf"
)

// newConfigClient 模拟面板的 config 接口固定返回 body，并创建对接它的客户端
func newConfigClient(t *testing.T, nodeType string, machineID int, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c, err := New(&conf.ApiConfig{
		APIHost:   srv.URL,
		Key:       "token",
		NodeType:  nodeType,
		NodeID:    1,
		MachineID: machineID,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func getNodeInfo(t *testing.T, c *Client) *NodeInfo {
	t.Helper()
	node, err := c.GetNodeInfo()
	if err != nil {
		t.Fatalf("GetNodeInfo: %v", err)
	}
	if node == nil {
		t.Fatal("GetNodeInfo: got nil node")
	}
	return node
}

func TestGetNodeInfo_HysteriaBandwidth(t *testing.T) {
	const baseConfig = `"base_config":{"push_interval":60,"pull_interval":60}`
	cases := []struct {
		name      string
		nodeType  string
		machineID int
		body      string
		wantUp    int // 服务端发送上限（客户端下载）
		wantDown  int // 服务端接收上限（客户端上传）
	}{
		{
			// 修改版 V2board 按服务端视角下发，保持不变
			name:     "v2board hysteria2",
			nodeType: "hysteria2",
			body:     `{"version":2,"host":"a.com","server_port":443,"server_name":"a.com","up_mbps":100,"down_mbps":500,"ignore_client_bandwidth":false,"obfs":null,"obfs-password":null,` + baseConfig + `}`,
			wantUp:   100,
			wantDown: 500,
		},
		{
			// Xboard 按客户端视角下发（上行 50 = 客户端上传），v1 接口靠 protocol 字段识别后对调
			name:     "xboard v1 hysteria2",
			nodeType: "hysteria2",
			body:     `{"protocol":"hysteria","listen_ip":"0.0.0.0","server_port":443,"network":null,"networkSettings":null,"version":2,"host":"a.com","server_name":"a.com","tls_settings":{"server_name":"a.com","allow_insecure":false},"up_mbps":50,"down_mbps":200,"obfs":null,"obfs-password":null,` + baseConfig + `}`,
			wantUp:   200,
			wantDown: 50,
		},
		{
			// 机器令牌接口只有 Xboard 提供，即使没有 protocol 字段也按 Xboard 处理
			name:      "xboard machine token hysteria2",
			nodeType:  "hysteria2",
			machineID: 3,
			body:      `{"server_port":443,"version":2,"server_name":"a.com","up_mbps":50,"down_mbps":200,` + baseConfig + `}`,
			wantUp:    200,
			wantDown:  50,
		},
		{
			name:     "xboard v1 hysteria",
			nodeType: "hysteria",
			body:     `{"protocol":"hysteria","listen_ip":"0.0.0.0","server_port":443,"version":1,"host":"a.com","server_name":"a.com","up_mbps":50,"down_mbps":200,"obfs":"pass",` + baseConfig + `}`,
			wantUp:   200,
			wantDown: 50,
		},
		{
			name:     "v2board hysteria",
			nodeType: "hysteria",
			body:     `{"version":1,"host":"a.com","server_port":443,"server_name":"a.com","up_mbps":100,"down_mbps":500,"obfs":"pass",` + baseConfig + `}`,
			wantUp:   100,
			wantDown: 500,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := getNodeInfo(t, newConfigClient(t, tc.nodeType, tc.machineID, tc.body))
			var up, down int
			switch tc.nodeType {
			case "hysteria":
				up, down = node.Hysteria.UpMbps, node.Hysteria.DownMbps
			case "hysteria2":
				up, down = node.Hysteria2.UpMbps, node.Hysteria2.DownMbps
			}
			if up != tc.wantUp || down != tc.wantDown {
				t.Fatalf("got up=%d down=%d, want up=%d down=%d", up, down, tc.wantUp, tc.wantDown)
			}
		})
	}
}

func TestGetNodeInfo_VlessDecryption(t *testing.T) {
	const decryption = "mlkem768x25519plus.native.600s.dGVzdC1rZXktdGVzdC1rZXktdGVzdC1rZXktMTI"
	cases := []struct {
		name           string
		body           string
		wantDecryption string
		wantEnabled    bool
	}{
		{
			// Xboard ServerService::buildNodeConfig 的 VLESS 格式：开启加密时下发完整的服务端串
			name:           "xboard encryption on",
			body:           `{"protocol":"vless","listen_ip":"0.0.0.0","server_port":443,"network":"tcp","networkSettings":null,"tls":0,"flow":"xtls-rprx-vision","decryption":"` + decryption + `","tls_settings":null,"base_config":{"push_interval":60,"pull_interval":60}}`,
			wantDecryption: decryption,
			wantEnabled:    true,
		},
		{
			name:        "xboard encryption off",
			body:        `{"protocol":"vless","listen_ip":"0.0.0.0","server_port":443,"network":"tcp","networkSettings":null,"tls":0,"flow":"","decryption":null,"tls_settings":null,"base_config":{"push_interval":60,"pull_interval":60}}`,
			wantEnabled: false,
		},
		{
			// 修改版 V2board 下发 encryption 与 encryption_settings
			name:        "v2board encryption on",
			body:        `{"server_port":443,"network":"tcp","networkSettings":{},"tls":0,"flow":"","tls_settings":{},"encryption":"mlkem768x25519plus","encryption_settings":{"mode":"native","ticket":"600s","server_padding":"","private_key":"k"},"base_config":{"push_interval":60,"pull_interval":60}}`,
			wantEnabled: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			node := getNodeInfo(t, newConfigClient(t, "vless", 0, tc.body))
			if node.VAllss.Decryption != tc.wantDecryption {
				t.Errorf("Decryption = %q, want %q", node.VAllss.Decryption, tc.wantDecryption)
			}
			if got := node.VAllss.EncryptionEnabled(); got != tc.wantEnabled {
				t.Errorf("EncryptionEnabled() = %v, want %v", got, tc.wantEnabled)
			}
		})
	}
}

func TestVAllssNode_EncryptionEnabled(t *testing.T) {
	cases := []struct {
		node VAllssNode
		want bool
	}{
		{VAllssNode{}, false},
		{VAllssNode{Decryption: "none"}, false},
		{VAllssNode{Decryption: " "}, false},
		{VAllssNode{Encryption: "none"}, false},
		{VAllssNode{Decryption: "mlkem768x25519plus.native.600s.key"}, true},
		{VAllssNode{Encryption: "mlkem768x25519plus"}, true},
	}
	for _, tc := range cases {
		if got := tc.node.EncryptionEnabled(); got != tc.want {
			t.Errorf("%+v: EncryptionEnabled() = %v, want %v", tc.node, got, tc.want)
		}
	}
}
