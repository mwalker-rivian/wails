//go:build windows

package windows

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/wailsapp/go-webview2/pkg/edge"
	w "golang.org/x/sys/windows"
)

type fakeFocuser struct {
	err    error
	calls  int
	reason edge.COREWEBVIEW2_MOVE_FOCUS_REASON
}

func (f *fakeFocuser) MoveFocus(reason edge.COREWEBVIEW2_MOVE_FOCUS_REASON) error {
	f.calls++
	f.reason = reason
	return f.err
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prevOut, prevFlags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	})
	return &buf
}

// onFocus must not go through Chromium.Focus, whose MoveFocus failure path
// calls os.Exit(1). With an unembedded Chromium the controller is nil, so this
// test panics if onFocus is reverted to f.chromium.Focus() (nil dereference
// inside go-webview2) or if the nil check is moved into focusWebview (typed-nil
// interface). It needs no window and no WebView2 runtime: NewChromium makes no
// COM calls.
func TestOnFocusWithoutControllerIsNoop(t *testing.T) {
	buf := captureLog(t)
	f := &Frontend{chromium: edge.NewChromium()}

	f.onFocus(nil)

	if buf.Len() != 0 {
		t.Errorf("log = %q, want empty", buf.String())
	}
}

// focusWebview logs a failed MoveFocus and returns. E_INVALIDARG is used as an
// example failure (it is what upstream saw on tray restore). The HRESULT
// behind the window.print() crash in the original report is not known.
func TestFocusWebviewFailureIsLoggedWithHRESULT(t *testing.T) {
	buf := captureLog(t)
	fake := &fakeFocuser{err: w.Errno(0x80070057)} // E_INVALIDARG

	focusWebview(fake)

	if fake.calls != 1 {
		t.Fatalf("MoveFocus calls = %d, want 1", fake.calls)
	}
	if fake.reason != edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC {
		t.Errorf("MoveFocus reason = %v, want PROGRAMMATIC", fake.reason)
	}
	got := buf.String()
	for _, want := range []string{"[WebView2] Focus failed", fake.err.Error(), "HRESULT 0x80070057"} {
		if !strings.Contains(got, want) {
			t.Errorf("log = %q, want it to contain %q", got, want)
		}
	}
}

func TestFocusWebviewSuccessLogsNothing(t *testing.T) {
	buf := captureLog(t)
	fake := &fakeFocuser{}

	focusWebview(fake)

	if fake.calls != 1 {
		t.Fatalf("MoveFocus calls = %d, want 1", fake.calls)
	}
	if fake.reason != edge.COREWEBVIEW2_MOVE_FOCUS_REASON_PROGRAMMATIC {
		t.Errorf("MoveFocus reason = %v, want PROGRAMMATIC", fake.reason)
	}
	if buf.Len() != 0 {
		t.Errorf("log = %q, want empty", buf.String())
	}
}
