# Pixel display for TECHO5

Turns the screen of an Echo Show into a small LED matrix, like an AWTRIX or LaMetric clock. It shows a
pixel clock with the weather, a few information rows, what is playing, and messages you send from Home
Assistant. It runs on the Echo Show 5 (1st and 2nd gen, a 64 by 32 matrix) and the Echo Show 8 (a 64 by
40 matrix). The Dots have no screen, so there is no Dot version.

Idea: udomichel ([#1129](https://github.com/HuskerMinion/techo5/issues/1129)).

## Install

Install **Pixel display** (`techo5-pixel`) from the add-on catalog on the device's setup page.

Open it from the **Add-ons** tab of the drawer, or turn on its Home Assistant switch. Swipe down from the
top or tap the × to go back to TECHO5's own screens. The add-on never holds the screen: it shows only
while you or an automation of yours brought it up, and it lets go when you leave.

## Screens

The display goes through its screens, each for the time in the settings.

- Clock: the time, the date and the weather from the device's own forecast.
- Information: the weather, then the rows you send (see below). Left out while there are no rows.
- Music: the station, title and artist. Left out unless something plays.

Music comes from this device's radio. To show something else, an automation sends it (see below).

A message from Home Assistant takes the whole display, then the screens carry on where they were. If the
display was closed, it opens for the message and closes again after it.

## Settings

| Setting | Default | Notes |
| --- | --- | --- |
| Seconds per screen | 10 | 3 to 120 |
| Seconds per message | 10 | 1 to 600, when a message gives no time |
| Clock | auto | auto follows the device, or 12 or 24 hours |
| Weather on the clock | on | |
| Information screen | on | |
| Music screen | on | |

## Home Assistant

Entities, named as TECHO5 names add-on entities:

- `switch.<device>_addon_techo5_pixel_display`: on brings the display up, off puts it away. It follows
  the screen, so it is also off when you leave the display by hand.
- `text.<device>_addon_techo5_pixel_quick_text`: write words and they show as a message.
- `button.<device>_addon_techo5_pixel_dismiss`: ends the message on the screen.
- `button.<device>_addon_techo5_pixel_info_clear`: empties the information rows.

For more, call the add-on's commands with `esphome.<device>_addon_command`. Send a message:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: message
  args: '{"text": "Front door", "icon": "bell", "color": "orange", "flash": true, "seconds": 8, "repeat": 2}'
```

| Command | Arguments |
| --- | --- |
| `message` | `text` (needed), `icon`, `color`, `flash`, `seconds`, `repeat` |
| `info` | `row` (1 to 6, needed), `text`, `icon`, `color`; empty `text` clears the row |
| `info_clear` | none |
| `music` | `source`, `title`, `artist`, `progress` (0 to 100), `playing` |
| `dismiss` | none |

A message shows for `seconds` (the setting if you give none), `repeat` times in a row (once if you give
none). Up to 10 wait their turn; an eleventh is refused and the action says so. `color` is a name (red,
green, blue, yellow, orange, white, purple, pink, cyan) or `#rrggbb`. `icon` is a built-in icon name;
an unknown name shows no icon. The Show 5 fits 4 information rows and the Show 8 fits 5, the weather row
first.

The add-on cannot read your Home Assistant entities on its own, since what it may read is fixed when it
is installed. So an automation sends the values, for example with a template:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: info
  args: >-
    {{ {"row": 1, "icon": "home", "text": states('sensor.living_room_temperature') ~ '°'} | tojson }}
```

Music from a media player works the same way with the `music` command. It counts as playing until you
send `playing: false`, or for 15 minutes without a new `music` call.

## Speed and flash writes

A still screen draws once a second, so the clock's colon blinks. While text scrolls or a border flashes
it draws 10 times a second, the most the device draws a page. A frame that looks the same as the last
is not sent.

The add-on writes nothing to the device's storage: no files, no logs per frame, no cache. Pictures live
in memory and go when it stops.

## Build

```sh
./build.sh
```

This makes `bin/techo5-pixel-arm` (every Show) and `bin/techo5-pixel-arm64`, with `addon.json` and
`SHA256SUMS`.

## License

MIT, see [LICENSE](LICENSE).
