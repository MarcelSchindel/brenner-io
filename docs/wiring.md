# Brenner:IO – assembly and wiring with the interface board V3.1

**English** · [Deutsch](wiring.de.md)

> **Caution:** the control unit stays closed for plugging in the jack. If it has to be opened: first switch off the boiler at the emergency switch **and** at the circuit breaker,
> secure it against being switched on again and verify that it is dead. There is also 230 V right next to the bus terminals.

## 1. Connect the interface board to the Waveshare board

Everything without power. Go by the labels printed on the boards, not by the order of the pins.

| Interface board | Waveshare | |
|---|---|---|
| VCC | 3V3 | **Never 5 V** (VBUS/VSYS): RX would then carry 5 V as well and destroy the ESP32. Not 3V3_EN right next to it |
| GND | GND | |
| RX | IO16 | RX to RX, not crossed |
| TX | leave open | only needed for sending, we only read |

The pins for 8–16 V stay unused. **Never connect the screw terminal and the service socket at the same time**, that can short the bus.
Do not use the pins labeled RX/TX on the Waveshare board, use IO16.

## 2. Test without the boiler

1. Do not connect RX yet. Power the Waveshare board over USB-C.
2. Measure against GND: VCC 3.2 to 3.4 V, RX at most 3.4 V.
3. Power off, connect RX to IO16.
4. Flash the firmware over USB (see [web interface](../webui/README.md)) and check that the device connects over LAN.
   `EMS bus` is still disconnected at this point, that is correct.

## 3. Connect it to the boiler (jack)

The service socket is on the front of the MC110 behind the round cap with the stethoscope symbol. The control unit stays closed.
**Only use the EMS service cable from BBQKees, not an audio cable**: one contact carries around 12 V, and the manufacturer warns of
malfunctions and a fire hazard because of the thin wires.

1. Unplug the PC from the USB port. Switch off the boiler at the emergency switch.
2. Plug the service cable into the interface board first, then into the service socket. Push in both ends firmly.
   The screw terminal stays empty.
3. Connect the network cable and the USB-C power supply, switch on the boiler.

If the service technician needs the socket, simply unplug the cable (switch off the boiler first).

## 4. Check

- The RC300 works normally and shows no fault.
- `EMS bus` connects after a short time, the temperatures match the display on the RC300.
- If nothing arrives: check that the jack is plugged in firmly, then try the firmware with `inverted: true` (web interface: "Invert signal" under "More options").

If the RC300 stays dark, reports a fault or the board gets warm: switch off the boiler and unplug the jack.
That restores the previous state. If the board got warm, find the cause first.

**No PC on the USB port while the bus is connected.** The board is not specified as galvanically isolated,
a PC would connect protective earth to the bus. Later updates run over the network.

## Alternative: permanently on the BUS terminal

Only instead of the jack, **never both at once**. This is a job for an electrician, see the warning at the top.

1. Switch off the boiler at the emergency switch and at the circuit breaker, secure it, verify that it is dead.
2. Two-core cable (e.g. J-Y(St)Y 2×2×0.6) to the screw terminal of the interface board, the other end to the orange
   **BUS** terminal in the MC110, in parallel with the RC300. Keep it away from the 230 V wires and add strain relief.
3. Polarity normally does not matter. If the RC300 stays dark or reports bus errors: switch off as in step 1 and swap the wires.

Sources: https://bbqkees-electronics.nl/wiki/interface-board/introduction.html, see "Interface board V3.1" and "How to connect the boards"
