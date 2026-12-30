# Pixel display for TECHO5

This add-on turns an Echo Show into a panel of big, glowing LEDs, like a retro pixel clock. It shows the
time and weather, a few values from Home Assistant, what is playing, your own screens, corner dots,
and messages you send to it. It can also be your home screen, in place of the clock.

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

## Use it as the clock face

1. On the device, open Settings and find **Clock style**. It is also on the setup page and in Home Assistant.
2. Choose **Pixel Display (Add-on)**.

The display is now up all day, and you don't have to open it. It comes back by itself after a voice
answer, a timer or a notification. The picture moves by a pixel now and then so nothing burns in.

| When | What you see |
| --- | --- |
| At night | TECHO5's own night clock, if you use it. The display comes back in the morning. |
| Music on the device's own radio | The display stays up |
| Other music on the device | TECHO5's Now Playing. The display comes back after it. |
| You send a message | It shows on the face, then the clock comes back |

Brightness, dimming and screen off are the device's own, as with any clock. If you use **Swipe between
clock styles**, a sideways swipe changes the clock style, so tap the arrow to change screens. To go back,
choose another clock style.

## Screens

The display moves through its screens on its own. Tap the arrow at the right edge to go to the next one,
or swipe left and right. The arrow is hidden while text scrolls, and swiping still works then.

| Screen | What it shows |
| --- | --- |
| Clock | The time, the date and the weather. The seven dashes at the bottom show the days of the week, with today lit. Sunday is first unless you turn on **Week starts Monday** in the add-on's settings. The date is in the device's language. In Japanese it is only numbers, like 12/30. If you change the language, stop the add-on on the setup page and start it again. |
| Information | The weather, then the values you send |
| Music | The station, title and artist, while something plays |
| Custom screens | Up to 8 screens you push, in the order first sent |

The weather is the device's own forecast. The information screen shows a large weather icon in its first
tile, and the clock shows a small one. Music comes from the device's own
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
| `icon` | One of the icons below. Add `,large` or `,small` for its [size](#icon-size), like `washer,large`. |
| `color` | red, green, blue, yellow, orange, white, purple, pink, cyan or `#rrggbb`. Two with a comma, like `orange,blue`, make a gradient. |
| `effect` | `rainbow` or `blink` |
| `flash` | `true` for a flashing border |
| `seconds` | How long it shows, 1 to 600. Without it, a long message stays until it has scrolled through once. |
| `repeat` | How many times it shows, up to 20 |

Long messages scroll. If you set `seconds`, allow about a second per letter, or the end won't be seen. Up
to 10 messages can wait their turn.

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

Closing the display drops every message, pinned ones too. On the clock face, pinned messages are kept while
something else is on the screen. After a pinned message's first minute, long text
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
| `icon` | One of the icons below. Add `,large` or `,small` for its [size](#icon-size), like `washer,large`. |
| `color` | Text and bar color. Two with a comma make a gradient. |
| `effect` | `rainbow` or `blink` |
| `progress` | Optional bar near the bottom, 0 to 100 |
| `seconds` | How long this screen stays each turn, 3 to 120. Defaults to the setting, or longer if the text needs it to scroll through once. |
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

A long title scrolls through once before the display moves on. To keep the music on screen the whole time
it plays, set **Music screen** to **priority while playing**. Messages still show over it.

## Icons

See them all on the [icon page](https://huskerminion.github.io/techo5-pixel/icons.html). Each icon has a
button that copies its name.

| Kind | Names |
| --- | --- |
| Weather | sun, cloud, partly-cloudy, rain, snow, storm, fog, moon, wind, sunrise, sunset, umbrella, thermometer |
| House | home, door, window, blinds, garage, lock, key, doorbell, camera, light-bulb, bed, shower, toilet, plug, solar, battery, charging, wifi, fan, leak, fire, drop, air-conditioner, radiator, heat-pump, power-meter, inverter |
| Appliances | washer, dryer, dishwasher, oven, microwave, fridge, coffee, tv, robot-vacuum, robot-mower |
| People and pets | person, people, baby, dog, cat, heart |
| Getting around | car, bus, bike, train, plane |
| Day to day | bell, clock, alarm, timer, calendar, mail, phone, package, shopping, trash, medicine, book, music-note, gift, cake, plant, tree |
| Computers | server, processor, memory, disk, laptop, upload, download, no-internet |
| Sound and games | radio, speaker, headphones, microphone, game-controller |
| Money and numbers | dollar, euro, chart, price-up, price-down, followers, like |
| Brands | youtube, instagram, twitch, discord, github, docker, bitcoin, ethereum, cardano |
| Signs | warning, info, check, cross, question, up, down |

Some other words work too, like `refrigerator`, `bicycle`, `airplane`, `pill`, `birthday`, `ac`, `cpu` and
`btc`. Brand names and logos belong to their owners.

Rain, snow, storm, wind, sun, bell, washer, heart, music-note, charging, warning, partly-cloudy, fog,
moon, phone, timer, fire, leak, fan, robot-vacuum, dishwasher, dryer, coffee, shower, doorbell, cake,
alarm, air-conditioner, radiator, heat-pump, robot-mower, inverter and server animate once per second.

### Icon size

Icons come in two sizes, with the same names: small is 8 by 8 LEDs and large is 16 by 16. Messages, pinned
messages and custom screens use small ones. To use large ones, set **Icon size** to **large (16x16)** on the
setup page.

To choose for one message only, write the size after the icon's name. This wins over the setting:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: message
  args: '{"text": "Washer done", "icon": "washer,large"}'
```

Beside a large icon there is room for about 6 letters before the text scrolls. Beside a small one it is 8.

| Where | Size |
| --- | --- |
| Messages, pinned messages, custom screens | Your choice |
| Top row of the information screen, music screen | Always large |
| Weather on the clock, small tiles of the information screen | Always small |

### Make your own icons

You can draw an icon, or load a picture of your own.

1. Open the [icon maker](https://huskerminion.github.io/techo5-pixel/icon-maker.html) in your browser.
2. Choose small or large. Then draw the icon, or load a PNG or a GIF. A small icon can have up to 8 pictures
   and a large one up to 3, shown one second each.
3. Give it a name, and copy the action it writes.
4. In Home Assistant, open **Developer Tools**, then **Actions**. Paste it in YAML mode and press **Perform action**.

The Show keeps the icon, so once is enough. Use its name in `icon` like any other:

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: message
  args: '{"text": "Pizza is here", "icon": "pizza"}'
```

| Good to know | |
| --- | --- |
| How many | Up to 32 on each Show, both sizes together, in up to 16 colors each |
| A small one of yours where a large one is asked for | It is doubled |
| A large one of yours in a message or a screen | It always shows large, whatever **Icon size** says |
| A large one of yours on the clock or a small tile | There is no room for it. You get the small built-in icon of that name, or no icon. |
| Change one | Send it again with the same name |
| Delete one | Send `icon` with its `name` and no `picture` |
| Replace a built-in icon | Use its name. Delete yours to get the built-in one back. |
| More than one Show | Send it to each |

Only load pictures you made or may use.

You can also write one by hand. `picture` is the colors, a `|`, then 64 pixels, row by row. A dot is off,
and spaces are skipped. A large icon has 256 pixels, 16 rows of 16. Add another `|` and as many pixels again
for each further picture. All of it can be up to 1024 characters.

```yaml
action: esphome.kitchen_addon_command
data:
  addon: techo5-pixel
  command: icon
  args: '{"name": "my-heart", "picture": "r=ff3040|.rr..rr. rrrrrrrr rrrrrrrr rrrrrrrr .rrrrrr. ..rrrr.. ...rr... ........"}'
```

## Settings

These are on the add-on's card on the setup page.

| Setting | Default |
| --- | --- |
| Seconds per screen | 10 |
| Seconds per message | 10 |
| Clock | auto, which follows the device |
| Week starts Monday | off (Sunday first). This is separate from the device's calendar setting. |
| Weather on the clock | on (this also controls the weather on the information screen) |
| Information screen | on |
| Music screen | in the rotation. It can also be off, or priority while playing. |
| Pixel shape | round. It can also be square. |
| Icon size | small (8x8). It can also be large (16x16). |

## Home Assistant entities

| Entity | What it does |
| --- | --- |
| `switch.<device>_pixel_display_display` | Opens and closes the display |
| `text.<device>_pixel_display_message` | Shows what you write as a message |
| `button.<device>_pixel_display_dismiss` | Ends the message on the screen |
| `button.<device>_pixel_display_info_clear` | Clears the rows you sent |
| `button.<device>_pixel_display_screen_clear` | Removes all custom screens |

## Processor use and storage

A still screen is checked once a second, and a picture is only sent when something changed. Scrolling text
moves one LED at a time, 10 times a second. Each piece of the text is sent once and then only moved, so
scrolling needs little work from the add-on. A flashing border changes 5 times a second between two
pictures. After its first minute, a pinned message mostly rests and its border flashes once a second.

To save work, icons stand still while text scrolls, while a border flashes, and on the clock face. On a
Show 8, a flashing border stays lit while the text scrolls.

Only its settings and your own icons are saved. The icons are one small file, written when you change one.
If something sends new icons all day, the file is written about once an hour. The rows, custom screens,
indicators and messages you send are kept in memory and are gone after a restart. If a picture can't be
drawn, the add-on logs that once an hour at most.

## Build

```sh
./build.sh
```

After a change to the icons, write the icon page again with `go generate ./render/cmd/gallery`.

The files go in `bin/`. `techo5-pixel-arm` is for 32-bit devices and `techo5-pixel-arm64` is for 64-bit ones.

## License

MIT, see [LICENSE](LICENSE).
