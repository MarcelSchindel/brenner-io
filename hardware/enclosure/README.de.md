# Brenner:IO – Gehäuse zum 3D-Drucken

[English](README.md) · **Deutsch**

Für Waveshare ESP32-S3-ETH und BBQKees EMS interface board V3.1. Außen 91 × 86 × 38 mm, dazu zwei Laschen zum Anschrauben.

![Vorschau](preview.png)

[Ansichten und Maße zum Ausdrucken (PDF)](views.de.pdf)

## Drucken

Für Bambu Studio, mit allen Einstellungen:

| Datei | Inhalt | Filament |
|---|---|---|
| `1_lid_two_color.3mf` | Deckel mit farbigem Motiv | Creme und Orange |
| `2_base.3mf` | Unterteil | Petrol |
| `3_clamp_plates.3mf` | beide Klemmplatten | beliebig |

Alles in einer Datei: `enclosure_complete.3mf` (Filament 1 Creme, 2 Orange, 3 Petrol). In Bambu Studio das Unterteil auf eine zweite
Platte schieben, sonst wechselt der Drucker auf den ersten 6 mm in jeder Schicht die Farbe.

Das Motiv liegt bündig im Deckel und ist 0,6 mm tief, die Farbe wechselt also nur in den ersten drei Schichten.

Einfarbig ohne AMS, mit eingravierter Schrift: `lid.stl` (Oberseite auf dem Druckbett), `base.stl` und zweimal `clamp_plate_print_2x.stl`.

Zum Anschauen in Blender oder ähnlichem, nicht zum Drucken: `enclosure_assembled.stl` zeigt das geschlossene Gehäuse in Millimetern (in Blender mit Scale 0.001 importieren), `enclosure_assembled.glb` dasselbe in Farbe.

**PETG** (kein PLA, neben der Heizung kann es warm werden), 0,2 mm Schicht, 3 Wände, 20 % Füllung,
keine Stützen, rund 79 g.

Dazu kaufen:

- 10 Einschmelzgewinde (Messing) **M3 × 5,7 mm**, außen 4,6 mm, für 4-mm-Löcher
- 10 Linsenkopfschrauben ISO 7380 **M3 × 8 mm**

Andere Einsätze passen nur, wenn sie ein 4-mm-Loch brauchen und höchstens 5,7 mm lang sind. Längere Schrauben als 8 mm stoßen unten an.

## Woher die Maße stammen

- Umriss, Löcher und Stiftreihen: Maßzeichnungen der Hersteller
- Netzwerkbuchse 16 × 12,8 mm (auf etwa 0,5 mm genau): aus dem Produktfoto berechnet. Die Öffnung ist 17,2 mm breit und reicht 14,7 mm über die Platine
- Klinkenbuchse, Mitte 2,8 mm über der Platine (auf etwa 0,3 mm genau): aus dem Bild des Herstellermodells berechnet. Das Loch ist 11 mm groß

Nicht zu ermitteln war der Griff des Klinkensteckers: Er darf höchstens 10 mm dick sein, der USB-Stecker höchstens 13 × 9 mm.

**Stiftleiste am Waveshare:** nur 5 Stifte (IO16, GND, IO17, IO21, 3V3), auf der Seite der Netzwerkbuchse, Stifte nach oben.
Eine lange Leiste passt dort nicht, der Kamerastecker ist im Weg. Die Ausführung mit fertig verlöteten Leisten (`-M`) passt nicht ins Gehäuse.

## Zusammenbau

1. **Gewindeeinsätze einschmelzen**, solange noch keine Platine im Gehäuse ist: 4 in die Ecksäulen, 4 in die Stützen, 2 in die Dome.
   Lötkolben auf etwa 220 bis 250 °C (Angabe des Herstellers beachten), Einsatz gerade aufsetzen und ohne Druck einsinken lassen,
   bis er bündig sitzt. Am besten erst an einem Fehldruck üben. Der Einsatz ist danach heiß, Raum lüften.
2. Interface-Board mit 4 Schrauben auf die Stützen, Klinkenbuchse genau vor dem runden Loch.
3. Waveshare schräg mit dem Ende ohne Netzwerkbuchse unter die beiden Lippen schieben, dann ablegen.
   Neben der Buchse mit 2 Klemmplatten festschrauben, die lange Seite zeigt über die Platine. Nur handfest anziehen.
4. Die drei Kabel stecken, siehe [Aufbau und Anschluss](../../docs/wiring.de.md).
5. Deckel mit 4 Schrauben schließen. Klinke von außen einstecken.

Für den festen Anschluss an die Klemme BUS ist vor der Schraubklemme eine Öffnung vorgeritzt (0,4 mm, durchstoßen).
Das Kabel hält dann ein Kabelbinder auf dem Bock außen.

Das Gehäuse gehört **neben** die Heizung, nicht ins Regelgerät: Es ist nicht wasserdicht und kein Schutz gegen 230 V.
Es wurde noch nie gedruckt. Vor dem Einsatz von einer Fachkraft prüfen lassen.
