# PLC Værktøjer

Et lille Windows-program til PLC-faget på Teknika (maskinmester, 5. semester). Det tegner:

- **Funktionsdiagrammer**: tidsdiagrammer med inputs, outputs, steps og transitioner
- **Styrestrømsskemaer**: PLC-moduler med kontakter, følere og aktuatorer på klemmerne

Begge dele gemmes i én projektfil (`.plc`) og kan gemmes som PNG-billeder, som du sætter ind i Word.

100% vibe coded program til PLC.

## ⬇ Download

**[Hent nyeste version (PLC-Vaerktoejer.exe)](https://github.com/Spangsberg-teknika/PLC-Vaerktoejer/releases/latest/download/PLC-Vaerktoejer.exe)**

Du kan også se alle versioner og hvad der er nyt under [Releases](https://github.com/Spangsberg-teknika/PLC-Vaerktoejer/releases).

1. Hent filen, og læg den fx på skrivebordet. Du kan omdøbe den til `PLC Værktøjer.exe`, hvis du vil.
2. Dobbeltklik for at starte. Programmet skal ikke installeres.
3. **Første gang** viser Windows måske en blå boks: *"Windows protected your PC"*. Det sker, fordi programmet ikke er købt-signeret. Tryk **More info**, og derefter **Run anyway**.

Programmet holder sig selv opdateret. Når der kommer en ny version, får du en popup ved start, og så trykker du **Opdatér nu**.

Kræver Windows 10 eller 11. Programmet bruger *Microsoft Edge WebView2*, som følger med Windows.

## Hvad gemmer programmet?

- Dine projekter gemmes, hvor du selv vælger (`.plc`-filer).
- Programmet gemmer også dit seneste arbejde og listen over seneste projekter i `%APPDATA%\PLC-Vaerktoejer`.
- Det eneste, programmet henter fra internettet, er opdateringer fra denne side.

## For udviklere

Kildekoden ligger her:

- `src/`: selve siderne (HTML/CSS/JS)
- `app/`: Windows-programmet i Go, med vindue (WebView2), gem/åbn og opdatering

Byg med Go 1.22 eller nyere:

```sh
GOPROXY=direct GOSUMDB=off GOFLAGS=-mod=mod ./build.sh
```

En ny version udgives som en GitHub-release med tagget `v<version>` (fx `v3.2`) og to filer:

- `PLC-Vaerktoejer.exe`
- `version.json` med `app`, `version`, `date`, `exe`, `sha256` og `notes`

Programmet tjekker `releases/latest/download/version.json` og henter exe'en fra den præcise version. Bagefter kontrollerer det SHA-256, før den gamle exe bliver byttet ud.
