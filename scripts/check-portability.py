#!/usr/bin/env python3
from pathlib import Path
import re

root = Path(__file__).resolve().parents[1]
patterns = [
    re.compile(r"/Users/[^\s'\"]+"),
    re.compile(r"/tmp/[^\s'\"]+"),
    re.compile(r"/home/[^/\s]+/git/"),
]
ignored = {'.git', 'node_modules', 'dist', 'bin', 'data', 'workspaces', 'backups'}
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
for forbidden in [root / 'data' / 'sitefactory.db', root / 'bin' / 'sitefactory']:
    if forbidden.exists():
        raise SystemExit(f"generated local artifact exists: {forbidden}")
print("portability check passed")
