package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/smartcard-go/askpass/internal/dialog"
)

var (
	version = "dev"
	commit  = "none"
)

func main() {
	var (
		title       string
		confirmFlag bool
		noneFlag    bool
		showVersion bool
	)
	fs := flag.NewFlagSet("smartcard-askpass", flag.ContinueOnError)
	fs.StringVar(&title, "title", os.Getenv("SMARTCARD_ASKPASS_TITLE"), "Window title")
	fs.BoolVar(&confirmFlag, "confirm", false, "Ask for yes/no confirmation (same as SSH_ASKPASS_PROMPT=confirm)")
	fs.BoolVar(&noneFlag, "none", false, "Show informational message only (same as SSH_ASKPASS_PROMPT=none)")
	fs.BoolVar(&showVersion, "version", false, "Print version information")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if showVersion {
		fmt.Printf("smartcard-askpass %s (%s)\n", version, commit)
		return
	}

	mode := dialog.ParseMode(os.Getenv("SSH_ASKPASS_PROMPT"))
	if confirmFlag {
		mode = dialog.ModeConfirm
	} else if noneFlag {
		mode = dialog.ModeNone
	}

	rawPrompt := strings.Join(fs.Args(), " ")
	winTitle := strings.TrimSpace(title)
	if winTitle == "" {
		winTitle = "smartcard-askpass"
	}

	view, state := dialog.NewView(dialog.Options{
		Title:     title,
		RawPrompt: rawPrompt,
		Mode:      mode,
		OnSubmit:  func(string) { mygo.App.Quit() },
		OnCancel:  func() { mygo.App.Quit() },
	})

	// Close cleanly (exit 1, no output) on SIGTERM/SIGINT (e.g. when a card is removed).
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigCh
		state.Clear()
		mygo.App.Quit()
	}()

	height := 230
	if mode != dialog.ModeSecret {
		height = 175
	}
	if strings.Count(rawPrompt, "\n") >= 2 {
		height += 48
	}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:             winTitle,
			Width:             440,
			Height:            height,
			AlwaysOnTop:       true,
			ContentProtection: true,
			Modal:             true,
			Content:           ui.View(view),
		})
	})

	if err := mygo.App.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "smartcard-askpass: %v\n", err)
		os.Exit(1)
	}

	val, ok := state.Result()
	if !ok {
		os.Exit(1)
	}
	if mode != dialog.ModeNone {
		_, _ = fmt.Fprintln(os.Stdout, val)
	}
}
