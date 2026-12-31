# Changelog

## 0.6.0

- The clock's date is in your device's language, like `MI 30. DEZ` in German. In Japanese it's only numbers,
  like 12/30.
- If you change the device's language, stop the add-on on the setup page and start it again. The date changes
  after that.
- New setting **Week starts Monday**: the seven dashes under the clock start with Monday instead of Sunday.
  It's off until you turn it on. Thanks to jardous for adding it.

## 0.5.0

- 35 new icons: heating and cooling, computers, sound and games, money, and nine brands such as YouTube and
  Bitcoin. Some other words for them work too, like `ac`, `cpu` and `btc`.
- Large icons, 16 by 16. Set **Icon size** to **large (16x16)** for your messages, pinned messages and screens,
  or write `washer,large` to get one just once. Small is still the default.
- The music screen and the top row of the information screen always use the large icon.
- Your own icons can be 16 by 16 too, with up to 3 pictures. The icon maker page has a switch for it. The icons
  you already sent keep working.
- The weather icon was missing on partly cloudy nights. It shows a cloud now.
- A new page shows every built-in icon in both sizes, moving, with a button that copies its name.

## 0.4.0

- Your own icons. Draw an 8 by 8 icon or load a picture on the new icon maker page, and send it to the Show
  from Home Assistant. It can have up to 8 pictures, and the Show keeps it after a restart.
- An icon's name can have spaces: `light bulb` is the same as `light-bulb`.

## 0.3.0

- Scrolling text is smooth. It moves one LED at a time, and far less is sent to the device.
- A long title, message or screen of yours stays until it has scrolled through once. If you set `seconds`,
  that time still counts.
- The arrow is hidden while text scrolls, because a tap could get lost then. Swiping still works.
- The display can be your clock face. Set **Clock style** to **Pixel Display (Add-on)**. This needs
  a new permission, so the display can be chosen as the home screen.
- **Music screen** is now a choice: off, in the rotation, or priority while playing. If you had it turned
  off, please turn it off again. The old setting can't be carried over.
- New setting **Pixel shape**: round or square.
- 42 new icons for the home, people, pets, travel and more. Some other words for icons work too.
- Icons stand still while text scrolls or a border flashes.
