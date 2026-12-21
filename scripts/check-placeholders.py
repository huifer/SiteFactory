#!/usr/bin/env python3
"""Placeholder & launch-readiness scanner for SiteFactory website build output.

Scans a built site directory (default: dist) for launch-blocking issues:
  - example.com placeholder domains in canonical/sitemap/robots/OG tags
  - truncated/ellipsis placeholder URLs (e.g. https://amazon.com/dp/B0C...)
  - lorem ipsum text
  - TODO/FIXME markers in shipped HTML
  - image references (HTML <img> and JSON-LD image/logo/url) without a matching file
  - missing 404.html
  - missing llms.txt (AI-answer readiness)
  - JSON-LD blocks that fail to parse
  - sitemap/robots carrying the placeholder site

Exit code 0 = clean, 1 = hits found (use as a CI/QA gate command).
Usage: python3 scripts/check-placeholders.py [site_dir]
"""
import json
import re
import sys
from pathlib import Path

PLACEHOLDER_DOMAINS = ("example.com", "example.org", "example.net")
ELLIPSIS_URL = re.compile(r"https?://[^\s\"'<>]*\.\.\.")
LOREM = re.compile(r"lorem ipsum", re.IGNORECASE)
TODO = re.compile(r"\b(TODO|FIXME|XXX|PLACEHOLDER)\b")
IMG_SRC = re.compile(r"<img[^>]+src=[\"']([^\"']+)[\"']")
JSONLD = re.compile(r"<script type=\"application/ld\+json\">(.*?)</script>", re.S)
JSONLD_URL_KEYS = ("url", "image", "logo", "contentUrl")


def local_target(site_dir: Path, src: str) -> Path | None:
    if src.startswith(("http", "data:", "//")):
        return None
    return site_dir / src.lstrip("/")


def collect_jsonld_urls(node, out: list[str]) -> None:
    if isinstance(node, dict):
        for key, value in node.items():
            if key in JSONLD_URL_KEYS and isinstance(value, str):
                out.append(value)
            else:
                collect_jsonld_urls(value, out)
    elif isinstance(node, list):
        for item in node:
            collect_jsonld_urls(item, out)


def scan(site_dir: Path) -> list[str]:
    hits: list[str] = []
    html_files = sorted(site_dir.rglob("*.html"))
    if not html_files:
        return [f"{site_dir}: no HTML files found (build the site first)"]

    for path in html_files:
        text = path.read_text(encoding="utf-8", errors="replace")
        rel = path.relative_to(site_dir)
        for domain in PLACEHOLDER_DOMAINS:
            if domain in text:
                hits.append(f"{rel}: placeholder domain {domain}")
        for match in ELLIPSIS_URL.finditer(text):
            hits.append(f"{rel}: truncated placeholder URL {match.group(0)!r}")
        if LOREM.search(text):
            hits.append(f"{rel}: lorem ipsum text")
        for match in TODO.finditer(text):
            hits.append(f"{rel}: {match.group(0)} marker")
        for src in IMG_SRC.findall(text):
            target = local_target(site_dir, src)
            if target is not None and not target.exists():
                hits.append(f"{rel}: missing image {src}")
        for raw in JSONLD.findall(text):
            try:
                data = json.loads(raw)
            except json.JSONDecodeError as err:
                hits.append(f"{rel}: invalid JSON-LD: {err}")
                continue
            urls: list[str] = []
            collect_jsonld_urls(data, urls)
            for src in urls:
                target = local_target(site_dir, src)
                if target is not None and not target.exists():
                    hits.append(f"{rel}: missing JSON-LD referenced asset {src}")

    # Required build artifacts
    if not (site_dir / "404.html").exists():
        hits.append(f"{site_dir}: missing 404.html")
    if not (site_dir / "llms.txt").exists():
        hits.append(f"{site_dir}: missing llms.txt (AI-answer readiness)")

    # sitemap/robots must not carry the placeholder site either
    for name in ("sitemap-index.xml", "sitemap-0.xml", "robots.txt"):
        path = site_dir / name
        if path.exists():
            text = path.read_text(encoding="utf-8", errors="replace")
            for domain in PLACEHOLDER_DOMAINS:
                if domain in text:
                    hits.append(f"{name}: placeholder domain {domain}")

    # llms.txt links must exist in the build output
    llms = site_dir / "llms.txt"
    if llms.exists():
        for match in re.finditer(r"\((https?://[^)]+)\)", llms.read_text(encoding="utf-8")):
            url = match.group(1)
            for domain in PLACEHOLDER_DOMAINS:
                if domain in url:
                    hits.append(f"llms.txt: placeholder URL {url}")
                    break
    return hits


def main() -> int:
    site_dir = Path(sys.argv[1] if len(sys.argv) > 1 else "dist")
    hits = scan(site_dir)
    if hits:
        print(f"PLACEHOLDER SCAN FAILED: {len(hits)} hit(s) in {site_dir}")
        for hit in hits[:200]:
            print(f"  - {hit}")
        if len(hits) > 200:
            print(f"  ... and {len(hits) - 200} more")
        return 1
    print(f"PLACEHOLDER SCAN CLEAN: {site_dir}")
    return 0


if __name__ == "__main__":
    sys.exit(main())