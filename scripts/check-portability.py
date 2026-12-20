#!/usr/bin/env python3
from pathlib import Path
import re

root = Path(__file__).resolve().parents[1]
patterns = [
    re.compile(r"/Users/[^\s'\"]+"),
    re.compile(r"/tmp/[^\s'\"]+"),
    re.compile(r"/home/[^/\s]+/git/"),
]
ignored = {'.git', 'node_modules', 'dist', 'bin', 'data', 'workspaces', 'backups', 'exports', 'docs/showcase'}
for path in root.rglob('*'):
    if not path.is_file() or any(part in ignored for part in path.parts):
        continue
    if path.name in {'check-portability.sh', 'check-portability.py'}:
        continue
    try:
        text = path.read_text(errors='ignore')
    except OSError:
        continue
    for pattern in patterns:
        match = pattern.search(text)
        if match:
            print(f"{path}:{match.group(0)}")
            raise SystemExit("portability check failed")
# Only fail on git-tracked generated artifacts; untracked local runtime data is fine.
tracked = set()
try:
    import subprocess
    out = subprocess.run(['git', 'ls-files'], cwd=root, capture_output=True, text=True, timeout=30)
    if out.returncode == 0:
        tracked = set(out.stdout.splitlines())
except Exception:
    tracked = set()
for forbidden in ['data/sitefactory.db', 'bin/sitefactory', 'bin/sitefactory-backup']:
    if (root / forbidden).exists() and (not tracked or forbidden in tracked):
        raise SystemExit(f"generated local artifact tracked in git: {forbidden}")
print("portability check passed")
