# Emoji data

`emoji.json` is generated from:

- Unicode 16.0 `emoji-test.txt` (emoji names, groups and status)
- Unicode CLDR English annotations (keywords and `tts` names)

Regenerate from the repository root after downloading both sources:

```sh
python3 scripts/gen_emoji.py emoji-test.txt annotations.json emoji/emoji.json
```

The sources and their license are described in [LICENSE](LICENSE). The
generator keeps default skin-tone presentations; skin-tone variants are left
for a later release.
