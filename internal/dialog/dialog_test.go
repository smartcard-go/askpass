package dialog_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/smartcard-go/askpass/internal/dialog"
)

func TestParsePrompt(t *testing.T) {
	p := dialog.ParsePrompt("Wrong PIN: 2 tries left\nEnter the PIN for 9A\nPIN:", dialog.ModeSecret)
	if p.Error != "Wrong PIN: 2 tries left" {
		t.Fatalf("Error = %q", p.Error)
	}
	if p.Description != "Enter the PIN for 9A" {
		t.Fatalf("Description = %q", p.Description)
	}
	if p.Label != "PIN:" {
		t.Fatalf("Label = %q", p.Label)
	}
}

func TestSecretSubmit(t *testing.T) {
	var got string
	view, st := dialog.NewView(dialog.Options{
		Title:     "PIV PIN",
		RawPrompt: "Enter PIN for 9A\nPIN:",
		Mode:      dialog.ModeSecret,
		OnSubmit:  func(v string) { got = v },
	})
	tt := ui.NewTester(view, 440, 240)
	defer tt.Close()

	if !tt.HasText("Enter PIN for 9A") || !tt.HasText("PIN:") {
		t.Fatalf("missing prompt texts: %q", tt.Texts())
	}
	tt.Type("123456")
	tt.Key(0, ui.KeyEnter)

	val, ok := st.Result()
	if !ok || val != "123456" || got != "123456" {
		t.Fatalf("got (%q, %v, cb=%q), want 123456", val, ok, got)
	}
}

func TestSecretCancel(t *testing.T) {
	canceled := false
	view, st := dialog.NewView(dialog.Options{
		RawPrompt: "Enter PIN:",
		Mode:      dialog.ModeSecret,
		OnCancel:  func() { canceled = true },
	})
	tt := ui.NewTester(view, 440, 240)
	defer tt.Close()

	tt.Type("999999")
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	val, ok := st.Result()
	if ok || val != "" || !canceled {
		t.Fatalf("expected cancel, got (%q, %v, cb=%v)", val, ok, canceled)
	}
}

func TestConfirmAndNone(t *testing.T) {
	view, st := dialog.NewView(dialog.Options{
		RawPrompt: "Allow signing with 9C?",
		Mode:      dialog.ModeConfirm,
	})
	tt := ui.NewTester(view, 440, 200)
	if err := tt.Click("Confirm"); err != nil {
		t.Fatal(err)
	}
	tt.Close()
	if val, ok := st.Result(); !ok || val != "yes" {
		t.Fatalf("confirm got (%q, %v)", val, ok)
	}

	view2, st2 := dialog.NewView(dialog.Options{
		RawPrompt: "Touch your security key.",
		Mode:      dialog.ModeNone,
	})
	tt2 := ui.NewTester(view2, 440, 180)
	if err := tt2.Click("OK"); err != nil {
		t.Fatal(err)
	}
	tt2.Close()
	if val, ok := st2.Result(); !ok || val != "" {
		t.Fatalf("none got (%q, %v)", val, ok)
	}
}
