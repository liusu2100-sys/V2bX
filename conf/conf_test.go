package conf

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConf_LoadFromPath(t *testing.T) {
	c := New()
	t.Log(c.LoadFromPath("../example/config.json"), c.NodeConfig)
}

// Watch 收到文件变化后会先等 5 秒再重新加载配置并回调，所以这里最多等 15 秒。
func TestConf_Watch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"Log":{"Level":"info"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	c := New()
	if err := c.LoadFromPath(path); err != nil {
		t.Fatal(err)
	}
	// 测试结束后监听协程仍在运行，回调里不能阻塞，也不能用 t
	reloaded := make(chan struct{}, 1)
	if err := c.Watch(path, "", "", func() {
		select {
		case reloaded <- struct{}{}:
		default:
		}
	}); err != nil {
		t.Fatalf("watch: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"Log":{"Level":"debug"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	select {
	case <-reloaded:
	case <-time.After(15 * time.Second):
		t.Fatal("reload callback not called within 15s after the config file changed")
	}
	if c.LogConfig.Level != "debug" {
		t.Errorf("Log.Level = %q after reload, want %q", c.LogConfig.Level, "debug")
	}
}
