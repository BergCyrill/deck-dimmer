# deck-dimmer

Turns an Elgato Stream Deck dark while your Mac is locked, instead of showing
the Elgato screensaver at full brightness.

## How it works

The Elgato Stream Deck app opens the deck exclusively, so no other program can
send it commands while the app runs. deck-dimmer therefore runs as a launchd
user agent and listens for the `com.apple.screenIsLocked` /
`com.apple.screenIsUnlocked` notifications:

- **Lock:** quit the Stream Deck app (graceful quit, SIGTERM as fallback),
  then set the deck brightness to 0 over USB HID.
- **Unlock:** relaunch the Stream Deck app, which restores its own brightness
  and profiles. If the app was not running at lock time, deck-dimmer restores
  the brightness itself (`-restore-brightness`, default 50).

Trade-off: after unlocking, the keys take a few seconds to come back while the
app and its plugins start.

Tested with a Stream Deck MK.2 (USB product ID `0x0080`). Other
second-generation decks likely use the same brightness report; pass
`-product-id` to try one.

## Getting started

Enter the dev shell (Go, gopls, golangci-lint, Ginkgo, Task, pre-commit):

```sh
direnv allow   # or: nix develop
pre-commit install --install-hooks
pre-commit install --hook-type pre-push
```

Common tasks:

```sh
task test       # Ginkgo test suite
task lint       # golangci-lint
task run        # run in the foreground (logs to stderr)
task install    # install to ~/.local/bin and load the launchd agent
task logs       # follow ~/Library/Logs/deck-dimmer.log
task uninstall  # unload the agent and remove the binary
```

## Project layout

```text
cmd/deck-dimmer/     entry point: flags, wiring, event loop
internal/dimmer/     lock/unlock logic (pure Go, tested with fakes)
internal/deck/       USB HID brightness report + IOKit access
internal/elgato/     quit/launch the Stream Deck app
internal/lockwatch/  macOS screen lock notifications (CoreFoundation)
launchd/             launchd agent template used by `task install`
```
