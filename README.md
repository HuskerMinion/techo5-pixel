# Pixel display for TECHO5

This add-on turns an Echo Show into a small LED matrix, like an AWTRIX or LaMetric clock. It shows the
time and weather, a few values from Home Assistant, what is playing, and messages you send to it.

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
| Clock | The time, the date and the weather |
| Information | The weather, then the values you send |
| Music | The station, title and artist, while something plays |

The weather is the device's own forecast. Music comes from the device's own radio, or from Home Assistant
if you send it.

![The information screen](docs/info-show5.png)

## Send a message

The quickest way is the **Message** text entity in Home Assistant. Write something in it and it shows on
the display. The display has to be open: on TECHO5 v1.6.86 this entity can't open it.

The action can. If the display was closed, it opens for the message and closes again after it. It also
takes an icon, a color or a flashing border. Replace `kitchen` with your device's name:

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
| `text` | The words. This one is required. |
| `icon` | One of the icons below |
| `color` | red, green, blue, yellow, orange, white, purple, pink, cyan or `#rrggbb` |
| `flash` | `true` for a flashing border |
| `seconds` | How long it shows, 1 to 600 |
| `repeat` | How many times it shows, up to 20 |

Long messages scroll. Allow about half a second per letter, or the end won't be seen. Up to 10 messages
can wait their turn.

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
light-bulb, door, lock, warning, info, heart, check, battery, washer, calendar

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

## Processor use and storage

A still screen draws once a second. Scrolling text and flashing borders draw 5 times a second. On a Show 5
that costs most of one of its four cores while the text moves.

The add-on itself writes no files. If a picture can't be drawn, it logs that once an hour at most. The rows and messages you send are kept in memory and are gone after a
restart. Only its settings are saved.

## Build

```sh
./build.sh
```

The files go in `bin/`. `techo5-pixel-arm` is for 32-bit devices and `techo5-pixel-arm64` is for 64-bit ones.

## License

MIT, see [LICENSE](LICENSE).
