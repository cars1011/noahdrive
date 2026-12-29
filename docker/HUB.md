# NoahDrive

**Deutsch** | English below

> **Keine Haftung. Nutzung auf eigene Gefahr.**
>
> NoahDrive ist ein privates, kostenloses Projekt. Der Autor übernimmt keine Verantwortung und keine Haftung für Schäden, die durch die Nutzung entstehen, soweit das Gesetz dies zulässt. Die Ratgeber fassen öffentlich zugängliche Dokumente zusammen, die in jedem Ratgeber verlinkt sind. Themen ohne öffentliche Quelle sind dort genannt. Keine Fachstelle und kein Arzt hat die Texte geprüft, sie können Fehler enthalten. Sie ersetzen keinen Arzt, keinen Erste-Hilfe-Kurs und keinen Fachbetrieb. Prüfe Angaben immer an der Quelle. Im Notfall rufe 112.

Offline-Bibliothek für zu Hause: Wikipedia und Medizinwissen von Kiwix, Karten von OpenStreetMap, 23 Ratgeber mit Zeichnungen in neun Sprachen, eigene Dateien und ein KI-Assistent, der im Browser rechnet. Nach dem einmaligen Laden geht alles ohne Internet. [Alle Funktionen und die Version für den USB-Stick](https://github.com/cars1011/noahdrive#alle-funktionen)

Das Image läuft auf PCs mit Intel oder AMD und auf dem Raspberry Pi 3, 4, 5 und Zero 2 W mit 64-Bit-System. Du brauchst [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  DEIN-DOCKER-NAME/noahdrive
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

Quellcode, Quellen der Ratgeber und Lizenz (GPL 3): https://github.com/cars1011/noahdrive

---

# English

> **No liability. Use at your own risk.**
>
> NoahDrive is a private, free project. The author accepts no responsibility and no liability for damage resulting from its use, as far as the law allows. The guides summarise publicly available documents, which are linked in each guide. Topics without a public source are named there. No doctor or professional body has reviewed the texts, and they may contain errors. They do not replace a doctor, a first aid course or a qualified tradesperson. Always check the source. In an emergency, call 112 (Europe) or your local number.

An offline library for your home: Wikipedia and medical knowledge from Kiwix, maps from OpenStreetMap, 23 illustrated guides in nine languages, your own files and an AI assistant that runs in the browser. Once downloaded, everything works without internet. Menus outside the guides and the assistant are in German. [All features and the version for USB sticks](https://github.com/cars1011/noahdrive#all-features)

The image runs on Intel or AMD PCs and on the Raspberry Pi 3, 4, 5 and Zero 2 W with a 64-bit system. You need [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  DEIN-DOCKER-NAME/noahdrive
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

Source code, sources of the guides and license (GPL 3): https://github.com/cars1011/noahdrive
