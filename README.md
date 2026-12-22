# Pixel display for TECHO5

This add-on turns an Echo Show into a small LED matrix, like an AWTRIX or LaMetric clock. It shows the
time and weather, a few values from Home Assistant, what is playing, your own screens, corner dots,
and messages you send to it.

![The clock screen](docs/clock-show5.png)

It runs on the Echo Show 5 as 64 by 32 LEDs, and on the Echo Show 8 as 64 by 40. The Echo Dots have no
screen, and the Skylight's is too large, so they can't use it.

The idea came from udomichel in [#1129](https://github.com/HuskerMinion/techo5/issues/1129).

## Install

You need TECHO5 v1.6.86 or newer.

1. Open the device's setup page and go to the add-on catalog.
2. Install **Pixel display**.
3. On the device, open the drawer, tap **Add-ons**, then tap **Pixel display**.

Swipe down from the top or tap the × to go back to TECHO5.

## Screens

The display moves through its screens on its own. Tap the arrow at the right edge to go to the next one,
or swipe left and right.

| Screen | What it shows |
| --- | --- |
| Clock | The time, the date and the weather. The seven dashes at the bottom are the days of the week, Sunday to Saturday, with today lit. |
| Information | The weather, then the values you send |
| Music | The station, title and artist, while something plays |
| Custom screens | Up to 8 screens you push, in the order first sent |

The weather is the device's own forecast. The information screen shows animated 16 by 16 weather art in
its large first tile, and the clock shows the animated 8 by 8 icon. Music comes from the device's own
radio, or from Home Assistant if you send it.

![The information screen](docs/info-show5.png)

## Send a message

The quickest way is the **Message** text entity in Home Assistant. Write something in it and it shows on
the display. The display has to be open: on TECHO5 v1.6.86 this entity can't open it.

The action can. If the display was closed, it opens for the message and closes again after it. It also
takes an icon, a color, an effect or a flashing border. Replace `kitchen` with your
device's name:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: message
  args: '{"text": "Washer done", "icon": "washer", "color": "orange", "flash": true}'
```

![A message](docs/message-show5.png)

| Argument | What it does |
| --- | --- |
| `text` | The words, up to 200 characters. This one is required. |
| `name` | Optional name, up to 32 characters. Replaces a showing or waiting message with the same name. |
| `icon` | One of the icons below |
| `color` | red, green, blue, yellow, orange, white, purple, pink, cyan or `#rrggbb`. Two with a comma, like `orange,blue`, make a gradient. |
| `effect` | `rainbow` or `blink` |
| `flash` | `true` for a flashing border |
| `seconds` | How long it shows, 1 to 600 |
| `repeat` | How many times it shows, up to 20 |

Long messages scroll. Allow about half a second per letter, or the end won't be seen. Up to 10 messages
can wait their turn.

## Keep a message until you dismiss it

Use `pin` instead of `message`. It stays until you dismiss it, and messages sent after it wait.

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: pin
  args: '{"name": "door", "text": "Garage open", "icon": "warning", "color": "red"}'
```

It takes `text`, `name`, `icon`, `color`, `effect` and `flash`, as a message does. It also takes `progress`,
0 to 100, which draws a bar near the bottom.

To change it, send it again with the same `name`. To end it, use the **Dismiss** button, or send `dismiss`
with its `name`:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: dismiss
  args: '{"name": "door"}'
```

Closing the display drops every message, pinned ones too. After a pinned message's first minute, long text
mostly rests and scrolls through now and then.

## Add a custom screen

You can push up to 8 screens into the rotation. They appear after Clock, Information and Music in the
order first sent.

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: screen
  args: '{"name": "ev", "icon": "charging", "text": "72%", "color": "green", "progress": 72, "seconds": 8, "minutes": 60}'
```

| Argument | What it does |
| --- | --- |
| `name` | Required name, up to 32 characters. Compared trimmed and case-insensitively. |
| `text` | The words, up to 200 characters. Send empty text to remove the screen. |
| `icon` | One of the icons below |
| `color` | Text and bar color. Two with a comma make a gradient. |
| `effect` | `rainbow` or `blink` |
| `progress` | Optional bar near the bottom, 0 to 100 |
| `seconds` | How long this screen stays each turn, 3 to 120 (defaults to the setting) |
| `minutes` | Removed if not updated for this long, 1 to 1440 (default 0, stays until removed or restart) |

Sending the same name again updates it in place and keeps its spot in the rotation. If it is on screen
now and the text is unchanged, its time and scroll keep going. Send `screen_clear` with no arguments to
remove all custom screens.

## Corner indicators

Corner indicators are 2 by 2 LED dots drawn over every rotating screen and over messages. There are
three corners: `1` is top left, `2` is top right and `3` is bottom right.

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: indicator
  args: '{"corner": 1, "color": "red", "blink": true}'
```

Send an empty `color` or `"off"` to turn a corner off. Indicators stay off the Next arrow and the
clock digits on both screen sizes. They are kept in memory only.

## Show a value from Home Assistant

The add-on can't read your entities, so an automation sends the values. This one puts a temperature on the
information screen:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: info
  args: >-
    {{ {"row": 1, "icon": "home", "text": states('sensor.living_room_temperature') | float(0) | round(0) | int ~ '°'} | tojson }}
```

`row` is 1 to 6. `color` works here too. Send an empty `text` to clear a row.

Keep the text short. A small tile fits about 5 letters, or 3 beside an icon, and the rest is cut off.
The weather takes two places when it is on. That leaves room for 2 of your rows on a Show 5 and 3 on a
Show 8. Turn the weather off to fit 4 or 5.

## Show music from Home Assistant

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: music
  args: '{"playing": true, "source": "Plex", "title": "No Surprises", "artist": "Radiohead", "progress": 35}'
```

`playing` is required. `progress` is 0 to 100. Send `{"playing": false}` when the music stops. Without a new
call, the music screen goes away after 15 minutes.

![The music screen](docs/music-show5.png)

## Icons

sun, cloud, partly-cloudy, rain, snow, storm, fog, moon, wind, thermometer, drop, bell, music-note, home,
light-bulb, door, lock, warning, info, heart, check, battery, charging, washer, calendar, mail, phone,
timer, car, trash, plant, fire, leak, fan, tv, robot-vacuum, package

Rain, snow, storm, wind, sun, bell, washer, heart, music-note, charging, warning, partly-cloudy, fog,
moon, phone, timer, fire, leak, fan and robot-vacuum animate once per second. The weather icons also
have animated 16 by 16 versions for the information screen.

## Settings

These are on the add-on's card on the setup page.

| Setting | Default |
| --- | --- |
| Seconds per screen | 10 |
| Seconds per message | 10 |
| Clock | auto, which follows the device |
| Weather on the clock | on (this also controls the weather on the information screen) |
| Information screen | on |
| Music screen | on |

## Home Assistant entities

| Entity | What it does |
| --- | --- |
| `switch.<device>_pixel_display_display` | Opens and closes the display |
| `text.<device>_pixel_display_message` | Shows what you write as a message |
| `button.<device>_pixel_display_dismiss` | Ends the message on the screen |
| `button.<device>_pixel_display_info_clear` | Clears the rows you sent |
| `button.<device>_pixel_display_screen_clear` | Removes all custom screens |

## Processor use and storage

A still screen draws once a second. Animated icons, blinking text and blinking corner dots all change
once a second, so they ride on that same draw rate. Only scrolling text and flashing message borders
draw 5 times a second. On a Show 5 that costs most of one of its four cores while text moves or a border
flashes. After its first minute, a pinned message mostly rests and its border flashes once a second.

The add-on itself writes no files. If a picture can't be drawn, it logs that once an hour at most. The
rows, custom screens, indicators and messages you send are kept in memory and are gone after a restart.
Only its settings are saved.

## Build

```sh
./build.sh
```

The files go in `bin/`. `techo5-pixel-arm` is for 32-bit devices and `techo5-pixel-arm64` is for 64-bit ones.

## License

MIT, see [LICENSE](LICENSE).
