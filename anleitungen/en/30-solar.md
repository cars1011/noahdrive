# Connecting a solar panel
> A panel gives voltage as soon as light falls on it and cannot be switched off. Batteries can deliver hundreds of amperes in a short circuit, melt tools and start fires. Work here only on low voltage (12 or 24 volts). Everything on the 230 volt house grid belongs in the hands of an electrician.

## What you need
- Solar panel, for example 100 watts with about 18 to 20 volts working voltage for a 12 volt battery.
- Charge controller. MPPT controllers get more out, PWM controllers are cheaper. Never connect a panel directly to the battery, it will be overcharged.
- Battery. LiFePO4 lasts long and can be used well, lead batteries are cheaper and heavier, use them only to about half.
- Fuse and matching holder, copper cable, cable lugs, multimeter.

Check the open-circuit voltage (Voc) of the panel. It must be below the maximum voltage of the controller, with a margin: it rises in the cold, so allow about 20 percent more. If the controller says "75/15", that means 75 volts and 15 amperes.

## Connecting correctly, step by step
![1 First the battery, 2 then the consumers, 3 last the panel. The fuse sits in the positive cable right at the battery](so-schaltung.svg)
1. Cover the panel with an opaque blanket. Take off rings and watch, use insulated tools.
2. Mount the controller upright on a non-flammable surface near the battery, but not directly above it. Leave 10 cm of air above and below it.
3. Put the fuse holder into the positive cable right at the battery, but leave the fuse out for now.
4. Check with the multimeter what is plus and what is minus. Reversed polarity destroys the controller.
5. First connect the battery to the controller, then insert the fuse. The controller now detects whether it is 12 or 24 volts.
6. Then the consumers at the load output of the controller.
7. Last connect the panel, plus to plus, minus to minus. Then remove the cover.

Take it apart in reverse order: first the panel, then the consumers, last the battery. Never unplug the panel connectors while current flows, or an electric arc forms.

This order is the same for most controllers. If the manual of your device says otherwise, follow the manual.

## Fuse and cable
The fuse protects the cable. Its value is above the highest operating current and below what the cable can take. Examples from Victron for the battery connection: 10 ampere controller 15 to 20 A, 15 ampere controller 20 to 25 A, 20 ampere controller 25 to 30 A. An inverter needs its own thick cable with its own fuse right at the battery.

Rule of thumb for cables up to 5 m: current in amperes divided by 3 gives the cross-section in square millimetres. So 15 A need 5 mm², take the next larger size, 6 mm².

More exactly: cross-section = 2 × length × current ÷ (56 × permitted voltage drop). For 5 m, 15 A and 0.3 volts drop: 2 × 5 × 15 ÷ (56 × 0.3) = 9 mm², so 10 mm².

## How big must it be
1. Work out the daily use: watts times hours. Laptop 40 W × 3 h, light 10 W × 5 h, phone 15 Wh and radio 15 Wh make 200 watt-hours.
2. Panel: in summer a well-aligned 100 watt panel in Germany gives roughly 300 to 500 watt-hours on a good day, in December often only 30 to 80. For winter plan several times as much.
3. Battery: watt-hours = volts × ampere-hours. A LiFePO4 battery with 12.8 V and 50 Ah stores 640 Wh, enough here for about two to three days.

These yields are estimates and vary greatly with place and weather.

## Setting up
![Left winter: about 65 degrees. Right summer: about 25 degrees](so-winkel.svg)
Point the panel south (north of the equator), in summer tilted about 30 degrees, in winter 60 degrees or steeper. Even a little shade on one corner can cost more than half the yield. Secure it against wind.

## Using the battery safely
![In series: the voltage adds up](so-reihe.svg)
![In parallel: the capacity adds up](so-parallel.svg)
- Do not reverse the polarity, never short-circuit, cover the terminals.
- Lead batteries give off explosive gas while charging: air the room, no sparks, no open flame.
- Do not charge LiFePO4 batteries below 5 °C unless the battery is made for it.
- Stop using swollen, hot or damaged batteries and take them outside if that is safe.
- Connect several batteries only if they are equally old, equally large and equally charged. In series the voltage adds up, in parallel the capacity.

## Panel with a power station
This is the easiest way: charge controller, battery and inverter are already in the device. Just check that voltage and plug of the panel match the solar input. The open-circuit voltage must never exceed the stated maximum.

## Balcony power plant
In Germany the inverter may feed in at most 800 watts. It belongs in a fixed socket, never in a multi-socket strip, and must be registered in the Marktstammdatenregister. Up to 960 watts of module power a normal Schuko plug is allowed. Other countries have other rules.

Important for emergencies: in a power cut a balcony power plant switches off and gives nothing, even when the sun shines. Only devices with their own emergency socket keep working. Never feed power into the house wiring yourself, it can kill people working on the grid.

## If nothing charges
1. Measure the voltage at the panel in the sun. Near open-circuit voltage is fine, near zero means cable, plug or panel is faulty.
2. Measure the voltage at the battery and check the fuse.
3. Check polarity and firm terminals, remove shade and dirt.

## Sources
Based on the German guide and these public documents (mostly in German).
- [Victron: Handbuch BlueSolar MPPT, Installation](https://www.victronenergy.com/media/pg/Manual_BlueSolar_MPPT_75-10_up_to_100-20/de/installation.html)
- [Gleichstromverkabelung](https://www.victronenergy.com/media/pg/The_Wiring_Unlimited_book/de/dc-wiring.html)
- [Verbraucherzentrale: Steckersolar](https://www.verbraucherzentrale.de/wissen/energie/erneuerbare-energien/steckersolar-solarstrom-vom-balkon-direkt-in-die-steckdose-44715)
- [co2online: PV-Ertrag](https://www.co2online.de/modernisieren-und-bauen/photovoltaik/pv-ertrag/)
- [EcoFlow: Ertrag je Monat](https://www.ecoflow.com/de/blog/pv-ertrag-tabelle)
- [Fraunhofer ISE: Fakten zur Photovoltaik](https://www.ise.fraunhofer.de/content/dam/ise/de/documents/publications/studies/aktuelle-fakten-zur-photovoltaik-in-deutschland.pdf)
- [Victron: Lithium-Akkus, Betrieb](https://www.victronenergy.com/media/pg/Lithium_Battery_Smart/de/operation.html)
- No public source, please check yourself: panel angle in winter, rule of thumb for cable size, lead batteries
