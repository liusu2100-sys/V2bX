package node

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/InazumaV/V2bX/conf"
)

// 配置向导默认把证书放在 /etc/V2bX/cert/，新装的机器上这个目录还不存在，
// self 模式要自己建好目录再生成证书，否则节点启动失败。
func TestRequestSelfCertCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cert", "nested")
	c := &Controller{Options: &conf.Options{CertConfig: &conf.CertConfig{
		CertMode:   "self",
		CertDomain: "node.example.com",
		CertFile:   filepath.Join(dir, "node.example.com.cer"),
		KeyFile:    filepath.Join(dir, "node.example.com.key"),
	}}}
	if err := c.requestCert(); err != nil {
		t.Fatalf("request self cert: %v", err)
	}
	pair, err := tls.LoadX509KeyPair(c.CertConfig.CertFile, c.CertConfig.KeyFile)
	if err != nil {
		t.Fatalf("load generated cert: %v", err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		t.Fatalf("parse generated cert: %v", err)
	}
	if err := leaf.VerifyHostname("node.example.com"); err != nil {
		t.Errorf("generated cert does not cover the domain: %v", err)
	}
}

// 私钥丢失时会重新生成两份文件，原来的证书文件比新证书长也不能留下旧内容。
func TestGenerateSelfCertOverwritesLongerFile(t *testing.T) {
	dir := t.TempDir()
	certPath := filepath.Join(dir, "node.example.com.cer")
	keyPath := filepath.Join(dir, "node.example.com.key")
	old := bytes.Repeat([]byte("-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n"), 100)
	if err := os.WriteFile(certPath, old, 0644); err != nil {
		t.Fatal(err)
	}
	if err := generateSelfSslCertificate("node.example.com", certPath, keyPath); err != nil {
		t.Fatalf("generate self cert: %v", err)
	}
	data, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatal(err)
	}
	block, rest := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE" {
		t.Fatal("cert file does not start with a certificate block")
	}
	if rest = bytes.TrimSpace(rest); len(rest) != 0 {
		t.Errorf("cert file keeps %d bytes of the old content", len(rest))
	}
	if _, err := tls.LoadX509KeyPair(certPath, keyPath); err != nil {
		t.Errorf("load regenerated cert: %v", err)
	}
}
