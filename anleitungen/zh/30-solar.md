# 连接太阳能板
> 只要有光照，太阳能板就有电压，而且关不掉。蓄电池短路时能放出几百安培，熔化工具并引起火灾。这里只做低压（12 或 24 伏）。所有涉及 230 伏家用电网的工作都要交给电工。

## 需要什么
- 太阳能板，例如 100 瓦，工作电压约 18 到 20 伏，配 12 伏蓄电池。
- 充电控制器。MPPT 控制器得到的电更多，PWM 控制器更便宜。绝不要把板直接接到蓄电池上，会过充。
- 蓄电池。磷酸铁锂（LiFePO4）寿命长，能放出大部分电量。铅酸电池便宜但更重，只用约一半电量。
- 保险丝和配套的座、铜电缆、接线端子、万用表。

看清太阳能板的开路电压（Voc）。它必须低于控制器的最高电压，并留有余量：天冷时电压会升高，所以多算约百分之 20。控制器上写“75/15”表示 75 伏和 15 安。

## 正确连接，一步一步来
![1 先接蓄电池，2 再接用电器，3 最后接太阳能板。保险丝装在正极线上，紧靠蓄电池](so-schaltung.svg)
1. 用不透光的毯子盖住太阳能板。取下戒指和手表，使用绝缘工具。
2. 把控制器竖直装在不可燃的表面上，靠近蓄电池，但不要在它正上方。上下各留 10 厘米空气。
3. 把保险丝座装在正极线上，紧靠蓄电池，但先不要装保险丝。
4. 用万用表检查哪个是正、哪个是负。接反会毁掉控制器。
5. 先把蓄电池接到控制器，再装上保险丝。控制器这时识别是 12 伏还是 24 伏。
6. 再把用电器接到控制器的负载输出端。
7. 最后接太阳能板，正接正，负接负。然后拿掉毯子。

拆除时顺序相反：先太阳能板，再用电器，最后蓄电池。有电流时绝不要拔太阳能板的插头，会产生电弧。

多数控制器都是这个顺序。如果您的设备说明书写得不同，以说明书为准。

## 保险丝和电缆
保险丝保护电缆。它的数值要高于最大工作电流，低于电缆能承受的电流。Victron 给出的蓄电池接线例子：10 安控制器用 15 到 20 A，15 安控制器用 20 到 25 A，20 安控制器用 25 到 30 A。逆变器需要自己的粗电缆，并在紧靠蓄电池处装自己的保险丝。

5 米以内电缆的经验公式：电流安培数除以 3 就是截面积平方毫米数。15 A 需要 5 mm²，取大一号，即 6 mm²。

更精确：截面积 = 2 × 长度 × 电流 ÷（56 × 允许的电压降）。5 米、15 A、压降 0.3 伏：2 × 5 × 15 ÷（56 × 0.3）= 9 mm²，也就是 10 mm²。

## 需要多大
1. 算出每天的用电量：瓦数乘小时。笔记本电脑 40 W × 3 小时，灯 10 W × 5 小时，手机 15 Wh，收音机 15 Wh，合计 200 瓦时。
2. 太阳能板：朝向好的 100 瓦板在德国夏天的好天气里约产 300 到 500 瓦时，十二月常常只有 30 到 80。冬天要按好几倍来准备。
3. 蓄电池：瓦时 = 伏 × 安时。12.8 V、50 Ah 的磷酸铁锂电池能存 640 Wh，在这里约够用两到三天。

这些产量是估计值，随地点和天气变化很大。

## 安放
![左边冬天：约 65 度。右边夏天：约 25 度](so-winkel.svg)
太阳能板朝南（赤道以北），在德国夏天倾斜约 30 度，冬天 60 度或更陡。一个角上的一点阴影就可能损失一半以上的电量。固定好，防风。

## 安全使用蓄电池
![串联：电压相加](so-reihe.svg)
![并联：容量相加](so-parallel.svg)
- 不要接反，绝不短路，盖好接线柱。
- 铅酸电池充电时放出可爆炸的气体：保持通风，不要有火花和明火。
- 磷酸铁锂电池低于 5 °C 时不要充电，除非它专门为此设计。
- 鼓包、发热或损坏的电池不要再用，如果安全就放到室外。
- 只有新旧、大小、电量都相同的电池才能连在一起。串联电压相加，并联容量相加。

## 太阳能板配移动电源站
这是最简单的办法：充电控制器、电池和逆变器都已在设备里。只要检查太阳能板的电压和插头是否符合太阳能输入口。开路电压绝不能超过标明的最大值。

## 阳台光伏
在德国，逆变器最多只能输出 800 瓦。它要插在固定的插座上，绝不能插在插线板上，还必须在 Marktstammdatenregister 登记。组件功率 960 瓦以内允许使用普通插头（Schuko）。其他国家有不同的规定。

应急时要知道：停电时阳台光伏会自动关闭，太阳再好也没有电。只有自带应急插座的设备能继续工作。绝不要自己把电送进家里的线路，这可能会电死在电网上工作的人。

## 不充电时
1. 在阳光下量太阳能板的电压。接近开路电压就正常，接近零说明电缆、插头或板坏了。
2. 量蓄电池的电压，检查保险丝。
3. 检查正负极和接线是否拧紧，去掉阴影和灰尘。

## 来源
依据德语指南和以下公开文件（大多为德语）。
- [Victron: Handbuch BlueSolar MPPT, Installation](https://www.victronenergy.com/media/pg/Manual_BlueSolar_MPPT_75-10_up_to_100-20/de/installation.html)
- [Gleichstromverkabelung](https://www.victronenergy.com/media/pg/The_Wiring_Unlimited_book/de/dc-wiring.html)
- [Verbraucherzentrale: Steckersolar](https://www.verbraucherzentrale.de/wissen/energie/erneuerbare-energien/steckersolar-solarstrom-vom-balkon-direkt-in-die-steckdose-44715)
- [co2online: PV-Ertrag](https://www.co2online.de/modernisieren-und-bauen/photovoltaik/pv-ertrag/)
- [EcoFlow: Ertrag je Monat](https://www.ecoflow.com/de/blog/pv-ertrag-tabelle)
- [Fraunhofer ISE: Fakten zur Photovoltaik](https://www.ise.fraunhofer.de/content/dam/ise/de/documents/publications/studies/aktuelle-fakten-zur-photovoltaik-in-deutschland.pdf)
- [Victron: Lithium-Akkus, Betrieb](https://www.victronenergy.com/media/pg/Lithium_Battery_Smart/de/operation.html)
- 没有公开来源，请自行核实: 冬季倾角，电缆截面的经验法则，铅酸电池
