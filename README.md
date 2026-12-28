# NoahDrive

**Deutsch** | [English](#english)

<!-- haftung-de -->
> [!WARNING]
> **Keine Haftung. Nutzung auf eigene Gefahr.**
>
> NoahDrive ist ein privates, kostenloses Projekt. Der Autor übernimmt keine Verantwortung und keine Haftung für Schäden, die durch die Nutzung entstehen, soweit das Gesetz dies zulässt. Die Ratgeber fassen öffentlich zugängliche Dokumente zusammen, die in jedem Ratgeber verlinkt sind. Themen ohne öffentliche Quelle sind dort genannt. Keine Fachstelle und kein Arzt hat die Texte geprüft, sie können Fehler enthalten. Sie ersetzen keinen Arzt, keinen Erste-Hilfe-Kurs und keinen Fachbetrieb. Prüfe Angaben immer an der Quelle. Im Notfall rufe 112.
>
> Alle Quellen auf einen Blick: [QUELLEN.md](QUELLEN.md)
<!-- /haftung-de -->

Wissen, wenn das Netz weg ist: NoahDrive macht aus einem USB-Stick eine Offline-Bibliothek. Du steckst den Stick ein, startest das Programm und liest im Browser. Eine Installation ist nicht nötig, und nach dem einmaligen Laden der Inhalte auch kein Internet.

![Der Ratgeber „Erste Hilfe“ in NoahDrive](docs/ratgeber-de.png)

## Was drin ist

- **Nachschlagewerke:** Wikipedia, medizinisches Wissen und weitere Archive von Kiwix, die du im Programm auswählst und lädst
- **20 Ratgeber mit Zeichnungen:** Erste Hilfe, Rettung, Notgepäck, Wasser, Feuer, Orientierung, Knoten, Einwecken, Brot, Garten, Solarstrom und mehr, dazu ein Aussaat- und Erntekalender. Es gibt sie auf Deutsch, Englisch, Spanisch, Französisch, Türkisch, Ukrainisch, Arabisch, Hindi und Chinesisch.
- **KI-Assistent im Browser:** läuft auf deinem Rechner, ohne Cloud und ohne API, zeigt die Quellen zu seinen Antworten und antwortet in der Sprache der Frage (dieselben neun Sprachen)
- **Karten** auf Basis von OpenStreetMap
- **Handbücher:** US Army Survival Manual (gekürzte Fassung) und der FEMA-Leitfaden „Are You Ready?“
- **Linux:** Images laden, auf einen zweiten Stick schreiben und Paketquellen für die Installation ohne Internet mitnehmen
- **Handy und Tablet:** Zugriff über dasselbe WLAN per QR-Code

## Loslegen

1. Lade `NoahDrive.zip` unter [Releases](../../releases/latest) herunter und entpacke es.
2. Formatiere einen USB-Stick als exFAT. Das löscht alles auf dem Stick.
3. Kopiere den Ordner `NoahDrive` auf den Stick.
4. Starte das Programm:
   - **Windows:** Doppelklick auf `Start Windows.bat`
   - **macOS:** beim ersten Mal im Terminal `bash` und ein Leerzeichen tippen, `Start Mac.command` ins Fenster ziehen und die Eingabetaste drücken
   - **Linux:** `Start Linux.sh` im Terminal ausführen
5. Der Browser öffnet `http://127.0.0.1:8480`. Unter „Inhalte laden“ wählst du ein Paket passend zur Größe des Sticks.

## Mit Docker auf PC oder Raspberry Pi

Das Image läuft auf PCs mit Intel oder AMD und auf dem Raspberry Pi 3, 4, 5 und Zero 2 W mit 64-Bit-System. Du brauchst [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  usernahme/noahdrive
docker logs noahdrive
```

Der zweite Befehl zeigt das Passwort zum Verwalten. Öffne dann `http://ADRESSE-DES-GERÄTS:8480`, am selben Rechner `http://localhost:8480`. Lesen kann jeder im Netz, zum Laden und Löschen meldest du dich unter „Speicher“ an. Gib die Ports nicht ins Internet frei.

**Inhalte aktuell halten:** NoahDrive sucht jede Nacht um 3 Uhr nach neuen Fassungen von allem, was du geladen hast, und lädt sie. Die alte Fassung verschwindet erst, wenn die neue vollständig geladen und geprüft ist. So lange braucht beides Platz. Den Abstand änderst du unter „Inhalte laden“, „Aktualisieren“.

**Programm aktuell halten:** neues Image holen und Container neu anlegen. Die Inhalte bleiben erhalten. Mit der Datei [compose.yaml](https://github.com/cars1011/noahdrive/blob/main/compose.yaml) geht das so:

```sh
docker compose pull && docker compose up -d
```

**Eigene Festplatte statt Docker-Speicher:** Ersetze `-v noahdrive:/daten` durch `-v /mnt/platte/NoahDrive:/daten` und gib den Ordner einmal frei: `sudo chown -R 65532 /mnt/platte/NoahDrive`. Auch der NoahDrive-Ordner auf einem USB-Stick (exFAT) lässt sich einbinden. Statt `chown` startest du den Container dann mit `--user "$(id -u):$(id -g)"`.

| Einstellung | Bedeutung |
| --- | --- |
| `NOAHDRIVE_PASSWORT` | eigenes Passwort zum Verwalten, mindestens 8 Zeichen |
| `NOAHDRIVE_AKTUALISIEREN` | `täglich` (Standard), `wöchentlich`, `monatlich` oder `aus` |
| `NOAHDRIVE_UHRZEIT` | Uhrzeit der Suche, Standard `03:00` |
| `NOAHDRIVE_PORT` | anderer Port, der nächste gilt für Inhalte. Beide mit `-p` freigeben, innen und außen gleich |
| `NOAHDRIVE_HOSTS` | weitere erlaubte Rechnernamen, mit Komma getrennt |

**KI im Container:** Die KI rechnet weiter im Browser, nicht im Container. Browser erlauben das nur unter `localhost`. Läuft NoahDrive auf einem Raspberry Pi, öffne am PC zuerst `ssh -L 8480:localhost:8480 -L 8481:localhost:8481 BENUTZER@raspberrypi.local` und dann `http://localhost:8480`. Bleibt das Fenster angemeldet offen, beantwortet der PC auch Fragen von Handys. USB-Sticks beschreiben kann der Container nicht.

## Wichtig zu wissen

- Die Übersetzungen sind maschinell erstellt und nicht von Muttersprachlern geprüft. Der Kalender gilt nur für Mitteleuropa.
- Die Menüs außerhalb von Ratgebern und Assistent gibt es bisher nur auf Deutsch.
- Getestet ist NoahDrive bisher nur unter Linux. Berichte zu Windows und macOS sind willkommen.
- Die KI macht Fehler. Ohne passendes Archiv erfindet sie auch Dinge. Prüfe bei Medizin und Gefahr immer die Quelle.
- Jeder im selben WLAN kann alles auf dem Stick lesen. In fremden Netzen schaltest du die Freigabe unter „Stick“ aus.
- Der Linux-Bereich löscht den Zielstick vollständig.

## Selbst bauen

Du brauchst Go (Version siehe `go.mod`) und Bash.

```sh
go test .
bash bauen.sh
```

Das fertige Paket liegt danach in `dist/NoahDrive`.

### Docker-Image selbst bauen

```sh
docker build --pull -t noahdrive .
```

Auf GitHub baut [docker.yml](.github/workflows/docker.yml) das Image bei jedem Release und jeden Montag neu und lädt es auf Docker Hub hoch. Go mit seinem Webserver, das Basis-Image, die Go-Bibliotheken und die Bausteine der Oberfläche kommen dabei in der neuesten Fassung, bei den Bausteinen innerhalb derselben Hauptversion. Bevor etwas online geht, prüft ein echter Browser Karte, PDF und KI. Besteht eine neue Fassung nicht, bleibt die bisherige drin. Nach 60 Tagen ohne Änderung im Repository pausiert GitHub den Montagslauf. Unter „Actions“ schaltest du ihn wieder ein.

## Lizenz und Quellen

Die Quellen der Ratgeber stehen in [QUELLEN.md](QUELLEN.md). NoahDrive steht unter der GPL 3, siehe `LICENSE`. Für Fremdes gelten eigene Bedingungen:

- Lizenzen der enthaltenen Bibliotheken liegen in `lizenzen/`. Das fertige Paket enthält zusätzlich die der Go-Module.
- Die beiden Handbücher in `handbuecher/` sind Werke von US-Behörden und nicht Teil der NoahDrive-Lizenz.
- Archive, Karten (© OpenStreetMap-Mitwirkende, ODbL), KI-Modelle (Qwen3.5, Apache 2.0) und die Hefte von DGUV und BBK liegen nicht bei. Das Programm lädt sie auf Wunsch von den Anbietern.

NoahDrive ist ein unabhängiges Projekt und gehört nicht zu Kiwix, Wikimedia oder einer der genannten Behörden.

---

# English

[Deutsch](#noahdrive) | **English**

<!-- haftung-en -->
> [!WARNING]
> **No liability. Use at your own risk.**
>
> NoahDrive is a private, free project. The author accepts no responsibility and no liability for damage resulting from its use, as far as the law allows. The guides summarise publicly available documents, which are linked in each guide. Topics without a public source are named there. No doctor or professional body has reviewed the texts, and they may contain errors. They do not replace a doctor, a first aid course or a qualified tradesperson. Always check the source. In an emergency, call 112 (Europe) or your local number.
>
> All sources at a glance: [QUELLEN.md](QUELLEN.md#english)
<!-- /haftung-en -->

Knowledge for when the network is gone: NoahDrive turns a USB stick into an offline library. Plug in the stick, start the program and read in your browser. There is nothing to install, and once you have downloaded the content you no longer need the internet.

![The guides in NoahDrive](docs/guides-en.png)

## What's inside

- **Reference works:** Wikipedia, medical knowledge and other Kiwix archives that you pick and download inside the program
- **20 illustrated guides:** first aid, rescue, emergency bag, water, fire, finding your way, knots, canning, bread, gardening, solar power and more, plus a sowing and harvest calendar. They come in German, English, Spanish, French, Turkish, Ukrainian, Arabic, Hindi and Chinese.
- **AI assistant in the browser:** runs on your computer with no cloud and no API, shows the sources for its answers and replies in the language of the question (the same nine languages)
- **Maps** based on OpenStreetMap
- **Manuals:** US Army Survival Manual (abridged) and the FEMA guide "Are You Ready?"
- **Linux:** download images, write them to a second stick, and take package repositories along for installing without internet
- **Phones and tablets:** access over the same Wi-Fi with a QR code

## Getting started

1. Download `NoahDrive.zip` from [Releases](../../releases/latest) and unpack it.
2. Format a USB stick as exFAT. This erases everything on it.
3. Copy the `NoahDrive` folder to the stick.
4. Start the program:
   - **Windows:** double-click `Start Windows.bat`
   - **macOS:** the first time, open Terminal, type `bash` and a space, drag `Start Mac.command` into the window and press Return
   - **Linux:** run `Start Linux.sh` in a terminal
5. Your browser opens `http://127.0.0.1:8480`. Under "Inhalte laden" (load content), pick a bundle that fits your stick.

## With Docker on a PC or Raspberry Pi

The image runs on Intel or AMD PCs and on the Raspberry Pi 3, 4, 5 and Zero 2 W with a 64-bit system. You need [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  usernahme/noahdrive
docker logs noahdrive
```

The second command shows the management password. Then open `http://DEVICE-ADDRESS:8480`, or `http://localhost:8480` on the same computer. Anyone on the network can read; to download or delete content, sign in under "Speicher" (storage). Do not expose the ports to the internet.

**Keeping content current:** every night at 3 a.m. NoahDrive looks for new editions of everything you have downloaded and fetches them. The old edition is only removed once the new one is complete and verified, so both need space until then. Change the interval under "Inhalte laden", "Aktualisieren".

**Keeping the program current:** pull the new image and recreate the container. Your content stays. With [compose.yaml](https://github.com/cars1011/noahdrive/blob/main/compose.yaml):

```sh
docker compose pull && docker compose up -d
```

**Your own disk instead of Docker storage:** replace `-v noahdrive:/daten` with `-v /mnt/disk/NoahDrive:/daten` and give the container access once: `sudo chown -R 65532 /mnt/disk/NoahDrive`. The NoahDrive folder on a USB stick (exFAT) can be mounted too. Instead of `chown`, start the container with `--user "$(id -u):$(id -g)"`.

| Setting | Meaning |
| --- | --- |
| `NOAHDRIVE_PASSWORT` | your own management password, at least 8 characters |
| `NOAHDRIVE_AKTUALISIEREN` | `täglich` (daily, default), `wöchentlich` (weekly), `monatlich` (monthly) or `aus` (off) |
| `NOAHDRIVE_UHRZEIT` | time of the check, default `03:00` |
| `NOAHDRIVE_PORT` | a different port; the next one up serves content. Publish both with `-p`, same number inside and outside |
| `NOAHDRIVE_HOSTS` | additional allowed host names, separated by commas |

**AI in the container:** the AI still runs in the browser, not in the container, and browsers only allow that on `localhost`. If NoahDrive runs on a Raspberry Pi, first run `ssh -L 8480:localhost:8480 -L 8481:localhost:8481 USER@raspberrypi.local` on your PC, then open `http://localhost:8480`. While that window stays open and signed in, the PC also answers questions from phones. The container cannot write USB sticks.

## Good to know

- The translations were made by machine and have not been checked by native speakers. The calendar applies to Central Europe only.
- Menus outside the guides and the assistant are in German only for now.
- NoahDrive has only been tested on Linux so far. Reports from Windows and macOS are welcome.
- The AI makes mistakes. Without a matching archive it also makes things up. For medical or dangerous matters, always check the source.
- Anyone on the same Wi-Fi can read everything on the stick. On networks you don't trust, turn sharing off under "Stick".
- The Linux section completely erases the target stick.

## Building it yourself

You need Go (see `go.mod` for the version) and Bash.

```sh
go test .
bash bauen.sh
```

The finished package ends up in `dist/NoahDrive`.

### Building the Docker image yourself

```sh
docker build --pull -t noahdrive .
```

On GitHub, [docker.yml](.github/workflows/docker.yml) rebuilds the image on every release and every Monday and pushes it to Docker Hub. Go with its web server, the base image, the Go libraries and the interface components are taken in their newest versions, for the components within the same major version. Before anything goes online, a real browser checks maps, PDF and AI. If a new version fails, the previous one stays in. After 60 days without changes to the repository, GitHub pauses the Monday run. You can switch it back on under "Actions".

## License and sources

The sources of the guides are listed in [QUELLEN.md](QUELLEN.md#english). NoahDrive is licensed under the GPL 3, see `LICENSE`. Third-party material has its own terms:

- Licenses of the bundled libraries are in `lizenzen/`. The finished package also contains those of the Go modules.
- The two manuals in `handbuecher/` are works of US government agencies and are not covered by NoahDrive's license.
- Archives, maps (© OpenStreetMap contributors, ODbL), AI models (Qwen3.5, Apache 2.0) and the booklets by DGUV and BBK are not included. The program downloads them from their providers on request.

NoahDrive is an independent project and is not affiliated with Kiwix, Wikimedia or any of the agencies mentioned.
