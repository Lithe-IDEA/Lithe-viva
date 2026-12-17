//go:build darwin || linux

package capi_test

import (
	"testing"
	"unsafe"

	"github.com/vivaui/viva/capi"
)

type formsClipDesc struct {
	Cap      uint32
	Len      uint32
	Buf      uintptr
	Reserved uint32
}

func formsClipboardRun(t *testing.T, lib library, slot *capi.Instance, driver formsClipDriver, action uint32, text string) (int, string) {
	t.Helper()
	instance := slot.InstancePointer()
	var buf []byte
	desc := formsClipDesc{}
	if action == 1 {
		buf = append([]byte(text), 0)
		desc.Len = uint32(len(text))
		desc.Buf = uintptr(unsafe.Pointer(&buf[0]))
	}
	if got := formsCall(t, lib, "viva_forms_clipboard_request", instance, uint64(action), uint64(uintptr(unsafe.Pointer(&desc)))); got != 0 {
		t.Fatalf("clipboard request %d: %s", action, capi.Status(got))
	}
	slot.Invalidate()
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after clipboard request: %v", err)
	}
	out := make([]byte, 512)
	res := formsClipDesc{Cap: uint32(len(out)), Buf: uintptr(unsafe.Pointer(&out[0]))}
	status := formsCall(t, lib, "viva_forms_clipboard_result", instance, uint64(uintptr(unsafe.Pointer(&res))), 0)
	if res.Len > uint32(len(out)-1) {
		t.Fatalf("clipboard result length %d exceeds test buffer", res.Len)
	}
	return int(status), string(out[:min(int(res.Len), len(out)-1)])
}

type formsClipDriver interface {
	Paint() error
	Clipboard() string
	SetClipboard(string)
}

func TestFormsClipboard(t *testing.T) {
	lib := openFormsLibrary(t)
	slot := formsMount(t, lib)
	driver := openFormsDriver(t, newFormsColumn(slot))
	driver.SetClipboard("host 剪贴板")

	status, got := formsClipboardRun(t, lib, slot, driver, 2, "")
	if status != 0 || got != "host 剪贴板" {
		t.Fatalf("get = status %s text %q, want host clipboard", capi.Status(status), got)
	}

	status, _ = formsClipboardRun(t, lib, slot, driver, 1, "插件 copy")
	if status != 0 || driver.Clipboard() != "插件 copy" {
		t.Fatalf("set = status %s clipboard %q, want 插件 copy", capi.Status(status), driver.Clipboard())
	}

	status, got = formsClipboardRun(t, lib, slot, driver, 2, "")
	if status != 0 || got != "插件 copy" {
		t.Fatalf("get after set = status %s text %q, want 插件 copy", capi.Status(status), got)
	}

	status, _ = formsClipboardRun(t, lib, slot, driver, 1, "")
	if status != 0 || driver.Clipboard() != "" {
		t.Fatalf("set empty = status %s clipboard %q", capi.Status(status), driver.Clipboard())
	}
	status, got = formsClipboardRun(t, lib, slot, driver, 2, "")
	if status != 0 || got != "" {
		t.Fatalf("get empty = status %s text %q", capi.Status(status), got)
	}
}

func TestFormsClipboardRejectsBadArgs(t *testing.T) {
	lib := openFormsLibrary(t)
	slot := formsMount(t, lib)
	instance := slot.InstancePointer()
	driver := openFormsDriver(t, newFormsColumn(slot))
	cases := []struct {
		probe uint32
		want  capi.Status
	}{
		{1048576, capi.StatusInvalidArg},
		{2097152, capi.StatusInvalidArg},
		{4194304, capi.StatusInvalidArg},
		{8388608, capi.StatusInvalidArg},
		{16777216, capi.StatusLimit},
	}
	for _, tc := range cases {
		formsCall(t, lib, "viva_forms_set_probe", instance, uint64(tc.probe), 0)
		slot.Invalidate()
		if err := driver.Paint(); err != nil {
			t.Fatalf("Paint probe %d: %v", tc.probe, err)
		}
		if got := formsStat(t, lib, instance, 11); capi.Status(got) != tc.want {
			t.Fatalf("probe %d status = %s, want %s", tc.probe, capi.Status(got), tc.want)
		}
	}
}
