# Brancher un panneau solaire
> Un panneau donne de la tension dès qu'il reçoit de la lumière et ne peut pas s'éteindre. En court-circuit, une batterie peut donner des centaines d'ampères, faire fondre des outils et provoquer un incendie. Travaillez ici seulement en basse tension (12 ou 24 volts). Tout ce qui touche au réseau de la maison à 230 volts est pour un électricien.

## Ce qu'il vous faut
- Panneau solaire, par exemple 100 watts avec environ 18 à 20 volts de tension de travail pour une batterie de 12 volts.
- Régulateur de charge. Les MPPT tirent plus, les PWM sont moins chers. Ne branchez jamais un panneau directement sur la batterie, elle serait surchargée.
- Batterie. Les LiFePO4 durent longtemps et s'utilisent presque en entier, celles au plomb sont moins chères et lourdes, ne les videz qu'à moitié environ.
- Fusible et porte-fusible adaptés, câble en cuivre, cosses, multimètre.

Regardez sur le panneau la tension à vide (Voc). Elle doit être sous le maximum du régulateur, avec une marge : par froid elle monte, comptez 20 pour cent de plus. Si le régulateur indique « 75/15 », cela fait 75 volts et 15 ampères.

## Bien brancher, pas à pas
![1 D'abord la batterie, 2 puis les appareils, 3 enfin le panneau. Le fusible est sur le câble plus près de la batterie](so-schaltung.svg)
1. Couvrez le panneau d'une couverture opaque. Enlevez bagues et montre, prenez des outils isolés.
2. Montez le régulateur debout sur un support qui ne brûle pas, près de la batterie mais pas juste au-dessus. Laissez 10 cm d'air dessus et dessous.
3. Mettez le porte-fusible sur le câble plus juste à la batterie, mais laissez encore le fusible dehors.
4. Vérifiez au multimètre où est le plus et où est le moins. Des pôles inversés détruisent le régulateur.
5. Branchez d'abord la batterie au régulateur, puis mettez le fusible. Le régulateur reconnaît alors s'il s'agit de 12 ou 24 volts.
6. Ensuite les appareils à la sortie du régulateur.
7. Enfin branchez le panneau, plus sur plus, moins sur moins. Puis enlevez la couverture.

Pour démonter, à l'envers : d'abord le panneau, puis les appareils, enfin la batterie. Ne débranchez jamais les fiches du panneau en charge, cela fait un arc électrique.

Cet ordre est le même pour presque tous les régulateurs. Si la notice de votre appareil dit autre chose, c'est la notice qui compte.

## Fusible et câble
Le fusible protège le câble. Sa valeur est au-dessus du plus grand courant de service et sous ce que le câble supporte. Exemples de Victron pour la batterie : régulateur de 10 ampères 15 à 20 A, de 15 ampères 20 à 25 A, de 20 ampères 25 à 30 A. Un convertisseur a besoin de son propre gros câble avec son propre fusible près de la batterie.

Règle pour les câbles jusqu'à 5 m : courant en ampères divisé par 3 donne la section en millimètres carrés. 15 A demandent donc 5 mm², prenez la taille au-dessus, 6 mm².

Plus précis : section = 2 × longueur × courant ÷ (56 × perte de tension permise). Avec 5 m, 15 A et 0,3 volt de perte : 2 × 5 × 15 ÷ (56 × 0,3) = 9 mm², donc 10 mm².

## Quelle taille
1. Calculez la consommation du jour : watts fois heures. Ordinateur portable 40 W × 3 h, lampe 10 W × 5 h, téléphone 15 Wh et radio 15 Wh font 200 wattheures.
2. Panneau : en été, un panneau de 100 watts bien orienté donne en Allemagne environ 300 à 500 wattheures par bonne journée, en décembre souvent seulement 30 à 80. Pour l'hiver, comptez plusieurs fois plus.
3. Batterie : wattheures = volts × ampères-heures. Une LiFePO4 de 12,8 V et 50 Ah stocke 640 Wh, ici cela suffit pour environ deux à trois jours.

Ce sont des estimations, elles varient beaucoup selon le lieu et le temps.

## Installer le panneau
![À gauche hiver : environ 65 degrés. À droite été : environ 25 degrés](so-winkel.svg)
Tournez le panneau vers le sud, incliné en été d'environ 30 degrés, en hiver de 60 degrés ou plus. Un peu d'ombre dans un coin peut coûter plus de la moitié. Fixez-le contre le vent.

## Utiliser la batterie en sécurité
![En série : les tensions s'ajoutent](so-reihe.svg)
![En parallèle : les capacités s'ajoutent](so-parallel.svg)
- Ne pas inverser les pôles, jamais de court-circuit, couvrir les bornes.
- Les batteries au plomb dégagent un gaz explosif en charge : aérer, ni étincelle ni flamme.
- Ne pas charger une LiFePO4 sous 5 °C, sauf si elle est faite pour.
- Ne plus utiliser une batterie gonflée, chaude ou abîmée et la sortir dehors si c'est sans danger.
- Ne relier plusieurs batteries que si elles ont le même âge, la même taille et la même charge. En série les tensions s'ajoutent, en parallèle les capacités.

## Panneau avec station d'énergie
Le plus simple : régulateur, batterie et convertisseur sont déjà dans l'appareil. Vérifiez seulement que la tension et la fiche du panneau vont avec l'entrée solaire. La tension à vide ne doit jamais dépasser le maximum indiqué.

## Panneaux de balcon
En Allemagne, le convertisseur ne doit pas donner plus de 800 watts. Il se branche sur une prise fixe, jamais sur une multiprise, et s'inscrit au Marktstammdatenregister. Jusqu'à 960 watts de panneaux, une prise Schuko est permise. D'autres pays ont d'autres règles.

Important en urgence : en cas de panne de courant, ces installations s'arrêtent et ne donnent rien, même au soleil. Seuls les appareils avec leur propre prise de secours continuent. N'envoyez jamais vous-même du courant dans le réseau de la maison, cela peut tuer ceux qui travaillent sur la ligne.

## Si rien ne charge
1. Mesurez la tension du panneau au soleil. Proche de la tension à vide c'est bon, proche de zéro cela veut dire câble, fiche ou panneau cassé.
2. Mesurez la tension de la batterie et contrôlez le fusible.
3. Contrôlez les pôles et les bornes, enlevez ombre et saleté.

## Sources
D’après le guide allemand et ces documents publics (presque tous en allemand).
- [Victron: Handbuch BlueSolar MPPT, Installation](https://www.victronenergy.com/media/pg/Manual_BlueSolar_MPPT_75-10_up_to_100-20/de/installation.html)
- [Gleichstromverkabelung](https://www.victronenergy.com/media/pg/The_Wiring_Unlimited_book/de/dc-wiring.html)
- [Verbraucherzentrale: Steckersolar](https://www.verbraucherzentrale.de/wissen/energie/erneuerbare-energien/steckersolar-solarstrom-vom-balkon-direkt-in-die-steckdose-44715)
- [co2online: PV-Ertrag](https://www.co2online.de/modernisieren-und-bauen/photovoltaik/pv-ertrag/)
- [EcoFlow: Ertrag je Monat](https://www.ecoflow.com/de/blog/pv-ertrag-tabelle)
- [Fraunhofer ISE: Fakten zur Photovoltaik](https://www.ise.fraunhofer.de/content/dam/ise/de/documents/publications/studies/aktuelle-fakten-zur-photovoltaik-in-deutschland.pdf)
- [Victron: Lithium-Akkus, Betrieb](https://www.victronenergy.com/media/pg/Lithium_Battery_Smart/de/operation.html)
- Sans source publique, à vérifier vous-même: inclinaison en hiver, règle pour la section des câbles, batteries au plomb
