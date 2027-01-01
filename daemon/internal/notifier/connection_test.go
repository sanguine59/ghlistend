package notifier

import (
	"os"
	"testing"
)

func TestCloseKeepsOtherNotifierConnected(t *testing.T) {
	if os.Getenv("DBUS_SESSION_BUS_ADDRESS") == "" {
		t.Skip("run under dbus-run-session to exercise connection ownership")
	}
	first, err := New()
	if err != nil {
		t.Fatal(err)
	}
	second, err := New()
	if err != nil {
		first.Close()
		t.Fatal(err)
	}
	defer second.Close()

	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	if first.conn.Connected() {
		t.Error("closed notifier is still connected")
	}
	if !second.conn.Connected() {
		t.Error("closing the first notifier disconnected the second")
	}
}
