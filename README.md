# smartcard-askpass

Pure-Go (`CGO_ENABLED=0`), native GPU-drawn `SSH_ASKPASS` / `SUDO_ASKPASS` / `SMARTCARD_ASKPASS` GUI built with [MyGo](https://mygo.run/). No webview, no JavaScript, no cgo, and follows your desktop's light/dark theme.

## Features

- Compatible with OpenSSH's `SSH_ASKPASS` contract:
  - Default (`SSH_ASKPASS_PROMPT` unset): masked secret input with **Show input** toggle, `Enter` to unlock, `Esc` to cancel.
  - `SSH_ASKPASS_PROMPT=confirm` (or `--confirm`): yes/no confirmation (writes `yes` and exits `0`, or exits `1` on cancel).
  - `SSH_ASKPASS_PROMPT=none` (or `--none`): informational notice with `OK`.
- Highlights error lines (e.g. `Wrong PIN: 2 tries left`) in the theme's danger color.
- Opens always-on-top with OS **content protection** enabled to block screenshots/screen sharing of the dialog.
- Closes cleanly (exit `1`, no output) on `SIGTERM` / `SIGINT` (e.g. when a smartcard is removed mid-prompt).

## Usage

```sh
# Use across all smartcard-go tools
export SMARTCARD_ASKPASS=smartcard-askpass

# Or across OpenSSH, Git, and smartcard-go tools
export SSH_ASKPASS=smartcard-askpass
export SSH_ASKPASS_REQUIRE=prefer   # or "force" to always use the GUI

# Test directly
smartcard-askpass --title "PIV PIN" "Enter PIN for 9A\nPIN:"
smartcard-askpass --confirm "Allow signing with key 9C?"
```

## License

MIT — see [LICENSE](LICENSE).
