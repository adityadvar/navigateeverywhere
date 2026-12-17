# NavigateEverywhere

**Keep your hands on the keyboard, even when the next step is a click.** A menu bar app for macOS with keyboard hints, Safari tab controls and a numbered Safari window picker.

[Download for Apple silicon](https://github.com/adityadvar/navigateeverywhere/releases/latest/download/NavigateEverywhere-arm64.zip) · [Install](#install) · [Raycast setup](#raycast-setup) · [Shortcut guide](#shortcut-guide)

![Illustrated demo. Open Safari with Caps Lock and B, show hints, type E then S to copy a link, then switch to Slack.](assets/demo.gif)

*Illustrated example with sample content. The labels on your Mac depend on the controls visible when you press the shortcut.*

## Why I built this

I could jump to Safari in one keystroke. Then I’d take my hand off the keyboard, find the pointer, aim at a tiny **Copy link** button, click it, and come back to the keyboard to paste. The shortcut got me to the right app. I wanted it to take me the rest of the way.

Raycast handles the apps I use every day. NavigateEverywhere gives the buttons inside them short, temporary names. You learn one layout and read the letters off the screen, even in an app you’ve never used before.

**Try the loop in the GIF.** From Slack, use **Caps Lock + B** to bring Safari forward. Press **Caps Lock + Tab**, release both keys, and look for **Copy link**. If its badge says **ES**, type **e** then **s**. Press **Caps Lock + S** to return to Slack and **⌘ V** to paste. The letters B and S are Raycast bindings you set up below.

The payoff comes from repetition. If a shortcut saves two seconds on a task you do 60 times a day, that adds up to **10 minutes a week per person**, or **100 minutes across ten people** over five workdays. That’s an example, not a benchmark. Time five repetitions of your own routine each way and keep the shortcuts that actually help.

## Install

1. On an **Apple silicon Mac running macOS 14 or later**, download the ZIP and its SHA-256 file from [Releases](https://github.com/adityadvar/navigateeverywhere/releases/latest). To check the download, run the following in the folder containing both files.

   ```sh
   shasum -a 256 -c NavigateEverywhere-arm64.zip.sha256
   ```

2. Unzip and move **NavigateEverywhere.app** to Applications. Quit any existing Neru or NavigateEverywhere instance first. They share a local control socket.
3. Open the app. This build is **ad-hoc signed and unnotarized**. If macOS blocks it, review [Apple’s guidance](https://support.apple.com/en-us/102445) and your team’s software policy. You can also [build from source](#build-from-source).
4. In **System Settings → Privacy & Security → Accessibility**, enable NavigateEverywhere. If missing, drag the installed app into the list. Return to the startup dialog and choose **Granted, Start Neru**. Some dialogs and the menu bar still use the upstream Neru name.
5. Try **Control + Option + Command + Tab** in Finder. Release the keys, look for a label, then press **Esc** to cancel. You can do this before installing Raycast.

The ZIP includes both Safari helpers and the shortcut profile. You can delete the ZIP after installation. To launch automatically, add the app to your Mac’s Login Items.

## Raycast setup

1. Install [Raycast](https://www.raycast.com/) and open **Settings → Keyboard → Hyper Key**. Choose **Caps Lock**. My setup has **Include Shift** on, so holding Caps Lock sends ⌃⌥⇧⌘. NavigateEverywhere also supports the three-modifier version with Shift off.
2. Open **Settings → Shortcuts → Applications**. Find Safari, click **Add Hotkey**, and press **Caps Lock + B**. Repeat for Slack with **Caps Lock + S**. These are enough to try the demo.
3. Add any of the other launchers you want. Leave **Tab**, **Esc** and the **number row** free on Hyper so NavigateEverywhere can handle them. Raycast stays separate and your existing settings are preserved.

| Hold Caps Lock and press | Raycast opens or focuses | Memory aid |
| --- | --- | --- |
| B | Safari | Browser |
| S | Slack | Slack |
| M | Superhuman | Mail |
| G | Granola | Meeting notes |
| C | Claude Duet | Claude |
| Q | T3 Code (Beta) | Code workspace |
| T | Terminal | Terminal |
| W | WhatsApp | WhatsApp |
| Z | Telegram | Messaging |

These are my app bindings. Substitute your own apps as needed. I also use **Secure Input Compatibility** in Raycast. In secure fields, Raycast can handle its own shortcuts while other apps’ Hyper shortcuts may be unavailable. See the [Hyper Key guide](https://manual.raycast.com/hyper-key).

## Shortcut guide

**Hold Caps Lock for the shortcut, then release it before typing a label or window number.** The plus sign means press together. The arrow means do the next step separately.

| Keys | Where | Result |
| --- | --- | --- |
| Caps Lock + Tab | Any app | Show labels on clickable controls |
| Caps Lock + Esc → 1–9 | Any app | Pick a Safari window by its active tab title |
| ← / → | Safari window picker | Page through more than nine windows |
| Caps Lock + 1–7 | Safari | Select a tab by position |
| Caps Lock + 8 / 9 | Safari | Previous / next tab, wrapping at the ends |
| Caps Lock + 0 | Safari | Close the current tab, keeping the last tab open |
| J / K | Hints or scroll mode | Scroll down / up |
| Backspace | Hints | Undo a letter |
| Esc | Hints, scroll mode or picker | Cancel |

### Learn the first letter once

The first letter maps to a third of the display in each direction. Look at the three leftmost letter keys on each QWERTY row.

```text
┌─────┬─────┬─────┐
│  Q  │  W  │  E  │
├─────┼─────┼─────┤
│  A  │  S  │  D  │
├─────┼─────┼─────┤
│  Z  │  X  │  C  │
└─────┴─────┴─────┘
```

For a button in the top right, type **E** even if that area looks empty. A wider Accessibility scan can reveal additional controls while keeping the original labels valid. Type the remaining letters in lowercase. The final key clicks immediately. There’s no Enter key or timer. A digit can appear in crowded regions.

Some apps expose few controls to macOS. If a scan finds nothing in a region, the overview stays available. If the page changes, cancel and reopen hints. Scrolling hides the old labels to avoid clicking stale positions.

## Permissions and troubleshooting

- **Accessibility** lets the app read controls, handle shortcuts and click or scroll. The included profile uses the Accessibility tree without screen recording. The Safari picker reads titles locally.
- **Automation** lets the Safari tools control Safari. If prompted, approve Safari access for the app you installed. Check Privacy & Security → Automation if the picker has no access.
- **No hints after updating?** Quit the app, remove its old Accessibility entry, add the installed copy again, then reopen it. Ad-hoc signatures change between builds.
- **Shortcut conflict?** Try the direct modifier shortcut above, then check the Raycast bindings. The B and S launchers are optional and must be assigned manually.
- **Diagnostics** are available with `/Applications/NavigateEverywhere.app/Contents/MacOS/neru doctor`. To uninstall, quit from the menu bar, remove the app and revoke its permissions.

## Build from source

Install Xcode Command Line Tools and Go 1.27.5 on macOS. From the repository root run

```sh
./build.sh
open build/NavigateEverywhere.app
```

Edit [the bundled profile](config/navigate.toml) before rebuilding. The app resolves its resources relative to its executable. Run `./package.sh` to build a ZIP and checksum for the current architecture and validate a relocated copy. The published binary targets Apple silicon.

```sh
(cd neru && go test ./internal/domain/hint ./internal/app/modes)
(cd neru && go test ./internal/app -run Spatial)
build/NavigateEverywhere.app/Contents/MacOS/SafariSwitcher --test
```

The [demo generator](tools/demo.py) uses Python 3 and Pillow on macOS.

## Credits

Built on [Neru](https://github.com/y3owk1n/neru/tree/a8d3926b1c44e3b965b7c45b7c809809b3c13dbc). The [vendored source](neru/) includes local changes for spatial labels, region discovery, badge placement and portable configuration. See the [Neru MIT license](neru/LICENSE) and [third-party notices](THIRD_PARTY_NOTICES.txt). Raycast is optional and distributed separately.
