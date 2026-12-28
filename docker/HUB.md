# NoahDrive

**Deutsch** | English below

> **Keine Haftung. Nutzung auf eigene Gefahr.**
>
> NoahDrive ist ein privates, kostenloses Projekt. Der Autor übernimmt keine Verantwortung und keine Haftung für Schäden, die durch die Nutzung entstehen, soweit das Gesetz dies zulässt. Die Ratgeber fassen öffentlich zugängliche Dokumente zusammen, die in jedem Ratgeber verlinkt sind. Themen ohne öffentliche Quelle sind dort genannt. Keine Fachstelle und kein Arzt hat die Texte geprüft, sie können Fehler enthalten. Sie ersetzen keinen Arzt, keinen Erste-Hilfe-Kurs und keinen Fachbetrieb. Prüfe Angaben immer an der Quelle. Im Notfall rufe 112.

Offline-Bibliothek für zu Hause: Wikipedia und Medizinwissen von Kiwix, Karten von OpenStreetMap, 20 Ratgeber mit Zeichnungen in neun Sprachen, eigene Dateien und ein KI-Assistent, der im Browser rechnet. Nach dem einmaligen Laden geht alles ohne Internet.

Das Image läuft auf PCs mit Intel oder AMD und auf dem Raspberry Pi 3, 4, 5 und Zero 2 W mit 64-Bit-System. Du brauchst [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  DEIN-DOCKER-NAME/noahdrive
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

Quellcode, Quellen der Ratgeber und Lizenz (GPL 3): https://github.com/cars1011/noahdrive

---

# English

> **No liability. Use at your own risk.**
>
> NoahDrive is a private, free project. The author accepts no responsibility and no liability for damage resulting from its use, as far as the law allows. The guides summarise publicly available documents, which are linked in each guide. Topics without a public source are named there. No doctor or professional body has reviewed the texts, and they may contain errors. They do not replace a doctor, a first aid course or a qualified tradesperson. Always check the source. In an emergency, call 112 (Europe) or your local number.

An offline library for your home: Wikipedia and medical knowledge from Kiwix, maps from OpenStreetMap, 20 illustrated guides in nine languages, your own files and an AI assistant that runs in the browser. Once downloaded, everything works without internet. Menus outside the guides and the assistant are in German.

The image runs on Intel or AMD PCs and on the Raspberry Pi 3, 4, 5 and Zero 2 W with a 64-bit system. You need [Docker](https://docs.docker.com/engine/install/).

```sh
docker run -d --name noahdrive --restart unless-stopped \
  -p 8480:8480 -p 8481:8481 \
  -v noahdrive:/daten -e TZ=Europe/Berlin \
  DEIN-DOCKER-NAME/noahdrive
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

Source code, sources of the guides and license (GPL 3): https://github.com/cars1011/noahdrive
