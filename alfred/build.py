#!/usr/bin/env python3
"""Build the ssh-clipboard Alfred workflow.

Usage:  python3 alfred/build.py [--host <ssh-host>]

Bakes <ssh-host> in as the default for hpcopy / hppaste so the
generated workflow imports ready to use, without committing the host
name to the repo (build outputs are gitignored).
"""

import argparse
import plistlib
import zipfile
from pathlib import Path

HERE     = Path(__file__).resolve().parent
PLIST    = HERE / "info.plist"
SCRIPTS  = HERE.parent / "macos"
WORKFLOW = HERE.parent / "ssh-clipboard.alfredworkflow"

parser = argparse.ArgumentParser(description="build the ssh-clipboard Alfred workflow")
parser.add_argument("--host", default="windows",
                    help="default ssh host baked into the workflow (default: windows)")
args = parser.parse_args()

T_COPY  = "B7C8D9E0-F1A2-4B3C-9D4E-5F6A7B8C9D01"
A_COPY  = "B7C8D9E0-F1A2-4B3C-9D4E-5F6A7B8C9D02"
T_PASTE = "B7C8D9E0-F1A2-4B3C-9D4E-5F6A7B8C9D03"
A_PASTE = "B7C8D9E0-F1A2-4B3C-9D4E-5F6A7B8C9D04"
O_PASTE = "B7C8D9E0-F1A2-4B3C-9D4E-5F6A7B8C9D05"

COPY_SCRIPT = '''host="${1:-$host}"
osascript -e 'tell application "System Events" to keystroke "c" using command down'
sleep 0.15
pbpaste | ./clip-push "$host"
'''

PASTE_SCRIPT = '''host="${1:-$host}"
./clip-pull "$host"
'''

README = """hpcopy / hppaste — sync the macOS clipboard with a Windows host over ssh.

hpcopy: simulates ⌘C in the front app, then pushes the macOS clipboard
to ~/.clipboard/in.txt on the Windows host.

hppaste: pulls ~/.clipboard/out.txt from the Windows host and pastes it
into the front app.

Both keywords accept an optional ssh-host argument (e.g. `hpcopy laptop`).
With no argument the workflow's `host` variable is used. Set that default
at build time:  python3 alfred/build.py --host <ssh-host>

Requires Accessibility permission for Alfred (System Settings →
Privacy & Security → Accessibility) so hpcopy can synthesize ⌘C.
"""

def kw(uid, k, sub):
    return {"uid": uid, "type": "alfred.workflow.input.keyword", "version": 1,
            "config": {"argumenttype": 1, "keyword": k, "title": k, "text": k,
                       "subtext": sub, "withspace": True}}

def sh(uid, src):
    return {"uid": uid, "type": "alfred.workflow.action.script", "version": 2,
            "config": {"concurrently": False, "escaping": 102, "script": src,
                       "scriptargtype": 1, "scriptfile": "", "subtype": "", "type": 0}}

def clip(uid):
    return {"uid": uid, "type": "alfred.workflow.output.clipboard", "version": 3,
            "config": {"autopaste": True, "clipboardtext": "{query}",
                       "ignoredynamic": False, "transient": False}}

def edge(dst):
    return {"destinationuid": dst, "modifiers": 0,
            "modifiersubtext": "", "vitoclose": False}

plist = {
    "bundleid": "com.jandubois.ssh-clipboard",
    "name": "ssh-clipboard",
    "category": "Tools",
    "createdby": "Jan Dubois",
    "description": "Sync the macOS clipboard with a Windows host over ssh.",
    "disabled": False, "version": "1.0", "webaddress": "", "readme": README,
    "variables": {"host": args.host},
    "objects": [
        kw(T_COPY, "hpcopy", "Copy selection to Windows clipboard"),
        sh(A_COPY, COPY_SCRIPT),
        kw(T_PASTE, "hppaste", "Paste Windows clipboard into front app"),
        sh(A_PASTE, PASTE_SCRIPT),
        clip(O_PASTE),
    ],
    "connections": {T_COPY: [edge(A_COPY)], T_PASTE: [edge(A_PASTE)],
                    A_PASTE: [edge(O_PASTE)]},
    "uidata": {
        T_COPY:  {"xpos": 40,  "ypos": 40},
        A_COPY:  {"xpos": 240, "ypos": 40},
        T_PASTE: {"xpos": 40,  "ypos": 180},
        A_PASTE: {"xpos": 240, "ypos": 180},
        O_PASTE: {"xpos": 440, "ypos": 180},
    },
}

with open(PLIST, "wb") as f:
    plistlib.dump(plist, f)
print(f"wrote {PLIST}")

def add_executable(z: zipfile.ZipFile, src: Path, arcname: str) -> None:
    info = zipfile.ZipInfo(arcname)
    info.compress_type = zipfile.ZIP_DEFLATED
    info.external_attr = 0o100755 << 16  # regular file, rwxr-xr-x
    z.writestr(info, src.read_bytes())

with zipfile.ZipFile(WORKFLOW, "w", zipfile.ZIP_DEFLATED) as z:
    z.write(PLIST, arcname="info.plist")
    add_executable(z, SCRIPTS / "clip-push", "clip-push")
    add_executable(z, SCRIPTS / "clip-pull", "clip-pull")
print(f"wrote {WORKFLOW}")
