# Güneş paneli bağlamak
> Panel ışık görür görmez gerilim verir ve kapatılamaz. Kısa devrede akü yüzlerce amper verebilir, aletleri eritebilir ve yangın çıkarabilir. Burada sadece alçak gerilimle (12 veya 24 volt) çalış. 230 voltluk ev şebekesindeki her iş elektrikçinindir.

## Gerekenler
- Güneş paneli, örneğin 12 volt akü için yaklaşık 18 ila 20 volt çalışma gerilimli 100 watt.
- Şarj regülatörü. MPPT daha çok verir, PWM daha ucuzdur. Paneli asla doğrudan aküye bağlama, akü aşırı dolar.
- Akü. LiFePO4 uzun ömürlüdür ve iyi kullanılır, kurşun akü daha ucuz ve ağırdır, sadece yaklaşık yarısına kadar boşalt.
- Uygun sigorta ve sigorta yuvası, bakır kablo, kablo pabucu, ölçü aleti.

Panelde açık devre gerilimine (Voc) bak. Regülatörün en yüksek değerinin altında, payla birlikte olmalı: soğukta yükselir, yüzde 20 fazla hesapla. Regülatörde "75/15" yazıyorsa 75 volt ve 15 amper demektir.

## Doğru bağlamak, adım adım
![1 Önce akü, 2 sonra cihazlar, 3 en son panel. Sigorta akünün yanında artı kablodadır](so-schaltung.svg)
1. Paneli ışık geçirmez bir örtüyle ört. Yüzük ve saati çıkar, yalıtımlı alet kullan.
2. Regülatörü yanmayan bir yüzeye dik tak, aküye yakın ama tam üstüne değil. Üstünde ve altında 10 cm hava bırak.
3. Sigorta yuvasını akünün hemen yanında artı kabloya koy, ama sigortayı henüz takma.
4. Ölçü aletiyle artı ve eksiyi kontrol et. Ters kutup regülatörü bozar.
5. Önce aküyü regülatöre bağla, sonra sigortayı tak. Regülatör şimdi 12 mi 24 volt mu olduğunu anlar.
6. Sonra cihazları regülatörün yük çıkışına bağla.
7. En son paneli bağla, artı artıya, eksi eksiye. Sonra örtüyü kaldır.

Sökerken ters sırayla: önce panel, sonra cihazlar, en son akü. Panel fişlerini asla yük altında ayırma, ark oluşur.

Bu sıra hemen bütün regülatörlerde aynıdır. Cihazının kılavuzu başka söylüyorsa kılavuz geçerlidir.

## Sigorta ve kablo
Sigorta kabloyu korur. Değeri en yüksek çalışma akımının üstünde ve kablonun taşıdığının altındadır. Akü tarafı için Victron örnekleri: 10 amper regülatör 15 ila 20 A, 15 amper 20 ila 25 A, 20 amper 25 ila 30 A. İnverterin akünün yanında kendi sigortası olan kendi kalın kablosu olmalı.

5 m'ye kadar kablo için kural: amper olarak akım bölü 3, milimetre kare olarak kesiti verir. Yani 15 A için 5 mm² gerekir, bir üst boyu, 6 mm² al.

Daha kesin: kesit = 2 × uzunluk × akım ÷ (56 × izin verilen gerilim kaybı). 5 m, 15 A ve 0,3 volt kayıpta: 2 × 5 × 15 ÷ (56 × 0,3) = 9 mm², yani 10 mm².

## Ne kadar büyük olmalı
1. Günlük tüketimi hesapla: watt çarpı saat. Dizüstü 40 W × 3 saat, ışık 10 W × 5 saat, telefon 15 Wh ve radyo 15 Wh toplam 200 watt saat eder.
2. Panel: Almanya'da iyi yönlendirilmiş 100 watt panel yazın iyi günde yaklaşık 300 ila 500 watt saat, aralıkta çoğu zaman sadece 30 ila 80 verir. Kış için birkaç kat fazla hesapla.
3. Akü: watt saat = volt × amper saat. 12,8 V ve 50 Ah LiFePO4 640 Wh depolar, burada yaklaşık iki üç gün yeter.

Bunlar tahmindir, yere ve havaya göre çok değişir.

## Paneli yerleştirmek
![Solda kış: yaklaşık 65 derece. Sağda yaz: yaklaşık 25 derece](so-winkel.svg)
Paneli güneye çevir, yazın yaklaşık 30 derece, kışın 60 derece veya daha dik eğ. Bir köşedeki az gölge verimin yarısından fazlasını alabilir. Rüzgâra karşı sabitle.

## Aküyü güvenli kullanmak
![Seri: gerilim toplanır](so-reihe.svg)
![Paralel: kapasite toplanır](so-parallel.svg)
- Kutupları karıştırma, asla kısa devre yapma, kutup başlarını ört.
- Kurşun akü şarj olurken patlayıcı gaz çıkarır: havalandır, kıvılcım ve alev olmasın.
- LiFePO4'ü 5 °C'nin altında şarj etme, bunun için yapılmış değilse.
- Şişmiş, ısınmış veya hasarlı aküyü kullanma ve güvenliyse dışarı koy.
- Aküleri ancak aynı yaşta, aynı boyda ve aynı dolulukta ise birleştir. Seride gerilim, paralelde kapasite toplanır.

## Güç istasyonlu panel
En kolayı budur: regülatör, akü ve inverter cihazın içindedir. Sadece panelin gerilimi ve fişi cihazın güneş girişine uyuyor mu bak. Açık devre gerilimi asla yazılı en yüksek değeri geçmemeli.

## Balkon panelleri
Almanya'da inverter en fazla 800 watt verebilir. Sabit prize takılır, asla uzatma çoklusuna değil, ve Marktstammdatenregister'e kaydedilir. 960 watt panele kadar Schuko fiş serbesttir. Başka ülkelerde başka kurallar vardır.

Acil durum için önemli: elektrik kesilince bu sistemler kapanır ve güneş olsa bile bir şey vermez. Sadece kendi acil prizi olan cihazlar çalışmaya devam eder. Asla kendin ev şebekesine elektrik verme, hatta çalışan insanları öldürebilir.

## Bir şey şarj olmuyorsa
1. Güneşte panelin gerilimini ölç. Açık devre gerilimine yakınsa iyidir, sıfıra yakınsa kablo, fiş veya panel bozuktur.
2. Akünün gerilimini ölç ve sigortayı kontrol et.
3. Kutupları ve bağlantıların sıkılığını kontrol et, gölge ve kiri gider.

## Kaynaklar
Almanca rehbere ve herkese açık şu belgelere (çoğu Almanca) dayanır.
- [Victron: Handbuch BlueSolar MPPT, Installation](https://www.victronenergy.com/media/pg/Manual_BlueSolar_MPPT_75-10_up_to_100-20/de/installation.html)
- [Gleichstromverkabelung](https://www.victronenergy.com/media/pg/The_Wiring_Unlimited_book/de/dc-wiring.html)
- [Verbraucherzentrale: Steckersolar](https://www.verbraucherzentrale.de/wissen/energie/erneuerbare-energien/steckersolar-solarstrom-vom-balkon-direkt-in-die-steckdose-44715)
- [co2online: PV-Ertrag](https://www.co2online.de/modernisieren-und-bauen/photovoltaik/pv-ertrag/)
- [EcoFlow: Ertrag je Monat](https://www.ecoflow.com/de/blog/pv-ertrag-tabelle)
- [Fraunhofer ISE: Fakten zur Photovoltaik](https://www.ise.fraunhofer.de/content/dam/ise/de/documents/publications/studies/aktuelle-fakten-zur-photovoltaik-in-deutschland.pdf)
- [Victron: Lithium-Akkus, Betrieb](https://www.victronenergy.com/media/pg/Lithium_Battery_Smart/de/operation.html)
- Açık kaynağı yok, lütfen kendin kontrol et: kışın panel eğimi, kablo kesiti için pratik kural, kurşun aküler
