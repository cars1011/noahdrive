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

**NoahDrive gibt es in zwei Versionen:**

| Version | Wofür | Hier bekommst du sie |
| --- | --- | --- |
| **USB-Stick** | zum Mitnehmen, für Windows, macOS und Linux | [NoahDrive.zip herunterladen](../../releases/latest), dann [loslegen](#loslegen) |
| **Docker-Image** | dauerhaft im Heimnetz, auf PC oder Raspberry Pi | [NoahDrive auf Docker Hub](https://hub.docker.com/r/usernahme/noahdrive), dann [einrichten](#mit-docker-auf-pc-oder-raspberry-pi) |

![Der Ratgeber „Erste Hilfe“ in NoahDrive](docs/ratgeber-de.png)

## Alle Funktionen

**Lesen und finden**
- **Nachschlagewerke:** Wikipedia (nur Einleitungen, ohne oder mit Bildern), WikiMed, Wikivoyage, Wikibooks, iFixit und der ganze Katalog von Kiwix
- **Suche** über Artikeltitel, Ratgeber, Dateinamen und den Text deiner PDFs
- **Lesezeichen** und ein Knopf für einen zufälligen Artikel
- **Eigene Dateien:** PDFs, Bilder und Notizen liegen neben den Archiven auf dem Stick.
- **Handbücher:** US Army Survival Manual (gekürzt) und FEMA „Are You Ready?“ sind dabei. Erste-Hilfe-Hefte der DGUV und Vorsorge-Hefte des BBK lädt das Programm beim Herausgeber, den BBK-Ratgeber auch in Leichter Sprache, Gebärdensprache und acht Fremdsprachen.

**Hilfe im Notfall**
- **Notfallknopf:** führt von der Startseite direkt zu den wichtigsten Handgriffen, etwa bei Atemstillstand, starker Blutung, Feuer oder Geburt
- **23 Ratgeber mit Zeichnungen, auch zum Drucken:** Erste Hilfe, Rettung und Transport, Notgepäck, Gefahren zu Hause, Wasser, Notsignale, Feuer und Unterschlupf, Orientierung, unterwegs zu Fuß, Knoten, Garten, Einwecken, Marmelade, Brot, Herd und Ofen, Lebensmittelvorrat und Kochen ohne Strom, Solarstrom, Heilpflanzen, Geburt und Baby, Medikamente und Pflege, Hausmittel, Fallen, Tiere
- **Hilfe bei Suizidgedanken** mit Telefonnummern
- **Aussaat- und Erntekalender** für Mitteleuropa
- **Neun Sprachen:** Deutsch, Englisch, Spanisch, Französisch, Türkisch, Ukrainisch, Arabisch, Hindi und Chinesisch. Eigene Ratgeber kannst du ergänzen.

**KI-Assistent**
- läuft im Browser auf deinem Rechner, ohne Cloud und ohne API
- schlägt in Ratgebern, Archiven und PDFs nach und zeigt die Quellen
- antwortet in der Sprache der Frage, in denselben neun Sprachen
- zeigt bei Gesundheit und Gefahr den Wortlaut der Quelle statt eigener Sätze
- findet auch ohne KI-Modell die passenden Stellen aus den Ratgebern
- drei Modelle zur Wahl, passend zur Leistung des Rechners. Handys im selben Netz können mitfragen.

**Karten**
- Karten von OpenStreetMap für Bundesländer, Deutschland, Österreich, die Schweiz, Europa, die Welt oder einen eigenen Ausschnitt
- vier Detailstufen, Suche nach Orten und Koordinaten

**Laden und aktuell halten**
- fertige Pakete für Sticks mit 16, 32, 64 und 128 GB
- unterbrochene Downloads gehen an derselben Stelle weiter
- alle Inhalte zusammen aktualisieren. Die alte Fassung bleibt, bis die neue geladen und geprüft ist.

**Teilen**
- **Handy und Tablet:** Zugriff über dasselbe WLAN per QR-Code, ohne App. Die Freigabe lässt sich abschalten.
- **Weitergeben:** ohne Internet einen weiteren USB-Stick mit deinen geladenen Inhalten erstellen, direkt oder über das Netz

**Linux**
- Linux Mint, Ubuntu, Lubuntu, Debian, Fedora und Arch laden und einen startfähigen Stick erstellen, als Livesystem oder zur Installation
- ganze Paketquellen mitnehmen und Programme ohne Internet installieren

**Nur in der Docker-Version**
- Dauerbetrieb für alle Geräte im Heimnetz, lesen ohne Anmeldung, verwalten mit oder ohne Passwort
- automatische Suche nach neuen Inhalten: täglich, wöchentlich, monatlich oder aus
- Startfähige Linux-Sticks schreibt nur die Stick-Version.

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

Das fertige Image liegt auf [Docker Hub](https://hub.docker.com/r/usernahme/noahdrive). Es läuft auf PCs mit Intel oder AMD und auf dem Raspberry Pi 3, 4, 5 und Zero 2 W mit 64-Bit-System. Du brauchst [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  usernahme/noahdrive
docker logs noahdrive
```

**1. Öffnen:** Tippe im Browser `http://ADRESSE-DES-GERÄTS:8480` ein, am selben Rechner `http://localhost:8480`. Die Adresse eines Raspberry Pi zeigt dort `hostname -I`, oft geht auch `http://raspberrypi.local:8480`.

**2. Passwort:** Lesen kann jeder im Netz ohne Passwort. Zum Laden, Aktualisieren und Löschen meldest du dich unter „Speicher“ an. Das Passwort steht in der Ausgabe von `docker logs noahdrive` in der Zeile „Passwort zum Verwalten“. Mit `-e NOAHDRIVE_PASSWORT=…` legst du ein eigenes fest, mit `-e NOAHDRIVE_OHNE_PASSWORT=ja` schaltest du es ab. Dann kann jeder im Netz Inhalte laden und löschen.

**3. Inhalte laden:** Wähle unter „Inhalte laden“ ein Paket, das auf deinen Speicher passt.

**Die zwei Ports:** `8480` ist die Adresse, die du öffnest. `8481` liefert der Oberfläche nur die Inhalte, etwa Wikipedia-Seiten. Gib beide mit `-p` frei, sonst bleiben Artikel leer. Gib sie nicht ins Internet frei.

**Inhalte aktuell halten:** NoahDrive sucht jede Nacht um 3 Uhr nach neuen Fassungen von allem, was du geladen hast, und lädt sie. Die alte Fassung verschwindet erst, wenn die neue vollständig geladen und geprüft ist. So lange braucht beides Platz. Den Abstand änderst du unter „Inhalte laden“, „Aktualisieren“.

**Programm aktuell halten:** neues Image holen und Container neu anlegen. Die Inhalte bleiben erhalten. Mit der Datei [compose.yaml](https://github.com/cars1011/noahdrive/blob/main/compose.yaml) geht das so:

```sh
docker compose pull && docker compose up -d
```

**Eigene Festplatte statt Docker-Speicher:** Ersetze `-v noahdrive:/daten` durch `-v /mnt/platte/NoahDrive:/daten`. Die Rechte richtet NoahDrive beim Start selbst ein: Es benutzt den Ordner als dessen Besitzer und läuft danach ohne Root-Rechte. Auch der NoahDrive-Ordner auf einem USB-Stick lässt sich so einbinden.

| Einstellung | Bedeutung |
| --- | --- |
| `NOAHDRIVE_PASSWORT` | eigenes Passwort zum Verwalten, mindestens 8 Zeichen |
| `NOAHDRIVE_OHNE_PASSWORT` | `ja`: Verwalten ohne Passwort, für jeden im Netz |
| `NOAHDRIVE_AKTUALISIEREN` | `täglich` (Standard), `wöchentlich`, `monatlich` oder `aus` |
| `NOAHDRIVE_UHRZEIT` | Uhrzeit der Suche, Standard `03:00` |
| `NOAHDRIVE_PORT` | anderer Port, der nächste gilt für Inhalte. Beide mit `-p` freigeben, innen und außen gleich |
| `NOAHDRIVE_HOSTS` | weitere erlaubte Rechnernamen, mit Komma getrennt |

**NoahDrive weitergeben:** Öffne die Oberfläche an einem Rechner mit USB-Anschluss und wähle unter „Speicher“ den Punkt „NoahDrive weitergeben“. Du lädst dort das Programm (etwa 100 MB) und kopierst es auf einen USB-Stick. Vom Stick gestartet, holt es die Inhalte über das Netz von deinem Container, ganz ohne Internet. Beide Geräte müssen dafür im selben Netz sein.

**KI im Container:** Die KI rechnet weiter im Browser, nicht im Container. Browser erlauben das nur unter `localhost`. Läuft NoahDrive auf einem Raspberry Pi, öffne am PC zuerst `ssh -L 8480:localhost:8480 -L 8481:localhost:8481 BENUTZER@raspberrypi.local` und dann `http://localhost:8480`. Bleibt das Fenster angemeldet offen, beantwortet der PC auch Fragen von Handys. Direkt auf einen USB-Stick schreiben kann der Container nicht.

**Wenn etwas nicht klappt**

| Meldung | Lösung |
| --- | --- |
| „404 page not found“ | Du hast Port 8481 geöffnet. Nimm 8480. Ab Version 0.11 leitet NoahDrive selbst weiter. |
| „Der Ordner /daten ist für NoahDrive nicht beschreibbar“ | Hole das neueste Image. In einer eigenen compose.yaml mit `cap_drop` brauchst du auch die Zeile `cap_add` aus der [Vorlage](https://github.com/cars1011/noahdrive/blob/main/compose.yaml). |
| Artikel bleiben leer | Port 8481 ist nicht freigegeben. |
| „Unzulässiger Host“ | Öffne NoahDrive über die IP-Adresse oder trage den Namen in `NOAHDRIVE_HOSTS` ein. |

## Wichtig zu wissen

- Die Übersetzungen sind maschinell erstellt und nicht von Muttersprachlern geprüft. Der Kalender gilt nur für Mitteleuropa.
- Die Menüs außerhalb von Ratgebern und Assistent gibt es bisher nur auf Deutsch.
- Getestet ist NoahDrive bisher nur unter Linux. Berichte zu Windows und macOS sind willkommen. Das Beschreiben von USB-Sticks lief bisher nur mit nachgebildeten Laufwerken.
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

**NoahDrive comes in two versions:**

| Version | What for | Get it here |
| --- | --- | --- |
| **USB stick** | to take with you, for Windows, macOS and Linux | [Download NoahDrive.zip](../../releases/latest), then [get started](#getting-started) |
| **Docker image** | always on in your home network, on a PC or Raspberry Pi | [NoahDrive on Docker Hub](https://hub.docker.com/r/usernahme/noahdrive), then [set it up](#with-docker-on-a-pc-or-raspberry-pi) |

![The guides in NoahDrive](docs/guides-en.png)

## All features

**Read and find**
- **Reference works:** Wikipedia (introductions only, without or with pictures), WikiMed, Wikivoyage, Wikibooks, iFixit and the whole Kiwix catalogue
- **Search** across article titles, guides, file names and the text of your PDFs
- **Bookmarks** and a button for a random article
- **Your own files:** PDFs, pictures and notes sit next to the archives on the stick.
- **Manuals:** the US Army Survival Manual (abridged) and FEMA's "Are You Ready?" are included. The program downloads German first aid booklets (DGUV) and civil protection booklets (BBK) from their publishers. The BBK guide also comes in easy German, German Sign Language and eight foreign languages, including English.

**Help in an emergency**
- **Emergency button:** leads from the start page straight to the most important steps, for example when someone is not breathing, for heavy bleeding, fire or childbirth
- **23 illustrated guides, printable too:** first aid, rescue and transport, emergency bag, dangers at home, water, distress signals, fire and shelter, finding your way, travelling on foot, knots, gardening, canning, jam, bread, stove and oven, food supplies and cooking without power, solar power, medicinal plants, birth and baby, medication and care, home remedies, traps, animals
- **Help for suicidal thoughts** with phone numbers
- **Sowing and harvest calendar** for Central Europe
- **Nine languages:** German, English, Spanish, French, Turkish, Ukrainian, Arabic, Hindi and Chinese. You can add your own guides.

**AI assistant**
- runs in the browser on your computer, with no cloud and no API
- looks things up in guides, archives and PDFs and shows its sources
- replies in the language of the question, in the same nine languages
- for health and danger, shows the wording of the source instead of its own sentences
- finds the matching passages in the guides even without an AI model
- three models to choose from, depending on how powerful your computer is. Phones on the same network can ask questions too.

**Maps**
- OpenStreetMap maps of German states, Germany, Austria, Switzerland, Europe, the world or an area of your choice
- four levels of detail, search for places and coordinates

**Download and keep up to date**
- ready-made bundles for 16, 32, 64 and 128 GB sticks
- interrupted downloads continue where they stopped
- update all content together. The old version stays until the new one is downloaded and checked.

**Share**
- **Phones and tablets:** access over the same Wi-Fi with a QR code, no app needed. You can switch sharing off.
- **Pass it on:** create another USB stick with your downloaded content, without internet, directly or over the network

**Linux**
- download Linux Mint, Ubuntu, Lubuntu, Debian, Fedora and Arch and create a bootable stick, as a live system or for installation
- take whole package repositories along and install software without internet

**Only in the Docker version**
- always on for every device in your home network, reading without signing in, managing with or without a password
- automatic search for new content: daily, weekly, monthly or off
- Only the stick version can write bootable Linux sticks.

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

The ready-made image is on [Docker Hub](https://hub.docker.com/r/usernahme/noahdrive). It runs on Intel or AMD PCs and on the Raspberry Pi 3, 4, 5 and Zero 2 W with a 64-bit system. You need [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  usernahme/noahdrive
docker logs noahdrive
```

**1. Open it:** enter `http://DEVICE-ADDRESS:8480` in your browser, or `http://localhost:8480` on the same computer. On a Raspberry Pi, `hostname -I` shows its address; `http://raspberrypi.local:8480` often works too.

**2. Password:** anyone on the network can read without a password. To download, update or delete content, sign in under "Speicher" (storage). The password is in the output of `docker logs noahdrive`, on the line "Passwort zum Verwalten". Set your own with `-e NOAHDRIVE_PASSWORT=…`, or turn it off with `-e NOAHDRIVE_OHNE_PASSWORT=ja`. Anyone on the network can then download and delete content.

**3. Load content:** under "Inhalte laden" (load content), pick a bundle that fits your storage.

**The two ports:** `8480` is the address you open. `8481` only delivers content to the interface, such as Wikipedia pages. Publish both with `-p`, otherwise articles stay blank. Do not expose them to the internet.

**Keeping content current:** every night at 3 a.m. NoahDrive looks for new editions of everything you have downloaded and fetches them. The old edition is only removed once the new one is complete and verified, so both need space until then. Change the interval under "Inhalte laden", "Aktualisieren".

**Keeping the program current:** pull the new image and recreate the container. Your content stays. With [compose.yaml](https://github.com/cars1011/noahdrive/blob/main/compose.yaml):

```sh
docker compose pull && docker compose up -d
```

**Your own disk instead of Docker storage:** replace `-v noahdrive:/daten` with `-v /mnt/disk/NoahDrive:/daten`. NoahDrive sets up the permissions itself when it starts: it uses the folder as its owner and then runs without root rights. The NoahDrive folder on a USB stick can be mounted the same way.

| Setting | Meaning |
| --- | --- |
| `NOAHDRIVE_PASSWORT` | your own management password, at least 8 characters |
| `NOAHDRIVE_OHNE_PASSWORT` | `ja` (yes): manage without a password, for anyone on the network |
| `NOAHDRIVE_AKTUALISIEREN` | `täglich` (daily, default), `wöchentlich` (weekly), `monatlich` (monthly) or `aus` (off) |
| `NOAHDRIVE_UHRZEIT` | time of the check, default `03:00` |
| `NOAHDRIVE_PORT` | a different port; the next one up serves content. Publish both with `-p`, same number inside and outside |
| `NOAHDRIVE_HOSTS` | additional allowed host names, separated by commas |

**Pass NoahDrive on:** open the interface on a computer with a USB port and choose "NoahDrive weitergeben" (pass NoahDrive on) under "Speicher" (storage). You download the program (about 100 MB) and copy it to a USB stick. Started from the stick, it fetches the content from your container over the local network, without internet. Both devices must be on the same network.

**AI in the container:** the AI still runs in the browser, not in the container, and browsers only allow that on `localhost`. If NoahDrive runs on a Raspberry Pi, first run `ssh -L 8480:localhost:8480 -L 8481:localhost:8481 USER@raspberrypi.local` on your PC, then open `http://localhost:8480`. While that window stays open and signed in, the PC also answers questions from phones. The container cannot write to a USB stick directly.

**If something goes wrong**

| Message | Solution |
| --- | --- |
| "404 page not found" | You opened port 8481. Use 8480. From version 0.11 on, NoahDrive redirects by itself. |
| "Der Ordner /daten ist für NoahDrive nicht beschreibbar" (folder not writable) | Pull the newest image. In your own compose.yaml with `cap_drop` you also need the `cap_add` line from the [template](https://github.com/cars1011/noahdrive/blob/main/compose.yaml). |
| Articles stay blank | Port 8481 is not published. |
| "Unzulässiger Host" (host not allowed) | Open NoahDrive by its IP address or add the name to `NOAHDRIVE_HOSTS`. |

## Good to know

- The translations were made by machine and have not been checked by native speakers. The calendar applies to Central Europe only.
- Menus outside the guides and the assistant are in German only for now.
- NoahDrive has only been tested on Linux so far. Reports from Windows and macOS are welcome. Writing USB sticks has so far only been tried with simulated drives.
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
