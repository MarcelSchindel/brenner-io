# Shopping list

**English** · [Deutsch](shopping-list.de.md)

Setup: boiler (service socket) → EMS service cable → interface board → 3 wires → Waveshare → LAN

## Electronics

| Qty | Part | Note |
|---|---|---|
| 1 | [BBQKees EMS interface board V3.1](https://bbqkees-electronics.nl/product/ems-interface-board-v3-1/) | €34.95 plus €6.75 shipping to Germany with DHL (as of 12/2026). Not the gateway |
| 1 | EMS service cable 3.5 mm from BBQKees | 50, 110 or 150 cm. **Not an audio cable** |
| 1 | Waveshare ESP32-S3-ETH | version **without** soldered pin headers |
| 1 | USB-C power supply 5 V, at least 1 A | from a reputable brand |
| 3 | Dupont wires female to female, 20 cm | |
| 1 | Unshielded network cable (UTP) | |

5 pins have to be soldered to the Waveshare board (IO16 to 3V3), see [enclosure](../hardware/enclosure/README.md). If no pin header is included, buy a single-row one with 2.54 mm pitch.

## Mounting and enclosure

- [3D-printed enclosure](../hardware/enclosure/README.md): around 79 g of PETG
- 10 brass heat-set inserts M3 × 5.7 mm, outer diameter 4.6 mm, for 4 mm holes
- 10 button head screws ISO 7380 M3 × 8 mm
- 2 screws 4 mm with wall plugs

Tools: 2 mm hex key, soldering iron (ideally with a tip for M3 inserts), multimeter.

Alternative to the interface board: [solder your own level shifter](shopping-list-diy.md).
