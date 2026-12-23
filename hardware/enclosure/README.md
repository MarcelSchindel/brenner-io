# Brenner:IO – 3D-printed enclosure

**English** · [Deutsch](README.de.md)

For Waveshare ESP32-S3-ETH and BBQKees EMS interface board V3.1. Outside 91 × 86 × 38 mm, plus two tabs for screwing it to the wall.

![Preview](preview.png)

[Views and dimensions to print out (PDF)](views.en.pdf)

## Printing

For Bambu Studio, with all settings:

| File | Content | Filament |
|---|---|---|
| `1_lid_two_color.3mf` | lid with colored artwork | cream and orange |
| `2_base.3mf` | base | teal |
| `3_clamp_plates.3mf` | both clamp plates | any |

Everything in one file: `enclosure_complete.3mf` (filament 1 cream, 2 orange, 3 teal). Move the base to a second
plate in Bambu Studio, otherwise the printer changes color in every layer of the first 6 mm.

The artwork is flush with the lid and 0.6 mm deep, so the color only changes in the first three layers.

Single color without an AMS, with engraved lettering: `lid.stl` (top side on the print bed), `base.stl` and `clamp_plate_print_2x.stl` twice.

To look at in Blender or similar, not for printing: `enclosure_assembled.stl` shows the closed enclosure in millimeters (import into Blender with scale 0.001), `enclosure_assembled.glb` the same in color.

**PETG** (not PLA, it can get warm next to the boiler), 0.2 mm layers, 3 walls, 20 % infill,
no supports, around 79 g.

Also needed:

- 10 brass heat-set inserts **M3 × 5.7 mm**, outer diameter 4.6 mm, for 4 mm holes
- 10 button head screws ISO 7380 **M3 × 8 mm**

Other inserts only fit if they need a 4 mm hole and are no longer than 5.7 mm. Screws longer than 8 mm hit the bottom.

## Where the dimensions come from

- Outline, holes and pin rows: dimensional drawings of the manufacturers
- Network socket 16 × 12.8 mm (to about 0.5 mm): calculated from the product photo. The opening is 17.2 mm wide and reaches 14.7 mm above the board
- Jack socket, center 2.8 mm above the board (to about 0.3 mm): calculated from the image of the manufacturer's model. The hole is 11 mm wide

The grip of the jack plug could not be determined: it may be at most 10 mm thick, the USB plug at most 13 × 9 mm.

**Pin header on the Waveshare board:** only 5 pins (IO16, GND, IO17, IO21, 3V3), on the side of the network socket, pins facing up.
A long header does not fit there, the camera connector is in the way. The version with headers already soldered (`-M`) does not fit into the enclosure.

## Assembly

1. **Melt in the heat-set inserts** while there is no board in the enclosure yet: 4 into the corner posts, 4 into the supports, 2 into the bosses.
   Set the soldering iron to about 220 to 250 °C (follow the manufacturer's instructions), place the insert straight and let it sink in without pressure
   until it is flush. Best practice on a failed print first. The insert is hot afterwards, ventilate the room.
2. Interface board onto the supports with 4 screws, jack socket right in front of the round hole.
3. Slide the Waveshare board at an angle, end without the network socket first, under the two lips, then lower it.
   Fasten it next to the socket with 2 clamp plates, the long side pointing over the board. Tighten by hand only.
4. Plug in the three wires, see [Wiring](../../docs/wiring.md).
5. Close the lid with 4 screws. Plug in the jack from outside.

For the permanent connection to the BUS terminal, there is a pre-scored opening in front of the screw terminal (0.4 mm, push it through).
A cable tie on the anchor outside then holds the cable.

The enclosure belongs **next to** the boiler, not inside the control unit: it is not waterproof and offers no protection against 230 V.
It has never been printed. Have it checked by a professional before use.
