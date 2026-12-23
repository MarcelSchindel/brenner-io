# Einkaufsliste

[English](shopping-list.md) · **Deutsch**

Aufbau: Heizung (Servicebuchse) → EMS-Servicekabel → Interface-Board → 3 Kabel → Waveshare → LAN

## Elektronik

| Anzahl | Teil | Hinweis |
|---|---|---|
| 1 | [BBQKees EMS interface board V3.1](https://bbqkees-electronics.nl/product/ems-interface-board-v3-1/) | 34,95 € plus 6,75 € Versand mit DHL (Stand 12/2026). Nicht das Gateway |
| 1 | EMS-Servicekabel 3,5 mm von BBQKees | 50, 110 oder 150 cm. **Kein Audiokabel** |
| 1 | Waveshare ESP32-S3-ETH | Ausführung **ohne** verlötete Stiftleisten |
| 1 | USB-C-Netzteil 5 V, mindestens 1 A | Markengerät |
| 3 | Dupont-Kabel Buchse auf Buchse, 20 cm | |
| 1 | Netzwerkkabel ohne Schirm (UTP) | |

An das Waveshare müssen 5 Stifte gelötet werden (IO16 bis 3V3), siehe [Gehäuse](../hardware/enclosure/README.de.md). Liegt keine Stiftleiste bei, eine einreihige mit 2,54 mm Raster kaufen.

## Anschluss und Gehäuse

- [Gehäuse aus dem 3D-Drucker](../hardware/enclosure/README.de.md): rund 79 g PETG
- 10 Einschmelzgewinde (Messing) M3 × 5,7 mm, außen 4,6 mm, für 4-mm-Löcher
- 10 Linsenkopfschrauben ISO 7380 M3 × 8 mm
- 2 Schrauben 4 mm mit Dübeln für die Wand

Werkzeug: Innensechskant 2 mm, Lötkolben (am besten mit Spitze für M3-Einsätze), Multimeter.

Alternative zum Interface-Board: [Pegelwandler selbst löten](shopping-list-diy.de.md).
