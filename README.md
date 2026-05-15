# ssh-clipboard

A clipboard bridge between macOS and a Windows host over ssh — built because Windows.app's built-in clipboard sharing did not work for me.

## How it works

On Windows, `ssh-clipboard.exe` runs in the background and watches two files plus the system clipboard:

- `~/.clipboard/in.txt`: when this file changes, the watcher copies its contents to the Windows clipboard.
- `~/.clipboard/out.txt`: whenever the Windows clipboard changes by any means other than `in.txt`, the new contents land here.

On macOS, two POSIX shell scripts move bytes through ssh:

- `clip-push <ssh-host>` reads stdin, strips CR, and `scp`s to the host's `in.txt`.
- `clip-pull <ssh-host>` `scp`s the host's `out.txt` and writes it to stdout.

## Repo layout

```
macos/      clip-push, clip-pull
windows/    Go daemon (clipboard.go, install.go, main.go) and test.ps1
alfred/     build.py — generates an Alfred workflow with hpcopy / hppaste
```

## Setup

### Windows daemon

Cross-compile from macOS, copy over, and register for autostart at login:

```sh
cd windows
GOOS=windows GOARCH=amd64 go build -ldflags="-H=windowsgui -s -w" -o ssh-clipboard.exe .
scp ssh-clipboard.exe <ssh-host>:
ssh <ssh-host> ./ssh-clipboard.exe --install
```

`--install` writes an HKCU `Run` registry entry, spawns a detached daemon, and shows a confirmation MessageBox. `--uninstall` deletes the registry entry and stops the daemon. Logs go to `%USERPROFILE%\.clipboard\ssh-clipboard.log`.

### macOS scripts

```sh
pbpaste | macos/clip-push <ssh-host>
macos/clip-pull <ssh-host> | pbcopy
```

### Alfred workflow (optional)

```sh
python3 alfred/build.py --host <ssh-host>
open ssh-clipboard.alfredworkflow
```

The workflow exposes two keyword triggers in Alfred:

- `hpcopy [host]` — synthesizes ⌘C in the front app, then runs `clip-push`.
- `hppaste [host]` — runs `clip-pull` and pastes into the front app.

`hpcopy` needs Accessibility permission for Alfred (System Settings → Privacy & Security → Accessibility).

## Testing

With the Windows daemon running, on the Windows host:

```powershell
pwsh windows\test.ps1
```

Two probes verify each direction of the sync.

## License

Apache 2.0. See [LICENSE](LICENSE).
