package notifier

import (
	"errors"
	"reflect"
	"testing"

	"github.com/godbus/dbus/v5"
)

type FakeDbusObject struct {
	dbus.BusObject
	gotMethod string
	gotFlags dbus.Flags
	gotArgs []any
	retErr error
}

func (f *FakeDbusObject) Call(method string, flags dbus.Flags, args ...any) *dbus.Call {
	f.gotMethod = method
	f.gotFlags = flags
	f.gotArgs = args
	return &dbus.Call{Err: f.retErr}
}

func TestNotify_BuildsCorrectDBusCall(t *testing.T) {
	fake := &FakeDbusObject{}
	n := &Notifier{obj: fake}
	msg := Notification{Summary: "build failed", Body: "main #42"}

	err := n.Notify(msg)

	if err != nil {
		t.Fatalf("Notify returned error: %v", err)
	}
	if fake.gotMethod != dbusInterface+".Notify" {
		t.Errorf("method = %q, want %q", fake.gotMethod, dbusInterface+".Notify")
	}
	want := []any{
		appName,
		uint32(0),
		"applications-internet",
		"build failed",
		"main #42",
		[]string{},
		map[string]dbus.Variant{},
		int32(-1),
	}
	if !reflect.DeepEqual(fake.gotArgs, want) {
		t.Errorf("args =\n  %#v\nwant\n  %#v", fake.gotArgs, want)
	}
}

func TestNotify_PropagatesError(t *testing.T) {
	wantErr := errors.New("dbus boom")
	fake := &FakeDbusObject{retErr: wantErr}
	n := &Notifier{obj: fake}

	err := n.Notify(Notification{Summary: "x"})

	if !errors.Is(err, wantErr) {
		t.Errorf("Notify error = %v, want %v", err, wantErr)
	}
}



