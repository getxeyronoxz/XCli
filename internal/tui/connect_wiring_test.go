package tui

import (
	"strings"
	"testing"

	"github.com/getxeyronoxz/xcli/internal/tui/components/dialog"
	"github.com/getxeyronoxz/xcli/internal/tui/util"
)

// /connect (aliases /provider, /login) is the first-run setup path: typing
// it must open the connect dialog without an agent/model being configured.
func TestSlashConnectOpensDialog(t *testing.T) {
	m := appModel{connectDialog: dialog.NewConnectDialogCmp()}

	next, cmd := m.handleSlash("/connect")
	if cmd == nil {
		t.Fatal("/connect returned no command")
	}
	msg := cmd()
	if _, ok := msg.(dialog.ShowConnectDialogMsg); !ok {
		t.Fatalf("/connect emitted %T, want ShowConnectDialogMsg", msg)
	}

	model, _ := next.Update(msg)
	typed, ok := model.(appModel)
	if !ok {
		t.Fatalf("Update returned %T, want appModel", model)
	}
	if !typed.showConnectDialog {
		t.Fatal("/connect did not open the connect dialog")
	}
}

func TestSlashProviderAliasPreselectsKeyEntry(t *testing.T) {
	m := appModel{connectDialog: dialog.NewConnectDialogCmp()}

	next, cmd := m.handleSlash("/provider anthropic")
	if cmd == nil {
		t.Fatal("/provider returned no command")
	}
	model, _ := next.Update(cmd())
	typed := model.(appModel)
	if !typed.showConnectDialog {
		t.Fatal("/provider did not open the connect dialog")
	}
	if v := typed.connectDialog.ViewString(); !strings.Contains(v, "API key") {
		t.Fatalf("/provider anthropic must jump to key entry:\n%s", v)
	}
}

func TestSlashUnknownStillWarns(t *testing.T) {
	m := appModel{connectDialog: dialog.NewConnectDialogCmp()}

	_, cmd := m.handleSlash("/bogus")
	if cmd == nil {
		t.Fatal("unknown command returned no command")
	}
	info, ok := cmd().(util.InfoMsg)
	if !ok || info.Type != util.InfoTypeWarn {
		t.Fatalf("unknown command emitted %T %+v, want warn InfoMsg", cmd(), cmd())
	}
}
