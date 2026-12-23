# Welche Kessel funktionieren mit Brenner:IO?

[English](compatibility.md) · **Deutsch**

Entscheidend ist nicht der Kessel, sondern sein **Regelgerät**. Brenner:IO versteht den EMS-2.0-Bus der Bosch-Gruppe (Buderus, Bosch, Junkers), auch EMS plus genannt.

**Schnelltest:** Schau auf das Regelgerät am Kessel. Steht dort **MC110**, **IMC110** oder **MC100**, sollte es klappen.

> [!NOTE]
> Stand Dezember 2026 ist Brenner:IO **noch an keiner echten Heizung bestätigt**. Entwickelt wurde es für die erste Zeile der Tabelle, anhand aufgezeichneter Telegramme einer GB125 mit MC110.
> „Sollte gehen“ heißt: gleicher Bus, gleiche Generation Regelgerät, aber noch von niemandem ausprobiert.

## Übersicht

| | Ölkessel | Regelgerät | Anmerkung |
|---|---|---|---|
| 🎯 | Buderus Logano plus **GB125** | MC110 | die Referenz, erster Test steht aus |
| 🟢 | Buderus Logano plus **KB195i** (15, 19, 25 kW) | IMC110 | |
| 🟢 | Buderus Logano plus **SB105**, SB105 T | MC110 | |
| 🟢 | Buderus Logano plus **GB145** (15, 21 kW) | MC100 | erster Kessel mit diesem Bus |
| 🟢 | Buderus **G105, G115, G124, G125, G134, S115, S125** | nachgerüstetes **MC110** | nur mit dem Umrüstset von Buderus |
| 🟢 | Bosch / Junkers **Olio Condens 7000 F** (OC7000F), früher Suprapur Compact | EMS 2 | Schwestermodell der GB125, Regelgerät nicht geprüft |
| 🟢 | Bosch / Junkers **Olio Condens 8000 F, 8000i F, 8800i F**, früher Suprapur | EMS 2 | Schwestermodelle von SB105 und KB195i, Regelgerät nicht geprüft |
| ❓ | Buderus Logano plus **KB195i.2** | IMC120 | neueres Regelgerät, Telegramme unbekannt |
| 🟠 | Buderus **GB125, G125, G144, GB225, G225, G135, GB135** und andere | **MC10**, MC40 | noch nicht, siehe unten |
| ❌ | Buderus mit **Logamatic 2000 oder 4000** (2107, 4211, 4121 …) | | kein EMS-Bus |
| ❌ | **Viessmann, Vaillant, Wolf, Weishaupt, Brötje** und andere Marken | | andere Schnittstellen |

🎯 dafür gebaut · 🟢 sollte gehen · ❓ unklar · 🟠 noch nicht unterstützt · ❌ geht nicht

## MC10 und MC40: noch nicht

Auch diese älteren Regelgeräte haben einen EMS-Bus, die Hardware würde passen. Sie sprechen aber **EMS 1.0** und schicken Temperaturen und Brennerzustand in anderen Telegrammen, als Brenner:IO sie bisher auswertet.
Das Gerät wäre also verbunden, zeigte aber kaum Werte. Das ließe sich nachrüsten, zum Testen bräuchte es jemanden mit so einem Kessel.

Denselben Kessel gibt es teils mit beiden Regelgeräten. Eine GB125 mit MC110 passt, eine GB125 mit MC10 noch nicht.

## Worauf du sonst achten solltest

- **Servicebuchse:** Zum Einstecken braucht es die 3,5-mm-Buchse vorne am Regelgerät. Fehlt sie, kann eine Elektrofachkraft den Bus an der Klemme BUS anschließen, siehe [Aufbau und Anschluss](wiring.de.md).
- **Zweistufiger oder modulierender Brenner:** Die Ölschätzung rechnet Laufzeit mal einen festen Durchsatz. Ändert der Brenner seine Leistung, wird sie ungenauer. Alle anderen Werte betrifft das nicht.
- **Nicht jeder Wert an jedem Kessel:** Was das Regelgerät nicht schickt, bleibt leer, zum Beispiel Abgastemperatur oder Zirkulationspumpe.
- **Gaskessel** mit demselben Bus liefern womöglich auch Werte, Brenner:IO ist aber für Öl gemacht.

## Schon ausprobiert?

Bitte [ein Issue öffnen](https://github.com/MarcelSchindel/brenner-io/issues/new) mit Kessel, Regelgerät, Bedieneinheit (z. B. RC300) und welche Werte ankommen, damit die Liste wächst.

## Quellen

- [Buderus Planungsunterlage Logamatic EMS plus](https://www.buderus.de/resource/blob/79458/f054e33baafdc741b63fdf12098ca123/planungsunterlage-ems-plus-data.pdf): welche Kessel und Regelgeräte welchen Bus nutzen
- [Buderus Wärmepumpen-Ergänzungspakete](https://www.buderus.de/resource/blob/79410/15ce9c100a9d29b68bc5cbdf152d326d/broschuere-waermepumpen-ergaenzungspaket-10-2025.pdf): Varianten von GB125 und KB195i mit MC10, MC110, IMC110, IMC120
- [Presseinformation Junkers Bosch](https://www.bosch-homecomfort.com/de/de/wohngebaeude/unternehmen/presse/alle-kessel-in-form-gebracht-und-intelligent-vernetzt/): Namen der Olio Condens und EMS-Regelung
- [EMS-ESP32](https://github.com/emsesp/EMS-ESP32): welche Telegramme zu EMS 1.0 und welche zu EMS plus gehören
