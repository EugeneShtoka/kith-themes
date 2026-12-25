# kith themes

Color themes for [kith](https://github.com/EugeneShtoka/kith)'s graphical clients: the
desktop window and Android. Each theme is one file in [`themes/`](themes).

## Using a theme

Put the file in the `themes/` folder beside your kith config (`~/.config/kith/themes/`)
and name it in `config.toml`:

```toml
[gui.theme]
mode = "cobalt"   # the file's name, without .toml
```

A gallery in kith's Settings, which lists and downloads these themes, is on its way.

## The file

```toml
# Cobalt: deep blue, green text, yellow and pink highlights.
base = "dark"          # "light" or "dark": the colors a role left out takes
accent = "#00aaff"
background = "#193549"
```

`base` is required. Every color is `#rrggbb` and every role is optional:

| Role | What it colors |
|---|---|
| `accent` | highlights: words a search found, poll bars, a banner's edge, the outline of what has the focus |
| `background` | the window behind everything |
| `surface` | cards and menus over the window |
| `text` | text |
| `muted` | secondary text: times, hints, disabled controls |
| `link` | links in messages |
| `selection` | the selected row in a list without the focus |
| `unread` | the unread badge |
| `mention` | the mention badge |
| `bar` | the top bar and the rail |
| `raised` | buttons and fields |
| `border` | lines between panes |
| `unread_text` | an unread badge's count |
| `mention_text` | a mention badge's count |
| `badge` | a badge's background; where it is set, the counts are in `unread_text` and `mention_text` on it |
| `focus` | the row you are on in the list that has the focus |
| `focus_text` | that row's text |

## Adding yours

1. Fork this repo and add `themes/<name>.toml`: lowercase letters, digits and dashes.
   `light` and `dark` are kith's own.
2. Start it with a comment line or two saying what it looks like.
3. Open a pull request. A screenshot of kith in it helps the review.

The `check` workflow reads every file in `themes/` and fails on an unknown key, a `base`
other than `light` or `dark`, a color that is not `#rrggbb`, or a bad file name. To run
it yourself: `cd check && go run . ../themes`.

## License

The themes are dedicated to the public domain under [CC0 1.0](LICENSE): use and change
them freely.
