#!/usr/bin/env python3
"""Validate the Antigravity CLI plugin manifest and packaged files."""

import json
import stat
from pathlib import Path

import yaml


ROOT = Path(__file__).resolve().parents[2]
PLUGIN_ROOT = ROOT / "plugins" / "antigravity"
MANIFEST = PLUGIN_ROOT / "plugin.json"
EXPECTED_SCHEMA = "https://antigravity.google/schemas/v1/plugin.json"
ALLOWED_MANIFEST_KEYS = {
    "$schema", "name", "displayName", "version", "description", "logo",
    "suggestedPrompts", "author", "homepage", "repository", "license", "keywords", "disabled",
}
EXECUTABLE_SCRIPTS = ("launch-revdiff.sh", "detect-ref.sh", "read-latest-history.sh")
SOURCED_SCRIPTS = ("agentdeck-window.sh",)
SYNCED_REFERENCES = ("config.md", "usage.md")


def load_json(path: Path) -> dict:
    with path.open(encoding="utf-8") as stream:
        return json.load(stream)


def extract_output_fallback_line(path: Path) -> str:
    for line in path.read_text(encoding="utf-8").splitlines():
        trimmed = line.strip()
        if trimmed.startswith('output_file="$('):
            return trimmed
    raise AssertionError(f"{path}: missing output_file fallback command")


def main() -> None:
    if not __debug__:
        raise RuntimeError("assertions must be enabled for plugin validation")

    manifest = load_json(MANIFEST)
    claude_marketplace = load_json(ROOT / ".claude-plugin" / "marketplace.json")
    claude_versions = {p["name"]: p["version"] for p in claude_marketplace["plugins"]}

    unknown_keys = set(manifest) - ALLOWED_MANIFEST_KEYS
    assert not unknown_keys, f"unexpected plugin.json keys: {sorted(unknown_keys)}"
    assert manifest.get("$schema") == EXPECTED_SCHEMA, f"unexpected $schema: {manifest.get('$schema')}"
    assert manifest.get("name") == "revdiff", f"unexpected name: {manifest.get('name')}"
    assert manifest.get("version") == claude_versions["revdiff"], (
        "Antigravity and Claude marketplace versions differ"
    )
    if "displayName" in manifest:
        assert isinstance(manifest["displayName"], str) and manifest["displayName"].strip()
    if "suggestedPrompts" in manifest:
        prompts = manifest["suggestedPrompts"]
        assert isinstance(prompts, list) and 1 <= len(prompts) <= 3
        assert all(isinstance(p, str) and p.strip() for p in prompts)
    keywords = manifest.get("keywords")
    assert isinstance(keywords, list) and "revdiff" in keywords, "keywords must include 'revdiff'"

    logo = (PLUGIN_ROOT / manifest["logo"]).resolve()
    assert logo.is_relative_to(PLUGIN_ROOT) and logo.is_file(), f"invalid logo: {manifest['logo']}"

    skill_root = PLUGIN_ROOT / "skills" / "revdiff"
    codex_scripts = ROOT / "plugins" / "codex" / "skills" / "revdiff" / "scripts"
    for name in EXECUTABLE_SCRIPTS + SOURCED_SCRIPTS:
        dst = skill_root / "scripts" / name
        assert dst.is_file() and dst.read_bytes() == (codex_scripts / name).read_bytes(), (
            f"script {name} missing or differs from plugins/codex/skills/revdiff/scripts/{name}"
        )
        if name in EXECUTABLE_SCRIPTS:
            assert dst.stat().st_mode & stat.S_IXUSR, f"script {name} is not executable"

    claude_refs = ROOT / ".claude-plugin" / "skills" / "revdiff" / "references"
    for name in SYNCED_REFERENCES:
        dst = skill_root / "references" / name
        assert dst.is_file() and dst.read_bytes() == (claude_refs / name).read_bytes(), (
            f"reference {name} missing or differs from .claude-plugin/skills/revdiff/references/{name}"
        )
    codex_usage = ROOT / "plugins" / "codex" / "skills" / "revdiff" / "references" / "usage.md"
    assert (skill_root / "references" / "usage.md").read_bytes() == codex_usage.read_bytes(), (
        "usage.md differs from plugins/codex/skills/revdiff/references/usage.md"
    )
    assert (skill_root / "references" / "install.md").is_file(), "missing reference: install.md"
    assert (skill_root / "references" / "examples.md").is_file(), "missing reference: examples.md"

    skill_md = skill_root / "SKILL.md"
    assert skill_md.is_file(), "missing skills/revdiff/SKILL.md"
    _, frontmatter_raw, skill_body = skill_md.read_text(encoding="utf-8").split("---\n", 2)
    meta = yaml.safe_load(frontmatter_raw)
    assert meta.get("name") == "revdiff", f"unexpected SKILL.md name: {meta.get('name')}"
    desc = meta.get("description", "")
    assert isinstance(desc, str) and 1 <= len(desc) <= 1024, "SKILL.md description must be 1..1024 chars"
    assert len(skill_body.encode("utf-8")) <= 24000, "SKILL.md body exceeds 24000 bytes"
    assert extract_output_fallback_line(skill_md) == extract_output_fallback_line(
        ROOT / ".claude-plugin" / "skills" / "revdiff" / "SKILL.md"
    ), "SKILL.md output_file fallback line differs from Claude plugin"

    print("Antigravity plugin manifest and files are valid")


if __name__ == "__main__":
    main()
