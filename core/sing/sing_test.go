package sing

import (
	"net"
	"strconv"
	"testing"

	"github.com/InazumaV/V2bX/api/panel"
	"github.com/InazumaV/V2bX/conf"
	vCore "github.com/InazumaV/V2bX/core"
)

func getFreePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func TestSingLifecycleAndShadowsocksHotReload(t *testing.T) {
	c, err := New(&conf.CoreConfig{
		SingConfig: &conf.SingConfig{
			LogConfig: conf.SingLogConfig{
				Disabled: true,
			},
			NtpConfig: conf.SingNtpConfig{
				Enable: false,
			},
		},
	})
	if err != nil {
		t.Fatalf("New sing core failed: %v", err)
	}
	if err = c.Start(); err != nil {
		t.Fatalf("Start sing core failed: %v", err)
	}
	defer c.Close()

	port := getFreePort(t)
	nodeInfo := &panel.NodeInfo{
		Id:   3,
		Type: "shadowsocks",
		Common: &panel.CommonNode{
			ServerPort: port,
		},
		Shadowsocks: &panel.ShadowsocksNode{
			Cipher:    "2022-blake3-aes-128-gcm",
			ServerKey: "RS3ADnRLfZ4jjni0LkWPUw==",
		},
	}
	opts := &conf.Options{
		ListenIP: "127.0.0.1",
		SingOptions: &conf.SingOptions{
			TCPFastOpen: false,
		},
	}

	tag := "test-ss2022"
	if err = c.AddNode(tag, nodeInfo, opts); err != nil {
		t.Fatalf("AddNode failed: %v", err)
	}

	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dynamically added inbound not listening on %s: %v", addr, err)
	}
	_ = conn.Close()

	users := []panel.UserInfo{
		{Id: 1, Uuid: "11111111-1111-1111-1111-111111111111"},
		{Id: 2, Uuid: "22222222-2222-2222-2222-222222222222"},
	}
	added, err := c.AddUsers(&vCore.AddUsersParams{
		Tag:      tag,
		Users:    users,
		NodeInfo: nodeInfo,
	})
	if err != nil {
		t.Fatalf("AddUsers failed: %v", err)
	}
	if added != 2 {
		t.Fatalf("added = %d, want 2", added)
	}

	if err = c.DelUsers(users[:1], tag, nodeInfo); err != nil {
		t.Fatalf("DelUsers failed: %v", err)
	}

	if err = c.DelNode(tag); err != nil {
		t.Fatalf("DelNode failed: %v", err)
	}

	// Verify port was released after DelNode.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("port %s still held after DelNode: %v", addr, err)
	}
	_ = ln.Close()
}
