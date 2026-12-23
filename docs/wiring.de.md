# Brenner:IO – Aufbau und Anschluss mit dem Interface-Board V3.1

[English](wiring.md) · **Deutsch**

> **Achtung:** Zum Einstecken der Klinke bleibt das Regelgerät geschlossen. Muss es geöffnet werden: Vorher die Heizung am Notschalter **und** an der Sicherung ausschalten,
> gegen Wiedereinschalten sichern und Spannungsfreiheit prüfen. Neben den Busklemmen liegen dort auch 230 V.

## 1. Interface-Board mit dem Waveshare verbinden

Alles stromlos. Maßgeblich ist der Aufdruck auf den Platinen, nicht die Reihenfolge der Stifte.

| Interface-Board | Waveshare | |
|---|---|---|
| VCC | 3V3 | **Nie 5 V** (VBUS/VSYS): RX hätte dann ebenfalls 5 V und der ESP32 ginge kaputt. Nicht 3V3_EN direkt daneben |
| GND | GND | |
| RX | IO16 | RX auf RX, nicht gekreuzt |
| TX | frei lassen | wird nur zum Senden gebraucht, wir lesen nur |

Die Stifte für 8–16 V bleiben unbenutzt. **Nie Schraubklemme und Servicebuchse gleichzeitig anschließen**, das kann den Bus kurzschließen.
Nicht die mit RX/TX beschrifteten Stifte am Waveshare nehmen, sondern IO16.

## 2. Test ohne Heizung

1. RX noch nicht aufstecken. Waveshare über USB-C versorgen.
2. Gegen GND messen: VCC 3,2 bis 3,4 V, RX höchstens 3,4 V.
3. Strom weg, RX auf IO16 stecken.
4. Firmware per USB aufspielen (siehe [Weboberfläche](../webui/README.de.md)) und prüfen, ob sich das Gerät über LAN verbindet.
   `EMS bus` ist dabei noch getrennt, das ist richtig.

## 3. An die Heizung anschließen (Klinke)

Die Servicebuchse sitzt vorne am MC110 hinter der runden Kappe mit dem Stethoskop-Symbol. Das Regelgerät bleibt zu.
**Nur das EMS-Servicekabel von BBQKees verwenden, kein Audiokabel**: Ein Kontakt führt rund 12 V, und der Hersteller warnt vor
Störungen und Brandgefahr durch die dünnen Adern.

1. PC vom USB-Anschluss abziehen. Heizung am Notschalter ausschalten.
2. Servicekabel zuerst in das Interface-Board stecken, dann in die Servicebuchse. Beide Seiten fest eindrücken.
   Die Schraubklemme bleibt leer.
3. Netzwerkkabel und USB-C-Netzteil anschließen, Heizung einschalten.

Braucht der Techniker die Buchse, einfach das Kabel ziehen (Heizung vorher ausschalten).

## 4. Prüfen

- Der RC300 läuft normal und zeigt keine Störung.
- `EMS bus` ist nach kurzer Zeit verbunden, die Temperaturen passen zur Anzeige am RC300.
- Kommt nichts an: Sitz des Klinkensteckers prüfen, dann die Firmware mit `inverted: true` probieren (Weboberfläche: „Signal umkehren“ unter „Weitere Einstellungen“).

Bleibt der RC300 dunkel, meldet er eine Störung oder wird das Board warm: Heizung ausschalten und die Klinke ziehen.
Damit ist der alte Zustand wiederhergestellt. Wurde das Board warm, erst die Ursache klären.

**Kein PC am USB-Anschluss, solange der Bus angeklemmt ist.** Für das Board ist keine galvanische Trennung angegeben,
über den PC käme sonst der Schutzleiter an den Bus. Updates laufen später über das Netzwerk.

## Alternative: fest an die Klemme BUS

Nur statt der Klinke, **nie beides zusammen**. Arbeit für den Elektriker, siehe Warnung ganz oben.

1. Heizung am Notschalter und an der Sicherung ausschalten, sichern, Spannungsfreiheit prüfen.
2. Zweiadriges Kabel (z. B. J-Y(St)Y 2×2×0,6) an die Schraubklemme des Interface-Boards, das andere Ende im MC110 an die orange
   Klemme **BUS**, parallel zum RC300. Getrennt von den 230-V-Adern verlegen und zugentlasten.
3. Die Polung ist normalerweise egal. Bleibt der RC300 dunkel oder meldet er Busfehler: wie in Schritt 1 ausschalten und die Adern tauschen.

Quellen: https://bbqkees-electronics.nl/wiki/interface-board/introduction.html, dort „Interface board V3.1“ und „How to connect the boards“
