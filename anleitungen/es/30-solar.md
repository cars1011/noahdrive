# Conectar una placa solar
> Una placa da tensión en cuanto le llega luz y no se puede apagar. En un cortocircuito, las baterías pueden dar cientos de amperios, fundir herramientas y causar incendios. Trabaja aquí solo con baja tensión (12 o 24 voltios). Todo lo de la red de casa a 230 voltios es cosa de un electricista.

## Lo que necesitas
- Placa solar, por ejemplo de 100 vatios con unos 18 a 20 voltios de trabajo para una batería de 12 voltios.
- Regulador de carga. Los MPPT aprovechan más, los PWM son más baratos. Nunca conectes una placa directamente a la batería, se sobrecarga.
- Batería. LiFePO4 dura mucho y se aprovecha bien, las de plomo son más baratas y pesadas, úsalas solo más o menos hasta la mitad.
- Fusible y portafusibles adecuado, cable de cobre, terminales, multímetro.

Mira en la placa la tensión en vacío (Voc). Debe estar por debajo del máximo del regulador, con margen: con frío sube, cuenta con un 20 por ciento más. Si en el regulador pone "75/15", son 75 voltios y 15 amperios.

## Conectar bien, paso a paso
![1 Primero la batería, 2 luego los consumidores, 3 por último la placa. El fusible va en el cable positivo junto a la batería](so-schaltung.svg)
1. Tapa la placa con una manta que no deje pasar luz. Quítate anillos y reloj, usa herramientas aisladas.
2. Monta el regulador vertical en una base que no arda, cerca de la batería pero no justo encima. Deja 10 cm de aire arriba y abajo.
3. Pon el portafusibles en el cable positivo justo en la batería, pero deja aún fuera el fusible.
4. Comprueba con el multímetro qué es positivo y qué es negativo. Confundir la polaridad destruye el regulador.
5. Conecta primero la batería al regulador y luego pon el fusible. El regulador detecta ahora si son 12 o 24 voltios.
6. Después los consumidores en la salida de carga del regulador.
7. Al final conecta la placa, positivo con positivo, negativo con negativo. Luego quita la manta.

Para desmontar, al revés: primero la placa, luego los consumidores y al final la batería. Nunca separes los conectores de la placa con corriente, salta un arco eléctrico.

Este orden es igual en casi todos los reguladores. Si las instrucciones de tu aparato dicen otra cosa, valen las instrucciones.

## Fusible y cable
El fusible protege el cable. Su valor está por encima de la mayor corriente de uso y por debajo de lo que aguanta el cable. Ejemplos de Victron para la batería: regulador de 10 amperios 15 a 20 A, de 15 amperios 20 a 25 A, de 20 amperios 25 a 30 A. Un inversor necesita su propio cable grueso con su propio fusible junto a la batería.

Regla para cables de hasta 5 m: corriente en amperios dividida por 3 da la sección en milímetros cuadrados. Así, 15 A necesitan 5 mm², toma el siguiente, 6 mm².

Más exacto: sección = 2 × longitud × corriente ÷ (56 × caída de tensión permitida). Con 5 m, 15 A y 0,3 voltios de caída: 2 × 5 × 15 ÷ (56 × 0,3) = 9 mm², es decir 10 mm².

## Qué tamaño debe tener
1. Calcula el consumo diario: vatios por horas. Portátil 40 W × 3 h, luz 10 W × 5 h, móvil 15 Wh y radio 15 Wh suman 200 vatios hora.
2. Placa: en verano una placa de 100 vatios bien orientada da en Alemania en un buen día unos 300 a 500 vatios hora, en diciembre a menudo solo 30 a 80. En España suele ser más. Para el invierno calcula varias veces más.
3. Batería: vatios hora = voltios × amperios hora. Una LiFePO4 de 12,8 V y 50 Ah guarda 640 Wh, aquí basta para unos dos o tres días.

Son estimaciones, cambian mucho según el lugar y el tiempo.

## Colocar la placa
![Izquierda invierno: unos 65 grados. Derecha verano: unos 25 grados](so-winkel.svg)
Orienta la placa al sur (en el hemisferio sur, al norte), en verano inclinada unos 30 grados, en invierno 60 grados o más. Un poco de sombra en una esquina puede costar más de la mitad. Asegúrala contra el viento.

## Usar la batería con seguridad
![En serie: se suma la tensión](so-reihe.svg)
![En paralelo: se suma la capacidad](so-parallel.svg)
- No confundir la polaridad, nunca hacer cortocircuito, cubrir los polos.
- Las baterías de plomo sueltan gas explosivo al cargar: ventilar, sin chispas ni llamas.
- No cargar baterías LiFePO4 por debajo de 5 °C, salvo que estén hechas para ello.
- No usar más baterías hinchadas, calientes o dañadas y sacarlas fuera si es seguro.
- Unir varias baterías solo si son igual de viejas, grandes y cargadas. En serie se suma la tensión, en paralelo la capacidad.

## Placa con estación de energía
Es lo más fácil: regulador, batería e inversor ya están en el aparato. Comprueba solo que la tensión y el conector de la placa encajen con la entrada solar. La tensión en vacío nunca debe pasar del máximo indicado.

## Placas para el balcón
En Alemania el inversor puede dar como máximo 800 vatios. Va en un enchufe fijo, nunca en una regleta, y hay que registrarlo en el Marktstammdatenregister. Hasta 960 vatios de placas se permite un enchufe Schuko. Otros países tienen otras reglas.

Importante para emergencias: en un apagón, estas placas se apagan y no dan nada, aunque haga sol. Solo siguen los aparatos con enchufe de emergencia propio. Nunca metas corriente tú mismo en la red de casa, puede matar a quien trabaja en la línea.

## Si no carga nada
1. Mide la tensión de la placa al sol. Cerca de la tensión en vacío está bien, cerca de cero significa cable, conector o placa rotos.
2. Mide la tensión de la batería y revisa el fusible.
3. Revisa polaridad y bornes firmes, quita sombra y suciedad.

## Fuentes
Basado en la guía alemana y en estos documentos públicos (casi todos en alemán).
- [Victron: Handbuch BlueSolar MPPT, Installation](https://www.victronenergy.com/media/pg/Manual_BlueSolar_MPPT_75-10_up_to_100-20/de/installation.html)
- [Gleichstromverkabelung](https://www.victronenergy.com/media/pg/The_Wiring_Unlimited_book/de/dc-wiring.html)
- [Verbraucherzentrale: Steckersolar](https://www.verbraucherzentrale.de/wissen/energie/erneuerbare-energien/steckersolar-solarstrom-vom-balkon-direkt-in-die-steckdose-44715)
- [co2online: PV-Ertrag](https://www.co2online.de/modernisieren-und-bauen/photovoltaik/pv-ertrag/)
- [EcoFlow: Ertrag je Monat](https://www.ecoflow.com/de/blog/pv-ertrag-tabelle)
- [Fraunhofer ISE: Fakten zur Photovoltaik](https://www.ise.fraunhofer.de/content/dam/ise/de/documents/publications/studies/aktuelle-fakten-zur-photovoltaik-in-deutschland.pdf)
- [Victron: Lithium-Akkus, Betrieb](https://www.victronenergy.com/media/pg/Lithium_Battery_Smart/de/operation.html)
- Sin fuente pública, compruébalo tú mismo: inclinación en invierno, regla para el grosor del cable, baterías de plomo
