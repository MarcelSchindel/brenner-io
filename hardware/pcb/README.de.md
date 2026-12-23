# Platine „EMS bus receiver“ (fertig bestückt bestellbar)

[English](README.md) · **Deutsch**

Fertige Alternative zur Lochrasterplatine: 62 × 38 mm, 2 Lagen, galvanisch getrennt, nur lesend.

![Bauteilseite](preview.png)

## Bestellen bei AISLER

1. `ems-bus-receiver.kicad_pcb` auf https://aisler.net hochladen.
2. „Amazing Assembly“ wählen, Menge 1. Bestückt wird nur die Oberseite, J1 und J2 sind bedrahtet (THT).
3. Die Teile werden über das Feld `MPN` erkannt. Mit `bom.csv` vergleichen: 20 verschiedene Teile, 31 Stück.
4. In der Vorschau kontrollieren: U1, U2, U3 (Pin 1) und die Kathoden von D2 bis D8.
   TP1 bis TP5 und die vier Bohrungen werden nicht bestückt.

## Anschluss

| Klemme/Stift | Wohin |
|---|---|
| J1 BUS (2 Schrauben) | Klemme BUS am MC110, Polung egal |
| J2 3V3 | 3V3 am Waveshare (nicht 3V3_EN) |
| J2 GND | GND |
| J2 IO16 | IO16 |

Die grüne LED zeigt die 3,3 V vom ESP32. Die Busseite versorgt sich aus dem Bus (rund 6 mA).
An der Firmware ändert sich nichts.

## Erster Test

Vor der Heizung: 9- bis 12-V-Netzteil oder Batterie an J1, 3V3 und GND vom Waveshare an J2, IO16 offen.
Gemessen wird auf der Busseite gegen GNDB, **nicht** gegen GND.

| Punkt | Soll |
|---|---|
| VBUS | etwa 0,5 V unter der Eingangsspannung |
| 3V3B | 3,2 bis 3,4 V |
| UREF | 0,5 bis 0,7 V |
| CMP | etwa 3,3 V |
| J2 IO16 gegen J2 GND | etwa 3,3 V |

## Stand

- KiCad-Regelprüfung ohne Fehler, keine offenen Verbindungen.
- Schaltung mit ngspice simuliert (`simulation.cir`): Testtelegramm bei 15/10 V ohne Bitfehler.
- Noch nicht gefertigt und nicht an einer Heizung getestet.
- Die Trennung (rund 3 mm) dient der Entkopplung von Kleinspannung. Sie ist kein Schutz gegen 230 V.

`generate.py` erzeugt die Platine neu (KiCad 7, Verdrahtung mit Freerouting über `routing.ses`).
