# Einkaufsliste für den selbst gelöteten Pegelwandler (Alternative)

[English](shopping-list-diy.md) · **Deutsch**

Empfohlen ist das fertige Interface-Board, siehe [Einkaufsliste](shopping-list.de.md).

## Netzwerk und Strom

- Waveshare ESP32-S3-ETH
- USB-C-Netzteil 5 V, mindestens 1 A
- Netzwerkkabel ohne Schirm (UTP)

## Gehäuse

- Aufputzgehäuse, ca. 150 × 110 × 50 mm oder größer
- Kunststoffplatte 3 mm als Träger, Nylon-Abstandshalter M2 × 10 mm (8 Stück mit Schrauben)
- 3 Durchführungstüllen

## Anschluss an die Heizung

- Zweiadriges Kabel, z. B. J-Y(St)Y 2×2×0,6 oder Klingeldraht
- Zwillings-Aderendhülsen 0,5 mm², falls die BUS-Klemme schon vom RC300 belegt ist
- Schraubklemme 2-polig, Raster 5,08 mm

Kein normales Klinkenkabel für die Servicebuchse verwenden: Auf dem dritten Kontakt liegen 12 V.

## Pegelwandler (nur Empfang)

| Anzahl | Bauteil |
|---|---|
| 1 | LM393N, DIP-8, mit 8-poligem IC-Sockel |
| 4 | Diode BAT46 |
| 1 | Diode 1N4148 |
| 2 | Widerstand 10 kΩ |
| 2 | Widerstand 4,7 kΩ |
| 1 | Widerstand 360 Ω |
| 1 | Widerstand 47 kΩ |
| 1 | Widerstand 100 kΩ |
| 1 | Keramikkondensator 68 pF |
| 1 | Keramikkondensator 1 nF |
| 1 | Keramikkondensator 100 nF |
| 1 | Kondensator 10 µF, Keramik oder Elko ab 16 V |
| 1 | Lochrasterplatine 5 × 7 cm, 24 × 18 Löcher, einzelne Lötringe |
| 1 | Stiftleiste 1×3, 2,54 mm |
| 3 | Dupont-Kabel Buchse auf Buchse, 20 cm |
| 1 m | Verzinnter Schaltdraht 0,6 mm |

Werkzeug: Lötkolben, Lötzinn, Seitenschneider, Multimeter. Für den Test eine 9-V-Batterie.

Bauteilwerte nach dem Empfangsteil der 3,3-V-Schaltung aus https://github.com/slebs/gasheater (docs/lm393/schaltplan.md).
