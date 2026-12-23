# Which boilers work with Brenner:IO?

**English** · [Deutsch](compatibility.de.md)

What matters is not the boiler itself but its **control unit**. Brenner:IO understands the EMS 2.0 bus of the Bosch group (Buderus, Bosch, Junkers), also called EMS plus.

**Quick check:** look at the control unit on the boiler. If it says **MC110**, **IMC110** or **MC100**, it should work.

> [!NOTE]
> As of December 2026, Brenner:IO has **not been confirmed on any real boiler yet**. It was developed for the first row of the table, using recorded telegrams of a GB125 with MC110.
> "Should work" means: same bus, same generation of control unit, but nobody has tried it.

## Overview

| | Oil boiler | Control unit | Remarks |
|---|---|---|---|
| 🎯 | Buderus Logano plus **GB125** | MC110 | the reference, first test pending |
| 🟢 | Buderus Logano plus **KB195i** (15, 19, 25 kW) | IMC110 | |
| 🟢 | Buderus Logano plus **SB105**, SB105 T | MC110 | |
| 🟢 | Buderus Logano plus **GB145** (15, 21 kW) | MC100 | first boiler with this bus |
| 🟢 | Buderus **G105, G115, G124, G125, G134, S115, S125** | retrofitted with **MC110** | only with the Buderus conversion kit |
| 🟢 | Bosch / Junkers **Olio Condens 7000 F** (OC7000F), formerly Suprapur Compact | EMS 2 | sibling of the GB125, control unit not verified |
| 🟢 | Bosch / Junkers **Olio Condens 8000 F, 8000i F, 8800i F**, formerly Suprapur | EMS 2 | siblings of SB105 and KB195i, control unit not verified |
| ❓ | Buderus Logano plus **KB195i.2** | IMC120 | newer control unit, telegrams unknown |
| 🟠 | Buderus **GB125, G125, G144, GB225, G225, G135, GB135** and others | **MC10**, MC40 | not yet, see below |
| ❌ | Buderus with **Logamatic 2000 or 4000** (2107, 4211, 4121 …) | | no EMS bus |
| ❌ | **Viessmann, Vaillant, Wolf, Weishaupt, Brötje** and other makes | | different interfaces |

🎯 built for it · 🟢 should work · ❓ unclear · 🟠 not supported yet · ❌ does not work

## MC10 and MC40: not yet

These older control units have an EMS bus too, and the hardware would fit. But they speak **EMS 1.0** and send temperatures and burner state in other telegrams than Brenner:IO currently decodes.
You would see the device connected, but hardly any values. Support could be added, a volunteer with such a boiler would be needed for testing.

The same boiler can come with either control unit. A GB125 with MC110 fits, a GB125 with MC10 does not yet.

## What else to look out for

- **Service socket:** the plug-in connection uses the 3.5 mm socket on the front of the control unit. If yours has none, an electrician can connect the bus at the BUS terminal, see [Wiring](wiring.md).
- **Burner with two stages or modulation:** the oil estimate multiplies runtime by one fixed flow rate. If the burner changes its output, the estimate is less accurate. All other values are unaffected.
- **Not every value on every boiler:** what the control unit does not send stays empty, for example exhaust temperature or circulation pump.
- **Gas boilers** with the same bus may deliver values, but Brenner:IO is made for oil.

## Have you tried it?

Please [open an issue](https://github.com/MarcelSchindel/brenner-io/issues/new) with boiler, control unit, control panel (e.g. RC300) and which values arrive, so this list can grow.

## Sources

- [Buderus planning document Logamatic EMS plus](https://www.buderus.de/resource/blob/79458/f054e33baafdc741b63fdf12098ca123/planungsunterlage-ems-plus-data.pdf): which boilers and control units use which bus
- [Buderus heat pump add-on sets](https://www.buderus.de/resource/blob/79410/15ce9c100a9d29b68bc5cbdf152d326d/broschuere-waermepumpen-ergaenzungspaket-10-2025.pdf): variants of GB125 and KB195i with MC10, MC110, IMC110, IMC120
- [Junkers Bosch press release](https://www.bosch-homecomfort.com/de/de/wohngebaeude/unternehmen/presse/alle-kessel-in-form-gebracht-und-intelligent-vernetzt/): Olio Condens names and EMS control
- [EMS-ESP32](https://github.com/emsesp/EMS-ESP32): which telegrams belong to EMS 1.0 and which to EMS plus
