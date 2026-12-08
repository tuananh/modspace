#!/usr/bin/env python3
"""Generate emoji/emoji.json from Unicode emoji-test and CLDR annotations.

Sources:
  https://unicode.org/Public/emoji/16.0/emoji-test.txt
  https://github.com/unicode-org/cldr-json (cldr-annotations-full, en)
"""
import json
import re
import sys

EMOJI_TEST = sys.argv[1] if len(sys.argv) > 1 else "emoji-test.txt"
ANNOTATIONS = sys.argv[2] if len(sys.argv) > 2 else "annotations.json"
OUT = sys.argv[3] if len(sys.argv) > 3 else "emoji/emoji.json"

groups = {
    "Smileys & Emotion": "smileys",
    "People & Body": "people",
    "Animals & Nature": "nature",
    "Food & Drink": "food",
    "Travel & Places": "travel",
    "Activities": "activities",
    "Objects": "objects",
    "Symbols": "symbols",
    "Flags": "flags",
}

with open(ANNOTATIONS, encoding="utf-8") as f:
    ann = json.load(f)["annotations"]["annotations"]

def norm_key(s):
    return s.replace("\ufe0f", "")

by_key = {}
for k, v in ann.items():
    by_key.setdefault(norm_key(k), v)

group = subgroup = None
bases = []
variants = {}
tone_mods = {0x1F3FB: 0, 0x1F3FC: 1, 0x1F3FD: 2, 0x1F3FE: 3, 0x1F3FF: 4}
line_re = re.compile(r"^([0-9A-F ]+)\s*;\s*([a-z-]+)\s*#\s*(\S+)\s+E[\d.]+\s+(.*)$")
with open(EMOJI_TEST, encoding="utf-8") as f:
    for line in f:
        line = line.rstrip("\n")
        if line.startswith("# group:"):
            group = line.split(":", 1)[1].strip()
            continue
        if line.startswith("# subgroup:"):
            subgroup = line.split(":", 1)[1].strip()
            continue
        if group == "Component":
            continue
        m = line_re.match(line)
        if not m or m.group(2) != "fully-qualified":
            continue
        char = m.group(3)
        tones = [tone_mods[ord(r)] for r in char if ord(r) in tone_mods]
        if tones:
            # Multi-person multi-tone sequences are left out for now.
            if len(tones) != 1:
                continue
            base = "".join(r for r in char if ord(r) not in tone_mods)
            variants.setdefault(base, {})[tones[0]] = char
            continue
        name = m.group(4).strip()
        data = by_key.get(norm_key(char)) or {}
        tts = data.get("tts") or []
        if tts:
            name = tts[0]
        keywords = list(data.get("default") or [])
        # The category and subgroup are searchable too.
        keywords += [groups.get(group, ""), subgroup or ""]
        keywords += name.lower().replace("-", " ").split()
        seen = set()
        clean = []
        for k in keywords:
            k = k.strip().lower()
            if not k or k in seen:
                continue
            seen.add(k)
            clean.append(k)
            if len(clean) >= 14:
                break
        bases.append({
            "c": char,
            "n": name,
            "k": clean,
            "g": groups.get(group, "symbols"),
            "s": subgroup or "",
        })

out = []
for item in bases:
    tones = variants.get(item["c"], {})
    if tones:
        item["t"] = [tones.get(i, "") for i in range(5)]
    out.append(item)

with open(OUT, "w", encoding="utf-8") as f:
    json.dump(out, f, ensure_ascii=False, separators=(",", ":"))
print(f"{len(out)} emoji", {g: sum(1 for e in out if e["g"] == g) for g in groups.values()})
