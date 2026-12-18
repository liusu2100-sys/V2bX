package node

import (
	"bytes"
	"crypto/tls"
	"os"
	"path/filepath"
	"testing"

	"github.com/InazumaV/V2bX/conf"
)

// 下面的 lego 测试会真实访问 Let's Encrypt 生产环境：注册 ACME 账户，
// 再用 DNS-01 验证申请证书，受 Let's Encrypt 的频率限制，还需要真实的域名和
// DNS 服务商凭据，所以默认跳过。要运行时设置这些环境变量：
//
//	V2BX_LEGO_TEST=1                   打开这组测试
//	V2BX_LEGO_EMAIL=you@example.com    注册 ACME 账户用的邮箱
//	V2BX_LEGO_DOMAIN=node.example.com  申请证书的域名，DNS 托管在下面的服务商
//	V2BX_LEGO_PROVIDER=cloudflare      lego 的 DNS 服务商名，不设时用 cloudflare
//
// 服务商凭据用 lego 自己的环境变量传入，例如 cloudflare 是 CF_DNS_API_TOKEN。
// 账户文件和证书都写在 t.TempDir() 里，测试结束后自动删除。
func newTestLego(t *testing.T) *Lego {
	t.Helper()
	if os.Getenv("V2BX_LEGO_TEST") != "1" {
		t.Skip("会访问 Let's Encrypt，设置 V2BX_LEGO_TEST=1 才运行，见 newTestLego 的注释")
	}
	email := os.Getenv("V2BX_LEGO_EMAIL")
	domain := os.Getenv("V2BX_LEGO_DOMAIN")
	if email == "" || domain == "" {
		t.Fatal("V2BX_LEGO_TEST=1 时还需要设置 V2BX_LEGO_EMAIL 和 V2BX_LEGO_DOMAIN")
	}
	provider := os.Getenv("V2BX_LEGO_PROVIDER")
	if provider == "" {
		provider = "cloudflare"
	}
	dir := t.TempDir()
	l, err := NewLego(&conf.CertConfig{
		CertMode:   "dns",
		Email:      email,
		CertDomain: domain,
		Provider:   provider,
		CertFile:   filepath.Join(dir, "cert.pem"),
		KeyFile:    filepath.Join(dir, "cert.key"),
	})
	if err != nil {
		t.Fatalf("new lego: %v", err)
	}
	return l
}

func TestLego_CreateCertByDns(t *testing.T) {
	l := newTestLego(t)
	if err := l.CreateCert(); err != nil {
		t.Fatalf("create cert: %v", err)
	}
	if _, err := tls.LoadX509KeyPair(l.config.CertFile, l.config.KeyFile); err != nil {
		t.Fatalf("load created cert: %v", err)
	}
}

// 续期要先有一张证书，这里先申请一张；新证书离到期还远，RenewCert 应该什么都不做。
func TestLego_RenewCert(t *testing.T) {
	l := newTestLego(t)
	if err := l.CreateCert(); err != nil {
		t.Fatalf("create cert: %v", err)
	}
	before, err := os.ReadFile(l.config.CertFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := l.RenewCert(); err != nil {
		t.Fatalf("renew cert: %v", err)
	}
	after, err := os.ReadFile(l.config.CertFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("cert is not due for renewal but the file was rewritten")
	}
}
