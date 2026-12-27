package app

// helpDE: die deutsche Hilfe (gleiche Themen und Auszeichnung wie helpEN).
var helpDE = []helpTopic{
	{id: "start", group: "Erste Schritte", title: "Willkommen", body: `
# Willkommen bei C64 TopDown GM

**C64 TopDown GM** baut komplette **Draufsicht-Spiele für den Commodore 64**. Du bringst eine Karte aus CharPad und Sprites mit (oder malst sie in den eingebauten Editoren), setzt Mauern, Gegner, Story-Punkte, Türen und Pickups auf die Karte, wählst HUD, Sounds, Bilder und Musik – und bekommst ein fertiges C64-Programm (**.prg**) samt **ACME-Quelltext** (.asm).

Die Karte scrollt nicht: Das Spiel zeigt sie **Raum für Raum** (Flip-Screen). Erreicht der Spieler den Rand eines Raums, erscheint der nächste Kartenabschnitt.

## Der schnellste Einstieg

Das Tutorial baut das Spiel „PIXEL QUEST“ mit sechs Räumen Schritt für Schritt und zeigt dabei jede Funktion. Es markiert bei jedem Schritt die Stelle auf dem Bildschirm, hakt erledigte Schritte ab und kann jeden Schritt für dich erledigen.

> Wie geht dies oder das? **F12** öffnet die **Kurzanleitungen**: 29 kleine Anleitungen mit bewegten Bildern. Das Fenster bleibt beim Arbeiten offen. Das Film-Symbol in der Überschrift eines Bereichs öffnet die Anleitung dazu.

@tutorial

## Hires oder Multicolor

Ein neues Spiel beginnt mit einer Wahl (beim Start des Programms und mit **Datei → Neu**): **Hires** oder **Multicolor**, die **HUD-Position** und die Größe der Karte in **Räumen**. Modus und HUD-Position bleiben für dieses Spiel fest.

Eine **Vorlage** füllt das neue Spiel sofort: **Leer** (nichts), **Abenteuer** (Dorf, Story-Figur, Schlüssel und verschlossene Tür), **Action** (Gegner, die in Mustern schießen, ein Boss, Highscores) oder **Labyrinth** (kein Schießen, patrouillierende Wächter, Schalter, Tore, Speicherpunkte). Alle Vorlagen nutzen die Grafik des Tutorials, im Modus des Spiels.

**Softscrolling** (HUD oben oder unten): Die Karte bewegt sich weich mit dem Spieler.
-> scroll | Softscrolling

-> modes | Hires und Multicolor

## Ein Spiel in zehn Schritten

- **Karte**: Datei → Karte laden (CharPad .ctm).
- **Mauern und tödliche Felder**: Zelle auswählen, „Alles Mauern“ / „Alles tödlich“.
- **Start 1**: hier beginnt das Spiel.
- **Testen** mit F5 – jederzeit.
- **Sprites** und **Figuren**: Spieler, 5 Gegnerarten, Schüsse.
- **Gegner** mit Verhalten auf die Karte.
- **Story-Punkte**, Dialoge und Türen.
- **HUD**: Energie, Leben, Punkte, Story-Punkt.
- **Sounds, Bilder, Musik**.
- **Speichern** (.c64game) und **exportieren** (.prg, .asm).

-> map | Die Karte
-> actions | Die Aktions-Ebene
-> sprites | Sprites und Figuren
-> enemies | Gegner-Verhalten
-> story | Story und Dialoge
-> hud | Das HUD
-> media | Sounds, Bilder, Musik
-> sounds | Sound-Generator
-> test | Testen und Export
-> modes | Hires und Multicolor
-> screen | Der Bildschirm
-> info | Info: Version und Danksagungen
`},
	{id: "tutorial", title: "Das Tutorial", body: `
# Das interaktive Tutorial

Das Tutorial baut **PIXEL QUEST**: einen Helden, sechs Räume (Dorf, Wald, See, Ruinen, Verlies, Halle des Schlüssels), fünf Gegnerarten, vier Story-Punkte mit Dialogen, zwei Türen, zwei Portale, Pickups, ein HUD, Titelbilder und Sounds. Dabei nutzt es jede Funktion des Programms, auch den Sprite-, Zeichen- und PETSCII-Editor, Test, Speichern und Export.

@tutorial

## So funktioniert es

- Ein Fenster über der Karte zeigt den Schritt: worum es geht und was zu tun ist. Verschiebe es an der Titelleiste; **–** klappt es ein, **×** schließt es.
- Die Stelle zum Klicken ist mit einem blinkenden Rahmen **markiert**: ein Knopf, ein Abschnitt einer Seitenleiste (er öffnet und scrollt sich von selbst) oder Zellen der Karte (die Karte fährt dorthin).
- Hast du den Schritt erledigt, steht dort **Geschafft!** und „Weiter“ leuchtet. Du kannst jederzeit vor und zurück.
- **Zeig es mir** erledigt den Schritt für dich – praktisch bei langen Arbeiten wie allen Mauern.
- Das Tutorial merkt sich den Schritt. Schließe es, wann du willst; **Hilfe → Tutorial** macht dort weiter.
- Es gibt zwei Tutorials mit denselben Schritten: **Hilfe → Tutorial von vorn: Hires-Spiel** und **… Multicolor-Spiel**. Das Multicolor-Tutorial nutzt Multicolor-Zeichen und Multicolor-Sprites und hat zwei zusätzliche Schritte dazu. Auch das Willkommensfenster beim ersten Start fragt nach dem Modus.

> Das Tutorial beginnt mit einem **neuen Spiel**. Hat dein aktuelles Spiel Änderungen, wirst du vorher gefragt, ob du es speichern willst.

## Die Grafiken

Alle Grafiken von PIXEL QUEST wurden für C64 TopDown GM gezeichnet: 16 × 16-Kacheln (je 2 × 2 C64-Zeichen, Hires oder Multicolor) und Figuren als Hires- oder Multicolor-Sprites. Du darfst sie frei in eigenen Spielen verwenden – ändere sie im Zeichen- und Sprite-Editor.
`},
	{id: "screen", title: "Der Bildschirm", body: `
# Der Bildschirm

## Menüleiste

**Datei** (neu, öffnen, speichern, Karte und Sprites laden, exportieren), **Bearbeiten** (rückgängig, wiederholen), **Ansicht** (Karte / Bildschirm mit HUD, Zoom, Test), **Werkzeuge** (Sprite-, Zeichen- und PETSCII-Editor) und **Hilfe**. Rechts: die Sprache (EN/DE), Hell/Dunkel und Hilfe. **Beenden** steht im Menü Datei. Die Titelleiste zeigt den Modus des Spiels (Hires / Multicolor).

## Zwei Ansichten

- **Karte und Aktionen (F2)**: die ganze Karte mit der **Aktions-Ebene** darüber. Gestrichelte Linien zeigen die Räume (Abschnitte). Farbige Buchstaben markieren Aktionen (S Start, G Ziel, E Gegner, * Story-Punkt, D Tür, + Energie, L Leben), Mauern sind schraffiert, tödliche Felder rot.
- **Bildschirm mit HUD (F3)**: ein Raum, wie der C64 ihn zeigt, mit HUD. Hier malst du das HUD und setzt seine Felder. „Gezeigter Abschnitt“ wählt den Raum.

## Seitenleisten

- **Links**: was du malst – die Aktionen und ihre Einstellungen (Kartenansicht) oder HUD-Position, Zeichen und Felder (HUD-Ansicht). Mit dem Auswahl-Werkzeug: die Einstellungen der gewählten Zelle und ihr Kartenzeichen.
- **Rechts**: das Spiel – Karte, Titel, Leben, Energie, Farben, Speicher, Sprites, Figuren, Story, Pickups und Türen, Sounds, Bilder und Musik, Test und Export.
- Jeder Abschnitt klappt per Klick auf seinen Titel ein und aus. Die Leisten scrollen mit dem Mausrad.

## Werkzeuge (ganz rechts)

= 1  Auswahl | Zelle anklicken: ihre Aktion ändern oder alle Zellen mit ihrem Zeichen zu Mauern / tödlich machen
= 2  Malen | die links gewählte Aktion malen (Mauern und tödliche Felder per Ziehen)
= 3  Radierer | Aktionen entfernen (auch rechte Maustaste)
= 4  Ränder | Rand eines Raums schließen oder öffnen: nahe am Rand klicken
= 5  Hand | Ansicht verschieben (auch mittlere Maustaste oder Leertaste + Ziehen)

Darunter: rückgängig, wiederholen, Sprite-/Zeichen-/PETSCII-/Map-Editor (F6, F7, F8, F9), Test (F5) und Hilfe.

## Bewegen

Mausrad scrollt hoch und runter, Umschalt + Mausrad seitwärts, Strg + Mausrad zoomt (auch + und −). Die Statuszeile zeigt die Zelle unter der Maus, ihren Raum und ihre Aktion.
`},
	{id: "map", group: "Ein Spiel bauen", title: "Die Karte", body: `
# Die Karte

## CharPad-Karten

**Datei → Karte laden (CharPad .ctm)** (oder der Knopf unter **Spiel**) liest ein **CharPad**-Projekt der Versionen 4, 5, 7 und 9 in **Hires** (eine Farbe pro Zeichen) oder **Multicolor** (Farben 8–15 machen ein Zeichen mehrfarbig; Multicolor 1 und 2 kommen aus der Datei). Eine Hires-Karte in einem Multicolor-Spiel behält Hires-Zeichen (Farben 8–15 werden zu 0–7); eine Multicolor-Karte in einem Hires-Spiel erscheint in Hires. Übernommen werden die Karte, die Zeichen und die Farbe jedes Zeichens. Blöcke (Tiles) werden in Zeichen aufgelöst.

- Das Spiel nutzt **einen Zeichensatz**: höchstens **256 verschiedene Zeichen** auf der Karte (235 mit HUD links oder rechts, weil Ziffern, Energiebalken und Herz dazukommen).
- Jedes Zeichen hat **seine eigene Farbe** (Farb-RAM); Hintergrund ($D021) und Rahmen stellst du unter **Spiel** ein.
- Das Aussehen der Zeichen änderst du jederzeit im **Zeichen-Editor** (F7), die Karte selbst malst du im **Map-Editor** (F9).
-> fonts | Zeichen-Editor

## Räume (Abschnitte)

Mit HUD oben oder unten ist ein Raum **40 × 20 Zeichen** groß, mit HUD links oder rechts **30 × 25**. Eine Karte von 120 × 40 Zeichen hat also 3 × 2 = sechs Räume. Höchstens **255 Räume**. Die HUD-Position – und damit die Größe der Räume – wählst du beim Anlegen des Spiels, zusammen mit der Zahl der Räume; der **Map-Editor** (F9) fügt später Räume hinzu oder entfernt sie. Eine importierte Karte wird auf ganze Räume aufgefüllt.
-> mapeditor | Map-Editor

- **Open World**: Der Spieler läuft an den Rändern von Raum zu Raum.
- **Geschlossene Ränder** (Rand-Werkzeug, 4) sind Wände zwischen Räumen; mit **Zielen** und **Starts** als Ausgängen baust du Level.
-> sections | Räume, Ränder und Level

## Farben

@palette
`},
	{id: "actions", title: "Die Aktions-Ebene", body: `
# Die Aktions-Ebene

Über der Karte liegt eine zweite Ebene: **eine Aktion pro Zelle**. Wähle links eine Aktion und klicke in die Karte (Malen, 2). Mauern und tödliche Felder lassen sich ziehen. Die rechte Maustaste oder der Radierer (3) entfernt. Mit **Auswahl (1)** klickst du eine Zelle an, um ihre Einstellungen zu ändern.

## Mauern und tödliche Felder aus einem Zeichen

Am schnellsten: **Auswahl (1)**, Zelle anklicken – links unter **Kartenzeichen $xx**: **Alles Mauern** oder **Alles tödlich** setzt die Aktion auf jede Zelle der Karte, die dieses Zeichen zeigt (Bäume, Wasser …). **Mauern und tödliche Felder dort entfernen** nimmt sie wieder weg. Zellen mit anderen Aktionen behalten sie.

## Die Aktionen

- **Mauer**: Spieler und Gegner kommen nicht darüber.
- **Tod**: Berührung kostet sofort ein Leben.
- **Start** (Nummer 1–32): Start 1 ist der Spielbeginn und der Ort, an den der Spieler nach einem verlorenen Leben zurückkehrt. **Zurück zu Ziel**: Wer diesen Start erneut betritt, kommt zurück zu diesem Ziel – so kann der Spieler in den Kartenteil zurück, aus dem er kam.
- **Ziel** (Nummer 1–32): **Führt zu Start** schickt den Spieler zu diesem Start (ein anderer Kartenteil, ein „Portal“). Ein Ziel mit Start **0** gewinnt das Spiel.
- **Gegner**: Startpunkt eines Gegners: Typ 1–5, Verhalten und **Tempo** (¼ bis 4 Pixel pro Bild in Viertelschritten; der niedrigste Wert „Art“ nimmt das Tempo seiner Art). Höchstens **6 Gegner pro Raum**; sie kommen zurück, wenn der Spieler den Raum wieder betritt.
-> enemies | Gegner-Verhalten
- **Story-Punkt** (1–100): wirkt nur direkt nach dem Story-Punkt davor. Er zeigt seinen Dialog und öffnet die Türen seiner Nummer.
-> story | Story und Dialoge
- **Tür**: eine Mauer, bis Story-Punkt x erreicht ist; dann zeigt sie das Zeichen „offene Tür“.
- **Extra-Energie** / **Extra-Leben**: einmal einsammelbar; danach zeigt die Zelle das unter **Pickups und Türen** gewählte Zeichen.
- **Schlüssel** (rot, blau, gelb), **Verschlossene Tür**, **Schalter** und **Tor** (Nummer 1–16), **Speicherpunkt**.
-> keyitems | Schlüssel, Schalter und Speicherpunkte

> Starts, Ziele, Gegner, Story-Punkte, Türen und Pickups zählen: **36 pro Raum** (Mauern und tödliche Felder zählen nicht).
`},
	{id: "sections", title: "Räume, Ränder und Level", body: `
# Räume, Ränder und Level

## Open World

Am Anfang sind alle Ränder zwischen den Räumen **offen**. Läuft der Spieler über den Bildschirmrand und gibt es auf dieser Seite einen Raum, erscheint er.

## Geschlossene Ränder

Das **Rand-Werkzeug (4)**: nahe am Rand eines Raums klicken. Eine **rote Linie** zeigt einen geschlossenen Rand – dort ist Schluss. Ein weiterer Klick öffnet ihn. Das Schließen gilt für beide Seiten (der Nachbarraum bekommt denselben Rand). Die äußeren Kartenränder sind immer geschlossen.

## Level mit Ausgängen

- Ein Level ist eine Gruppe von Räumen mit geschlossenen Rändern darum.
- Sein **Ausgang** ist ein **Ziel**, das zum **Start** des nächsten Levels führt.
- Ein Start mit **Zurück zu Ziel** lässt den Spieler zurück: Wer diesen Start betritt, kommt zum Ziel zurück.
- Ein Ziel mit Start **0** gewinnt das Spiel.

Im Tutorial ist die Halle des Schlüssels abgeschlossen; nur das Portal (Ziel 1 → Start 2) führt hinein, und Start 2 führt zurück zum Portal.
`},
	{id: "sprites", title: "Sprites und Figuren", body: `
# Sprites und Figuren

## Sprites

**Sprites → Laden …** liest **SpritePad** (.spd, .spr), **.c64sprites** (die Dateien des Sprite-Editors) und **rohe Sprites** (.bin, .raw, .prg: 64 Bytes pro Sprite, das 64. Byte enthält Multicolor-Flag und Farbe). **Hinzufügen …** hängt weitere an. Hires- und Multicolor-Sprites lassen sich mischen; Multicolor 1 und 2 teilen sich alle Sprites.

**Im Sprite-Editor malen … (F6)** öffnet den eingebauten Editor mit den Sprites des Spiels.
-> spritesed | Sprite-Editor

Das Spiel hat Platz für etwa **158 Sprites**, gespiegelte mitgezählt.

## Figuren

Unter **Spieler, Gegner, Schüsse** wählst du eine Figur, klickst eines der dort gezeigten Sprites an und dann einen Platz (oder erst den Platz, dann das Sprite; die Plätze zeigen die Sprites doppelt groß):

- Jede Richtung (hoch, hoch rechts, rechts, runter rechts, runter, runter links, links, hoch links, **Stillstand**) hat **3 Bilder**, gespielt **1 2 3 2**.
- Leere Plätze nehmen die Sprites einer anderen Richtung.
- **Spiegeln**: die linken Richtungen entstehen aus den rechten.
- **Tempo**: 1–3 Pixel pro Bild (die Vorgabe; jeder Gegner auf der Karte kann sein eigenes Tempo haben).
- Gegner haben zusätzlich **Name**, **nötige Treffer**, **Schaden** (Energie bei Berührung), **Punkte** und **schießt auf den Spieler**.
- **Schuss** und **Gegnerschuss**: bis zu 4 Sprites im Wechsel und das Tempo.

Ohne Sprites zeigt das Spiel Kreise.
`},
	{id: "enemies", title: "Gegner-Verhalten", body: `
# Gegner-Verhalten

Jeder Gegner auf der Karte hat einen **Typ** (1–5: Sprites, Tempo, Treffer, Schaden, Punkte, Schießen), ein **Verhalten** und ein eigenes **Tempo**:

- **Verfolgt den Spieler** – läuft auf den Spieler zu.
- **Läuft zufällig** – läuft in zufälligen Richtungen hin und her.
- **Läuft und wartet** – läuft zufällig und bleibt dann stehen, abwechselnd.
- **Flieht vor dem Spieler** – läuft weg.
- **Story (Dialog)** – steht still; Berührung wirkt wie sein **Story-Punkt** und zeigt dessen Dialog. Man kann ihn nicht abschießen – gut für einen Weisen, eine Wache oder einen Händler.

- **Patrouille links / rechts** und **Patrouille hoch / runter** – läuft geradeaus und kehrt an Wänden um: Wächter in Gängen.

Gegner vom Typ „schießt auf den Spieler“ feuern ab und zu Gegnerschüsse. Berührt der Spieler einen Gegner oder einen Gegnerschuss, kostet das Energie (er blinkt kurz und ist so lange unverwundbar).

## Schussmuster und Bosse

Für einen Gegnertyp, der schießt, wählt **Schüsse** das Muster (Klick für das nächste): **auf den Spieler**, ein **Fächer aus drei**, ein **Kreuz +** oder ein **Kreuz ×**. Bis zu 6 Gegnerschüsse fliegen gleichzeitig.

**Boss**: Hat ein Gegner dieses Typs nur noch die Hälfte seiner Treffer übrig, wird er wütend – er läuft doppelt so schnell und schießt dreimal so oft. Gib einem Boss viele **nötige Treffer**.
`},
	{id: "story", title: "Story und Dialoge", body: `
# Story und Dialoge

## Story-Punkte

Die Story ist eine Kette von Punkten **1 bis 100**. Ein Story-Punkt (auf der Karte oder eine Figur mit Verhalten „Story“) wirkt nur **direkt nach dem davor**: 2 nach 1, 3 nach 2 … Wird er erreicht,

- erscheint sein **Dialog**,
- gehen alle **Türen** seiner Nummer auf.

## Dialoge

Unter **Story und Dialoge** wählst du den Story-Punkt und tippst seinen Text. Lange Texte werden auf Seiten verteilt. **Feuer** zeigt die nächste Seite. **//** beginnt eine neue Seite. Buchstaben erscheinen als Großbuchstaben; ä ö ü ß werden zu AE OE UE SS.

## Position und Rahmen

Unter **Dialoge: Position und Rahmen** bestimmst du, wie Dialoge aussehen:

- **Position**: in der Mitte, oben oder unten mittig, eine der vier Ecken oder frei wählbar.
- **Breite** und **Höhe** des Kastens, Text **ab links** oder **mittig**.
- **Rahmen**: dünne Linie, runde Ecken, dicke Linie, Blöcke, Muster, Sterne, gefüllt oder ohne; dazu die Farben von Rahmen und Text.
- **Rahmen im PETSCII-Editor malen …** öffnet den Kasten zum freien Gestalten, Zeichen für Zeichen.

Die Vorschau zeigt den Dialog des gewählten Story-Punkts im Raum; **Groß auf dem Bildschirm zeigen** legt ihn über die Bildschirm-Ansicht (F3).

> Der Kasten liegt über dem Raum, solange im Zeichensatz des Spiels Platz für seine Buchstaben ist. Nutzt die Karte fast alle 256 Zeichen, sind die Zeilen neben dem Kasten leer, solange der Dialog zu sehen ist.

> Beim **Softscrolling** liegt der Kasten immer in der Mitte (37 × 7).

## Fragen

Beginnt die **letzte Zeile** oder die letzte Seite (nach **//**) eines Dialogs mit **?** (zum Beispiel „?WILL YOU HELP US“), stellt die letzte Seite eine Frage mit **YES** und **NO**: Joystick links / rechts wählt, Feuer antwortet. Nur **YES** zählt den Story-Punkt als erreicht und öffnet seine Türen; nach **NO** kann der Spieler wiederkommen und neu antworten.

## Türen

Eine **Tür** ist eine Mauer, solange sie zu ist. Zwei Angaben bestimmen das nach dem Stand der Story:

- **Öffnet**: ab diesem Story-Punkt. **0** heißt: Sie ist von Anfang an offen.
- **Schließt wieder**: ab diesem Story-Punkt ist sie wieder zu. **0** heißt: nie. So fällt eine Tür hinter dem Spieler zu.

Eine offene Türzelle zeigt das Zeichen „offene Tür“ (Pickups und Türen).

## Türen mit eigenen Bildern

Schöner wird sie als **Block**: Mache im **Map-Editor** (F9) einen Block mit 2 bis 8 Bildern und kreuze **Dieser Block ist eine Tür** an. Bild 1 ist die geschlossene Tür, das letzte Bild die offene, die dazwischen sind ihre Bewegung. Stemple ihn auf die Karte und male im Game Editor die Aktion **Tür** darauf – ein Klick füllt den ganzen Block. Das Gleiche geht mit **Tor** (Schalter) und **Verschlossene Tür** (Schlüssel).

Ein Tür-Block **ohne** Aktion geht von allein auf und zu, so lange, wie die Zeiten seiner Bilder sagen. Er schließt nie, solange der Spieler darin steht.
`},
	{id: "pickups", title: "Pickups und Türen", body: `
# Pickups und Türen

- **Extra-Energie** gibt die unter **Spiel** eingestellte Energie („Extra-Energie“).
- **Extra-Leben** gibt ein Leben.
- Beide gibt es **einmal**; danach zeigt die Zelle ein Ersatz-Zeichen.

Unter **Pickups und Türen** wählst du für **Extra-Energie**, **Extra-Leben** und die **offene Tür** das Zeichen und die Farbe, die die Zelle danach zeigt: Knopf anklicken, dann ein Zeichen der Liste – es übernimmt seine Farbe aus der Karte – und die Farbe nach Wunsch ändern.

> Tipp: Zeichne Pickups als einzelne Zeichen (8 × 8). Ein Pickup aus 2 × 2 Zeichen braucht auf jeder seiner Zellen eine Aktion.
`},
	{id: "keyitems", title: "Schlüssel, Schalter und Speicherpunkte", body: `
# Schlüssel, Schalter und Speicherpunkte

## Schlüssel und verschlossene Türen

- Ein **Schlüssel** hat eine Farbe: **rot**, **blau** oder **gelb**. Wer darüber läuft, hebt ihn auf; die Zelle zeigt danach das Extra-Energie-Zeichen.
- Eine **verschlossene Tür** derselben Farbe schiebt den Spieler zurück – außer er trägt einen Schlüssel ihrer Farbe. Dann wird der Schlüssel verbraucht, und alle Türzellen dieser Farbe im Raum gehen auf (sie zeigen das Zeichen der offenen Tür). Gegner und Schüsse kommen nie durch eine verschlossene Tür.
- Das HUD-Feld **Schlüssel** zeigt die Schlüssel, die der Spieler trägt (drei Zellen, in ihren Farben).

## Schalter und Tore

- Ein **Schalter** (Nummer 1–16): Wer darauf tritt, öffnet alle **Tore** mit seiner Nummer – auch in anderen Räumen. Bis dahin sind Tore Wände, danach zeigen sie das Zeichen der offenen Tür.
- Ein Schalter kann viele Tore öffnen; gut für Rätsel: „Der Schalter im Keller öffnet die Brücke.“

## Speicherpunkte

Wer über einen **Speicherpunkt** läuft, merkt ihn sich: Nach einem verlorenen Leben startet der Spieler dort (in seinem Raum), nicht an Start 1.
`},
	{id: "scroll", title: "Softscrolling", body: `
# Softscrolling

Mit **Softscrolling** bewegt sich die Karte weich mit dem Spieler in alle acht Richtungen, statt am Rand eines Raums das Bild zu wechseln. Einschalten im Dialog **Neues Spiel** oder später unter **Spiel → Softscrolling**. Es braucht das HUD **oben** oder **unten**.

## So sieht es aus

- Zwischen HUD und Spielfeld bleibt eine Zeile **schwarz**: Dort schaltet der Interrupt die Register um, damit nichts flackert.
- Das Spielfeld zeigt etwa **38 × 18½ Zeichen** der Karte auf einmal (eine Zeile weniger als ohne Scrollen; linker und rechter Rand verschwinden im 38-Spalten-Modus).
- Die Kamera folgt dem Spieler mit einer **Ruhezone** in der Mitte: Erst nahe am Rand der Zone bewegt sich die Karte.

## Räume bleiben

Die Karte besteht weiter aus Räumen: Gegner, Aktionen, Story-Punkte und die Melodie gehören wie bisher zu einem Raum. Die Gegner eines Raums erscheinen, wenn der Spieler ihn betritt. **Geschlossene Ränder** eines Raums sind Mauern in seinen Randzellen; der Rand der Karte ist eine Mauer.

## Speicher und Tempo

- Im Spiel liegen der aktuelle Raum und die 8 Räume rundherum entpackt im Speicher; die nächsten Räume werden im Hintergrund entpackt, während der Spieler läuft, damit nichts ruckelt. Das Spiel braucht etwa 13 KB mehr Speicher als ohne Scrollen (siehe Speicheranzeige).
- Alle 8 Pixel wandern die Farben des ganzen Spielfelds mit. Das kostet etwa ein halbes Bild Rechenzeit. Mit vielen Gegnern und einer großen Melodie kann das Spiel etwas langsamer werden; **Alle Zeichen in einer Farbe (schneller)** spart diese Arbeit (das Farb-RAM bleibt; in Multicolor hast du weiter die 3 gemeinsamen Farben).
- Mit dem HUD unten belegt eine Kopie des HUD ein paar Sprite-Plätze (139 Sprites statt 158).

Die **Prüfung vor dem Export** warnt vor Räumen mit mehr als 3 Gegnern.
`},
	{id: "rooms", title: "Raumübersicht", body: `
# Raumübersicht

**F4** (Ansicht → Raumübersicht …, oder der Raster-Knopf in der Werkzeugleiste) zeigt alle Räume als kleine Bilder, so wie das Spiel sie mit HUD zeigt.

- Klick wählt einen Raum, Doppelklick zeigt ihn auf der Karte.
- **Test ab hier** startet den Spieltest in diesem Raum.
- **Kopieren** und **Hier einfügen** legen einen Raum über einen anderen: Zeichen, Aktionen (ohne Starts und Ziele), Ränder und Melodie.
- **Tauschen mit …**, dann einen anderen Raum anklicken: Die beiden Räume tauschen die Plätze.
- **Melodie des Raums** (mit einer SID-Melodie): der Song, der startet, wenn der Spieler ihn betritt.

Solange die Maus über der Karte ist, kennt der Game Editor den **Raum unter der Maus** – Umschalt+F5 startet den Test dort.

## Alle Editoren laufen mit

Sprite-, Zeichen- und Map-Editor arbeiten direkt am Spiel: Jede Änderung erscheint sofort im Game Editor, ohne Speichern oder Nachfrage.
`},
	{id: "hud", title: "Das HUD", body: `
# Das HUD

Drücke **F3** (Bildschirm mit HUD). Die **HUD-Position** wird beim Anlegen des Spiels gewählt (Datei → Neu) und bleibt fest, weil die Größe der Räume davon abhängt:

- **Oben** oder **unten**, 40 × 5 Zeichen: die **C64-Buchstaben und -Grafikzeichen** (ein eigener Zeichensatz, umgeschaltet vom Raster-Interrupt).
- **Rechts** oder **links**, 10 × 25 Zeichen: die **Zeichen der Karte** (das Programm fügt Ziffern, Energiebalken und ein Herz hinzu).

## Malen

Wähle links ein Zeichen und eine Farbe und male mit dem HUD-Werkzeug (rechte Taste nimmt auf). Viel bequemer: **Im PETSCII-Editor malen … (F8)** öffnet das HUD (oben oder unten) im PETSCII-Editor an seinem Platz auf dem Bildschirm.
-> petscii | PETSCII-Editor

## Felder

**Felder** füllt das Spiel: links eines wählen und ins HUD klicken (rechte Taste entfernt):

- **Energiebalken** – pixelgenau, Länge 1–30.
- **Leben (Zahl)** und **Leben (Herzen)** – ein Herz pro Leben, Länge = höchstens so viele Herzen.
- **Punkte** – 6 Ziffern.
- **Story-Punkt** – 3 Ziffern.
`},
	{id: "media", title: "Sounds, Bilder, Musik", body: `
# Sounds, Bilder, Musik

## Sounds

Jedes Ereignis – Schuss, Gegner getroffen, Gegner besiegt, Spieler getroffen, Leben verloren, Extra-Energie, Extra-Leben, Tür geht auf, Story-Punkt, nächste Dialogseite, nächster Raum, Ziel – bekommt einen Sound: einen der **14 fertigen Effekte** oder einen **eigenen Sound** (★) aus dem Sound-Generator. Dazu kommen **Spieler läuft** und **Gegner läuft**. Klick auf einen Knopf wählt den nächsten Sound („keiner“ schaltet ihn ab), **▶** spielt ihn wie der C64. Die Effekte nutzen SID-Stimme 3.

-> sounds | Sound-Generator

## Bilder

**Titel**, **Game Over** und **Gewonnen** können C64-Bilder sein: Koala, Art Studio und andere C64-Bitmap-Formate (Hires oder Multicolor). Ohne Bild zeigt das Spiel einen Textbildschirm (den Titel, „GAME OVER“, „WELL DONE!“).

## Musik

**Musik (SID) → Laden …** nimmt eine **PSID**-Melodie (einmal pro Bild aufgerufen, z. B. aus GoatTracker). Sie spielt im ganzen Spiel; die Engine liegt im Speicher dahinter. **Song** wählt einen Song der Melodie (0 = ihr Start-Song). Die Soundeffekte nutzen Stimme 3 – eine Melodie, die Stimme 3 frei lässt, klingt am besten.

**Eine Melodie pro Raum**: In der **Raumübersicht (F4)** kann jeder Raum einen eigenen Song der SID-Datei starten, wenn der Spieler ihn betritt („Melodie behalten“ lässt die laufende). Gut für einen Bossraum oder einen Kerker.
`},
	{id: "sounds", title: "Sound-Generator", body: `
# Sound-Generator

Unter **Sounds** macht der Generator **eigene Sounds** per Zufall:

- Wähle eine **Art**: **Schuss**, **Tod**, **Explosion**, **Laufen**, **Gegner-Tod** oder **Gegner-Laufen**. Jede Art hat ihren eigenen Bereich an Wellenformen, Hüllkurven, Tonhöhen und Längen.
- **Zufall** macht einen neuen Sound und spielt ihn ab. Klick so lange, bis er dir gefällt; **▶** spielt ihn noch einmal.
- **für:** das Ereignis, das ihn bekommt (von der Art vorgegeben; Klick wählt das nächste).
- **Verwenden** behält den Sound im Spiel (★ in den Listen) und gibt ihn diesem Ereignis.

**Eigene Sounds** listet sie mit **▶** und **✕** (löschen; Ereignisse damit bekommen keinen Sound). Sie werden in der .c64game-Datei gespeichert und lassen sich jedem Ereignis zuordnen.

## Laufgeräusche

**Spieler läuft** und **Gegner läuft** klingen immer wieder, solange sich der Spieler oder ein Gegner bewegt – etwas langsamer als die Länge des Sounds. Andere Effekte haben Vorrang: Ein Laufgeräusch beginnt nur, wenn Stimme 3 frei ist.

> Alle Sounds klingen wie auf dem C64: Dieselben Werte gehen Bild für Bild in dieselben SID-Register, im Editor (▶) und im Test.
`},
	{id: "modes", title: "Hires und Multicolor", body: `
# Hires und Multicolor

Jedes Spiel ist entweder **Hires** oder **Multicolor**. Du wählst beim Anlegen des Spiels – im Fenster beim Start des Programms oder mit **Datei → Neu**, zusammen mit der HUD-Position und der Zahl der Räume –, später lässt es sich nicht mehr ändern.

## Hires

Jedes Zeichen hat 8 × 8 Pixel in **einer Farbe** (0–15) auf dem Hintergrund.

## Multicolor

- Ein Zeichen mit einer Farbe von **8–15** hat 4 × 8 **doppelt breite** Pixel in vier Farben: Hintergrund, **Multicolor 1**, **Multicolor 2** (beide für die ganze Karte, unter **Spiel**) und die Zeichenfarbe (0–7).
- Ein Zeichen mit einer Farbe von 0–7 bleibt Hires.
- Die C64-Buchstaben des HUD oben oder unten und die Dialogbox bleiben immer Hires (ihre Farben 0–7). Ein HUD links oder rechts nutzt die Zeichen der Karte und kann mehrfarbig sein.
- Karte, Bildschirm mit HUD und Zeichen-Editor zeigen die Multicolor-Zeichen.

## Sprites

**Sprites** können in beiden Spielarten Hires oder Multicolor sein (umschalten im Sprite-Editor); Sprite-Multicolor 1 und 2 teilen sich alle Sprites.

> Das Tutorial gibt es für beides: Hilfe → Tutorial von vorn: Hires-Spiel / Multicolor-Spiel.
`},
	{id: "memory", title: "Speicher", body: `
# Speicher

Unter **Speicher** zeigt das Programm, wie der C64-Speicher genutzt wird: **Engine**, **Zeichensätze**, **Sprites**, **Räume**, **Dialoge**, **Bilder**, **Musik** – und wie viel noch frei ist. Alles muss unter **$B000** enden.

- Die Kartenansicht zeigt die **gepackte Größe jedes Raums**; die größten Räume werden aufgelistet.
- Räume mit wiederkehrenden Objekten (Bäume, Mauern) packen gut – typisch 100–400 Bytes pro Raum.
- Bilder brauchen am meisten (je mehrere KB); lange Dialoge summieren sich.

Ist das Spiel zu groß: weniger oder ruhigere Räume, kürzere Dialoge, weniger Bilder.
`},
	{id: "test", title: "Testen und Export", body: `
# Testen und Export

## Testen (F5)

**F5**, der Play-Knopf oder **Spiel testen** baut das Programm und startet es im **eingebauten C64-Emulator**:

= Cursortasten | Joystick in Port 2
= Strg oder Enter | Feuer (halten: zielen ohne zu laufen)
= M | Ton an / aus
= Esc | Test beenden

= W | Wände (grau), tödliche Zellen (rot) und Türen, Tore, Schlösser (blau) zeigen

Der Test spielt die Soundeffekte und die Musik über den eingebauten SID, mit seinem Filter. Hörst du nichts: **Hilfe → Den Ton testen** spielt drei Effekte und nennt die Tonausgabe deines Systems.

## Test ab einem Raum

**Umschalt+F5** (oder **Spiel → Test ab diesem Raum**) startet den Test im **Raum unter der Maus** – der Spieler steht nahe seiner Mitte. **Spiel → Test ohne Schaden**: Der Spieler verliert weder Energie noch Leben, gut, um ein Level in Ruhe anzusehen. **Spiel → Wände und tödliche Zellen im Test zeigen** schaltet die Überlagerung ein (auch: W im Test).

## Prüfung vor dem Export

**Export** prüft das Spiel zuerst (auch: **Spiel → Das Spiel prüfen …**, Umschalt+F7). Die Liste zeigt Probleme: kein Start 1, kein Ziel, das gewinnt, Ziele und Starts, die ins Leere führen, unerreichbare Räume, Story-Punkte, die nie kommen können, verschlossene Türen ohne Schlüssel, Tore ohne Schalter, zu viele Gegner oder Aktionen in einem Raum, ein fast voller Speicher. **×** markiert ernste Probleme, **!** Warnungen. Klicke ein Problem mit **→** an, um seinen Ort auf der Karte zu sehen. **Trotzdem exportieren** exportiert mit Warnungen.

## Export

- **Export .prg** schreibt das fertige C64-Programm. LOAD und RUN auf dem C64 oder im Emulator (VICE).
- **Export .asm** schreibt den kompletten **ACME-Quelltext**: acme --cpu 6510 -f cbm -o game.prg game.asm

## Speichern

**Datei → Speichern** (Strg+S) sichert das ganze Projekt als **.c64game** (Modus, Karte, Aktionen, Ränder, Sprites, Figuren, Story, HUD, Sounds und eigene Sounds, Bilder, Musik). Eine .c64game- oder Sprite-Datei auf das Fenster ziehen öffnet sie bzw. fügt sie hinzu.

- Vor dem Speichern bleibt die alte Datei als **.bak** daneben erhalten.
- Alle 2 Minuten mit ungespeicherten Änderungen wird eine **automatische Sicherung** geschrieben; **Datei → Die automatische Sicherung öffnen** holt sie zurück (zum Beispiel nach einem Absturz).
- **Datei → Zuletzt geöffnet** listet die letzten Spiele.

-> play | So spielt sich das Spiel
`},
	{id: "play", title: "So spielt sich das Spiel", body: `
# So spielt sich das Spiel

- **Titel** (Bild oder Text) – Feuer startet.
- Der Spieler beginnt an **Start 1**. Joystick in Port 2: **8 Richtungen**. **Feuer** schießt in die Blickrichtung; solange Feuer gehalten wird, bleibt er stehen und dreht sich, so zielt er in alle 8 Richtungen.
- Bis zu 3 Schüsse des Spielers und 3 Gegnerschüsse fliegen gleichzeitig; der **Sprite-Multiplexer** zeigt bis zu 13 Objekte.
- Gegner und Gegnerschüsse kosten **Energie**. Keine Energie mehr oder ein **tödliches** Feld kostet ein **Leben**; der Spieler kehrt zu Start 1 zurück (oder zum letzten Start, über den er lief). Keine Leben mehr: **Game Over**.
- Abgeschossene Gegner geben **Punkte**. **Story-Punkte** zeigen Dialoge (Feuer blättert) und öffnen Türen.
- Am Rand eines Raums erscheint der nächste Raum (wenn der Rand offen ist). **Ziele** führen zu ihrem Start; Ziel → Start 0 heißt **gewonnen**.
- Game Over und Gewonnen zeigen ihr Bild oder ihren Text; Feuer führt zurück zum Titel.
- Mit **Highscores** (unter Spiel) folgt eine Liste der **5 besten Punktzahlen**; ein neuer Eintrag erscheint gelb.
- **Schlüssel** erscheinen im HUD (Feld „Schlüssel“); ein **Speicherpunkt** ist der Ort, an den der Spieler nach einem verlorenen Leben zurückkehrt.
`},
	{id: "spritesed", group: "Eingebaute Editoren", title: "Sprite-Editor", body: `
# Sprite-Editor

**Werkzeuge → Sprite-Editor: Sprites des Spiels … (F6)** öffnet den Editor mit den **Sprites des Spiels** und Multicolor 1 und 2. **Zurück zum Game Editor** (Menü Datei oder oben rechts) übernimmt die Änderungen ins Spiel – ein Schritt, den Strg+Z zurücknimmt. Unveränderte Sprites erzeugen keinen Schritt. Er arbeitet immer mit den Sprites des Spiels – Dateien holst du mit **Datei → Importieren** herein und gibst sie mit **Datei → Export** aus. **Strg+S** im Editor übernimmt seine Daten ins Spiel und speichert das Spiel; der Editor bleibt offen.

> Wer Sprites löscht, verschiebt die Nummern der Sprites dahinter. Plätze von Figuren, deren Sprite weg ist, werden leer.

## Sprites auf dem C64

Ein Sprite ist 24 × 21 Pixel groß (63 Bytes): **Hires** (24 × 21 in der Sprite-Farbe) oder **Multicolor** (12 × 21 doppelt breite Pixel: Sprite-Farbe plus Multicolor 1 und 2, die alle Sprites teilen). Transparente Pixel zeigen den Hintergrund.

## Malen

- Werkzeuge: **Stift** (D), **Linie** (L), **Rechteck** (R), **gefülltes Rechteck** (B), **Füllen** (F).
- Linke Taste: die gewählte Farbe; rechte Taste: transparent. **Alt+Klick** nimmt eine Farbe auf, **Umschalt** zeichnet eine gerade Linie.
- Farben **0 – 3**: transparent, Sprite-Farbe, Multicolor 1, Multicolor 2.
- **Links/rechts spiegeln** (M) malt beide Hälften, **Überlagerung** (O) zeigt ein zweites Sprite blass dahinter.
- **Bearbeiten**: spiegeln, verschieben (Alt+Pfeile), invertieren, löschen, kopieren und einfügen; **Drehen …** (Umschalt+R) um jeden Winkel, auch als Animation in die nächsten Sprites.

## Sprite-Liste, Gruppen und Animation

Rechts: alle Sprites – **Hinzufügen**, **Duplizieren**, **Löschen**, **Verschieben**. **Sprite-Gruppe** bearbeitet 1 × 2 bis 4 × 4 Sprites als ein großes Bild. Links: Vorschau 1× / 2× und die **Animation** (von, bis, Tempo, Ping-Pong; Leertaste spielt).

## Große Figuren animiert testen

Links zeigt **Große Figuren animiert testen** Figuren aus mehreren Sprites in Bewegung – für große Spieler und Bosse:

- **Sprites aus der Liste**: Größe **1×2, 2×1, 2×2** bis 4 × 4, das erste Sprite, die Zahl der Bilder und die Reihenfolge in der Liste: **Bild für Bild** (alle Sprites von Bild 1, dann Bild 2 …) oder **Teil für Teil**.
- **Spieler** und **Gegner-Typen** (◂ ▸): so zusammengesetzt wie im Spiel, je Richtung.
- **Abspielen**, ◂ ▸ blättern einzeln, **Groß in der Mitte zeigen**.
- **Dieses Bild als Gruppe bearbeiten** öffnet seine Sprites in der Mitte als ein großes Bild.

## Import und Dateien

- **Datei → Import aus dem Titelbild oder einem Bild …** schneidet Sprites aus dem Titelbild des Spiels oder einem Bild von 320 × 200 Pixeln (Rahmen, Raster aus Spalten × Zeilen, Hires/Multicolor, Hintergrund).
- **Sprites aus einer Datei importieren**: .c64sprites, SpritePad (.spd), rohe Sprites – sie ersetzen die Sprites im Editor.
- **Export**: Sprite-Datei (.c64sprites), ACME-Quelltext, Rohdaten (64 Bytes pro Sprite), PNG-Bogen.
- **Spiel speichern** (Strg+S) speichert das ganze Spiel mit den Sprites.

= D L R B F | Stift, Linie, Rechteck, gefülltes Rechteck, Füllen
= 0 – 3 | Farbe
= C | Hires / Multicolor
= X / Y | spiegeln
= I | invertieren
= M / O / G | spiegeln beim Malen, Überlagerung, Raster
= ← → | voriges / nächstes Sprite
= Leertaste | Animation abspielen
= Strg+Z / Strg+Y | rückgängig / wiederholen

> Ideen aus Spritemate (Ingo Hinterding, MIT), MagSpriteEd (Magnar Harestad, MIT) und Sprite Studio 64 (Tobiasz Stamborski, MIT).
`},
	{id: "fonts", title: "Zeichen-Editor", body: `
# Zeichen-Editor

**Werkzeuge → Zeichen-Editor: Zeichen der Karte … (F7)** (oder **Zeichen bearbeiten …** unter **Spiel**) öffnet den Editor mit den **ersten 256 Zeichen der Karte**. **Zurück zum Game Editor** übernimmt das neue Aussehen ins Spiel – die Karte selbst bleibt gleich. Ein Schritt, den Strg+Z zurücknimmt. Er arbeitet immer mit den Zeichen der Karte; Zeichensatz-Dateien holst du mit **Datei → Importieren** herein und gibst sie mit **Datei → Export** aus. Jede Änderung erscheint sofort in der Karte. **Strg+S** im Editor übernimmt seine Daten ins Spiel und speichert das Spiel; der Editor bleibt offen.

> In einem **Hires**-Spiel ist jedes Zeichen Hires. In einem **Multicolor**-Spiel öffnet der Zeichen-Editor in Multicolor mit den Farben der Karte; dort geänderte Multicolor-Farben 1 und 2 werden ins Spiel übernommen.

## Malen

- Werkzeuge: **Stift** (D), **Linie** (L), **Rechteck** (R), **Füllen** (F). Linke Taste setzt Pixel (beginnt man auf einem gesetzten Pixel, löscht sie), rechte Taste löscht, **Umschalt** zeichnet eine gerade Linie.
- Das Zeichen wählst du rechts oder mit den Pfeiltasten. Ziehen über das Raster wählt **mehrere Zeichen**: Löschen, Invertieren, Spiegeln, Kopieren und Einfügen wirken dann auf alle.
- **Kachelgröße** 1×1, 2×1, 1×2, 2×2 bearbeitet mehrere Zeichen als eines – praktisch für 16 × 16-Kacheln.
- **Bearbeiten**: spiegeln, drehen, invertieren, verschieben (Alt+Pfeile), kopieren, einfügen, löschen, **Original** (das Zeichen aus dem C64-ROM), **Vergleich mit dem ROM** (B).
- **Testtext**: tippen und den Text in deinen Zeichen sehen.

## Import und Dateien

- **Datei → Zeichen importieren …**: aus dem Titelbild, einem Bild von 320 × 200 oder dem C64-Zeichensatz.
- **Bild → Zeichen + Karte …** macht aus einem Bild einen Zeichensatz und eine Bildschirmkarte.
- **Zeichensatz aus einer Datei importieren**: .c64font und rohe Zeichensätze (.bin, .64c). **Neu beginnen mit einem C64-Zeichensatz** nimmt den C64-Zeichensatz.
- **Export**: Zeichensatz-Datei (.c64font), ACME-Quelltext, roher Zeichensatz (2048 Bytes), PNG, Bild aller Zeichen (PNG, Art Studio, Koala).

= D L R F | Stift, Linie, Rechteck, Füllen
= Pfeiltasten | Zeichen wählen
= Alt+Pfeile | verschieben
= X / Y / T | spiegeln / drehen
= I | invertieren
= B / G | Vergleich mit ROM, Raster
= Strg+C / Strg+V | kopieren / einfügen
= Strg+Z / Strg+Y | rückgängig / wiederholen

> Ideen aus KANJI (AMID64, MIT) und dem C64 BDF font editor (garymeg, MIT).
`},
	{id: "mapeditor", title: "Map-Editor", body: `
# Map-Editor

**Werkzeuge → Map-Editor: die Karte des Spiels … (F9)** (oder **Karte bearbeiten …** unter **Spiel**) öffnet die **Karte des Spiels** – ihre Zeichen mit ihren Farben, ihre Blöcke und die Karte selbst. Er stammt aus dem Map-Editor des C64 DPainter. **Zurück zum Game Editor** übernimmt die Änderungen ins Spiel (ein Schritt, den Strg+Z zurücknimmt); **Strg+S** übernimmt sie und speichert das Spiel.

## Räume

Die gelben Linien zeigen die **Räume** des Spiels – so groß wie das Spielfeld neben dem HUD (40 × 20 oder 30 × 25 Zeichen). Das HUD liegt nie auf der Karte. Unter **Räume** stellst du ein, wie viele Räume die Karte **waagerecht** und **senkrecht** hat: Neue Räume kommen rechts und unten dazu (mit dem leeren Zeichen), entfernte gehen dort weg – samt den Aktionen darauf. Geschlossene Ränder bleiben bei ihren Räumen.

**Raum mit HUD** zeigt einen Raum so, wie ihn das Spiel zeigt, mit dem HUD: den Raum unter der Maus oder einen mit ◂ ▸ gewählten.

## Werkzeuge

= 1  Zeichen | mit dem Zeichen malen; rechte Taste radiert
= 2  Block | den Block stempeln (im Block-Raster oder frei)
= 3  Radierer | das leere Zeichen
= 4  Rechteck | ein Rechteck aufziehen, gefüllt mit dem Zeichen
= 5  Füllen | eine zusammenhängende Fläche gleicher Zeichen
= 6  Pipette | das Zeichen einer Zelle nehmen (auch Alt+Klick mit jedem Werkzeug)
= 7  Auswahl | ein Rechteck aufziehen; kopieren, ausschneiden, löschen, einfügen, Blöcke machen (Strg+B)
= 8  Ansicht verschieben | auch mit der mittleren Maustaste oder Leertaste
= C  Farbpinsel | nur die Farbe der Felder ändern

## Farbe auf der Karte

Jedes Feld der Karte kann seine **eigene Farbe** haben – dieselben Steine hier dunkelgrau, dort hellgrau. Unter **Farbe auf der Karte** wählst du die Farbe, mit der alle Werkzeuge malen; **Farbe des Zeichens** nimmt wieder die aus dem Zeichensatz.

- Der **Farbpinsel (C)** ändert **nur die Farbe**, das Zeichen bleibt. Rechte Taste: zurück zur Farbe des Zeichens. **Umschalt+Klick** färbt die ganze zusammenhängende Fläche.
- **Auswahl färben** färbt das markierte Rechteck.
- Pipette und Alt+Klick nehmen Zeichen **und** Farbe auf; Kopieren und Blöcke behalten die Farben.

> In einem Multicolor-Spiel gibt es dafür die Farben 0–7; ob ein Zeichen mehrfarbig ist, bestimmt das Zeichen.

## Schrift: Zeichen @ bis ?

Die **ersten 64 Zeichen** des Satzes (@ bis ?, gelb umrandet) sind für die **Schrift des Spiels** reserviert: HUD oben und unten, Dialoge und Titeltexte zeigen sie. Ändere sie wie jedes andere Zeichen. **Datei → Schrift importieren** nimmt nur diese 64 aus einer Datei, **C64-Schrift wiederherstellen** holt die Originale. Die Spielgrafik beginnt bei Zeichen 64. In älteren Spielen und importierten Karten rückt Grafik aus diesem Bereich von selbst nach hinten.

## Auto-Kacheln

Wege, Flüsse und Mauern mit eigenen Ecken und Rändern: Zeichne **16 Zeichen in Folge** – Zeichen Basis + n hat einen Rand an den Seiten, wo sein Nachbar nicht zur Gruppe gehört (n = oben 1 + rechts 2 + unten 4 + links 8; Basis + 0 hat ringsum Ränder, Basis + 15 keine). Unter **Auto-Kacheln** wählst du die Basis, dann malst du mit dem **Auto-Kachel-Werkzeug (9)**: Jede Zelle und ihre Nachbarn bekommen das passende Zeichen.

## Animierte Zeichen

Im Zeichen-Bereich macht **Bilder** (1–8) ein Zeichen zur Animation: Es und die folgenden Zeichen im Satz werden nacheinander gezeigt, jeweils **Takte pro Bild** lang (50 = eine Sekunde). Wasser, Feuer und blinkende Lichter bewegen sich im Spiel auf jeder Zelle, die das erste Zeichen zeigt.

## Aktionen auf der Karte

**Ansicht → Aktionen des Spiels** (A) zeigt die Aktionen des Spiels über der Karte – Wände, Starts, Gegner, Schlüssel –, damit du beim Malen weißt, wo sie liegen.

## Zeichen und Blöcke

- Links: das **Zeichen** mit seinem Pixel-Editor (spiegeln, drehen, invertieren, verschieben, kopieren, einfügen, leeren) und seiner **Farbe** – überall auf der Karte. In einem Multicolor-Spiel: „Multicolor-Zeichen“ und die vier Stifte BG, MC1, MC2 und die Zeichenfarbe.
- Der **Zeichensatz** (16 × 16): Klick wählt. Q / W: vorheriges / nächstes Zeichen.
- Hintergrund, Multicolor 1 und 2 und der Rahmen des Spiels.
- Rechts: **Blöcke** aus Zeichen (bis 16 × 16): neu, aus einer Auswahl, duplizieren, löschen; der Block-Editor darunter füllt ihre Zellen.

## Blöcke mit Namen, Bildern und Türen

- **Name**: Der Block-Editor und der Tooltip zeigen ihn.
- **Bilder** (1–8): Ein Block mit mehreren Bildern bewegt sich im Spiel – Dampf, Wasser, Maschinen. Wähle ein Bild und fülle es; **Dauer** gilt für jedes Bild einzeln (50 = eine Sekunde). Daneben läuft die Vorschau.
- **Dieser Block ist eine Tür**: Bild 1 ist zu (eine Wand), das letzte offen. Mehr unter „Story und Dialoge“.
- Im Spiel lebt jeder Block, dessen **erstes Bild** auf der Karte steht – gestempelt oder von Hand gemalt. Mauern und tödliche Zellen legst du wie immer mit den Aktionen fest.

> Höchstens **16** bewegte Blöcke pro Raum, und ein Block darf nicht über eine Raumgrenze reichen.

> Beim **Softscrolling** stehen Blöcke still; Türen darauf öffnen und schließen trotzdem. Eigene Farben brauchen dort je ein weiteres Zeichen im Satz (höchstens 256).

## Dateien

- **Datei → CharPad-Projekt importieren (.ctm)** ersetzt die Karte (angepasst an den Modus des Spiels und an ganze Räume); **Zeichensatz importieren** nimmt .c64font, .ctm, .64c, .bin oder .chr.
- **Datei → Export**: CharPad 9 oder CharPad 5 (die Karte wird in Blöcke zerlegt), die Karte als PNG.

= Strg+Z / Strg+Y | rückgängig / wiederholen
= Strg+C / Strg+X / Strg+V | kopieren / ausschneiden / einfügen
= Strg+A | alles auswählen
= Strg+B | Auswahl → neue Blöcke
= G | Zeichenraster
= + / − / Strg + Mausrad | Zoom
= Pfeiltasten (Umschalt) | um ein Zeichen (einen Bildschirm) verschieben
`},
	{id: "petscii", title: "PETSCII-Editor", body: `
# PETSCII-Editor

**Werkzeuge → PETSCII-Editor: HUD des Spiels … (F8)** (oder **Im PETSCII-Editor malen …** in der HUD-Ansicht) öffnet das **HUD** – oben oder unten, 40 × 5 – an seinem Platz auf dem 40 × 25-Bildschirm. Nur das **HUD** (gelb umrandet, mit den Feldern des Spiels) lässt sich bemalen; der Raum darum ist abgedunkelt. Der **Rahmen der Dialoge** öffnet sich genauso über **Dialoge: Position und Rahmen**. Das Gemalte wird mit **Zurück zum Game Editor** übernommen (ein Schritt, Strg+Z nimmt ihn zurück). Das HUD links oder rechts nutzt die Zeichen der Karte; die änderst du im Zeichen-Editor. Petmate-Dateien holst du mit **Datei → Importieren** herein und gibst sie mit **Datei → Export** aus. **Strg+S** im Editor übernimmt seine Daten ins Spiel und speichert das Spiel; der Editor bleibt offen.

## Werkzeuge

= 1  Zeichnen | das Zeichen in der Farbe – rechte Taste radiert
= 2  Einfärben | nur die Farbe
= 3  Nur Zeichen | nur das Zeichen
= 4  Radierer | Leerzeichen
= 5  Pinsel | Rechteck ziehen zum Kopieren, Klick stempelt
= 6  Text | Zelle anklicken und tippen
= 7  Auswahl | ein Rechteck: invertieren, löschen, spiegeln, drehen, Pinsel; ziehen kopiert
= 8  Blockstift 2 × 2 | malt mit Viertelblöcken (80 × 50 „Pixel“)

- Alt+Klick nimmt Zeichen und Farbe auf, Umschalt zeichnet gerade Linien, Alt+Pfeile verschieben den Bildschirm.
- Rechts: die 256 Zeichen in mehreren **Anordnungen** (ROM-Reihenfolge, nach Form, Buchstaben, Linien, Blöcke, Symbole). W A S D bewegen, F invertiert, Q / E wechseln die Farbe.

## Dateien

- **Öffnen / Speichern**: Petmate-Dateien (.petmate).
- **Titelbild oder ein Bild umwandeln …** macht aus einem Bild PETSCII.
- **Export**: C64-Programm, ACME-Quelltext, PNG mit Rahmen.

> Ideen aus Petmate (nurpax, MIT), petsciirender (gnacu), PETSCII editor (Marq, WTFPL) und Image-to-PETSCII (amb). Die Zeichen sind das C64-Zeichen-ROM © Commodore.
`},
	{id: "keys", group: "Nachschlagen", title: "Tastenkürzel", body: `
# Tastenkürzel

## Game Editor

= F1 | Hilfe
= F2 / F3 | Karte und Aktionen / Bildschirm mit HUD
= F4 | Raumübersicht
= F5 | Spiel testen
= F12 | Kurzanleitungen mit bewegten Bildern (noch einmal: Fenster einklappen)
= Umschalt+F5 | Test ab dem Raum unter der Maus
= Umschalt+F7 | Spiel prüfen
= F6 / F7 / F8 / F9 | Sprite- / Zeichen- / PETSCII- / Map-Editor
= 1 – 5 | Auswahl, Malen, Radierer, Ränder, Hand
= + / − | Zoom
= Strg + Mausrad | Zoom
= Umschalt + Mausrad | seitwärts scrollen
= Leertaste + Ziehen / mittlere Taste | Ansicht verschieben
= Strg+Z / Strg+Y | rückgängig / wiederholen
= Strg+S / Strg+O | speichern / öffnen

## Spieltest

= Cursortasten | Joystick in Port 2
= Strg oder Enter | Feuer
= M | Ton an / aus
= W | Wände und tödliche Zellen
= Esc | beenden

## Dialoge

= Esc | schließen
= Enter | OK

{MACNOTE}
`},
	{id: "files", title: "Dateien", body: `
# Dateien

= .c64game | das Projekt: Karte, Aktionen, Ränder, Sprites, Figuren, Story, HUD, Sounds, Bilder, Musik (JSON)
= .ctm | CharPad-Karte (Versionen 4, 5, 7, 9; Hires oder Multicolor)
= .spd / .spr | SpritePad-Sprites
= .c64sprites | Sprites des Sprite-Editors
= .bin / .raw / .prg | rohe Sprites (je 64 Bytes) oder ein roher Zeichensatz
= .kla / .art / … | C64-Bilder für Titel, Game Over, Gewonnen
= .sid | PSID-Musik
= .c64font | Zeichensatz des Zeichen-Editors
= .petmate | PETSCII-Bildschirm (Petmate)
= .prg | das fertige Spiel
= .asm | sein ACME-Quelltext

Einstellungen: {SETTINGS}
`},
	{id: "limits", title: "Grenzen", body: `
# Grenzen der Testversion

- Ein Zeichensatz für die Karte (Hires oder Multicolor): höchstens 256 verschiedene Zeichen (235 mit HUD links oder rechts).
- Etwa **158 Sprites** (gespiegelte mitgezählt).
- **255 Räume**; 36 Aktionen pro Raum außer Mauern und tödlichen Feldern; **6 Gegner** pro Raum.
- **32** Starts und Ziele, **100** Story-Punkte, **256** Pickups.
- Dialoge: nur Großbuchstaben, eine Eingabezeile pro Story-Punkt („//“ = neue Seite).
- Das Programm muss unter **$B000** enden.
- Der Filter des SID wird nicht nachgebildet: Im Editor und im Test klingt gefilterte Musik heller als auf dem C64.
- Getestet im eingebauten Emulator; der Raster-Split am HUD kann auf einem echten C64 eine Zeile versetzt sein.
`},
	{id: "tech", title: "Technischer Hintergrund", body: `
# Technischer Hintergrund

Das erzeugte Programm ist eine 6502-Engine (etwa 7,7 KB) plus Tabellen und gepackte Daten.

## Speicher

= $0801 | BASIC-Zeile (SYS)
= $0810 … | Engine, Tabellen, gepackte Räume, Dialoge, Bilder (bis $AFFF); hinter einer SID im unteren Speicher
= $B000 | Zeichen des aktuellen Raums
= $B400 | Zellen-Flags (Mauer, Tod)
= $B800 | Aktionen des Raums
= $BC00 | eingesammelte Pickups, Objekt-Tabellen, Sprite-Listen
= $C000 | Bildschirm (VIC-Bank 3)
= $C800 | Karten-Zeichensatz
= $D000 | System-Zeichensatz (HUD, Dialoge) unter dem I/O-Bereich
= $D800 – $FF7F | Sprites
= $E000 | Bitmap der Bilder

## Engine

- **Flip-Screen**: Zeichen, Flags und Aktionen eines Raums werden beim Betreten entpackt (ein eigener LZ-Packer).
- **Raster-Interrupt**: eine sortierte Ereignisliste pro Bild schaltet den Zeichensatz für HUD und Dialogbox um und verwendet Sprites mehrfach (Multiplexer: bis zu 13 Objekte).
- Kollision mit der Karte über Punkte an den Kanten der Figurenbox, Bewegung in 1-Pixel-Schritten.
- Soundeffekte auf Stimme 3 (Wellenform, ADSR, Startfrequenz, Änderung pro Bild, Länge, Pulsbreite); Laufgeräusche wiederholen sich, während sich die Figuren bewegen; SID-Musik einmal pro Bild.
- Multicolor: $D016 Bit 4, $D022/$D023 = Multicolor 1 und 2 der Karte; Zeichen mit Farbe 8–15 sind mehrfarbig.
- Gegner-Tempo in Viertelpixeln: Jedes Bild wird das Tempo zu einem Rest addiert; die ganzen Pixel werden gelaufen.
- I/O an, keine ROMs ($01 = $35), eigene Interrupt-Vektoren.
`},
	{id: "tips", title: "Tipps", body: `
# Tipps

- **Früh und oft testen** (F5) – sobald der Start gesetzt ist, läuft das Spiel.
- **Mauern aus Zeichen**: Zeichne die Karte so, dass ein Zeichen „Mauer“ bedeutet (Bäume, Steine) – ein Klick macht alle zu Mauern.
- Pickups als **einzelne Zeichen** zeichnen.
- **Ruhige Räume** packen besser: wiederkehrende Kacheln brauchen wenig Speicher.
- Gib jedem Raum **eine Idee**: ein Rätsel, eine Tür, eine Figur, die spricht.
- Story-Figuren (Verhalten „Story“) kann man nicht abschießen – nutze sie für Hinweise.
- Halte die Ränder eines Levels geschlossen und lass **Ziele** zum nächsten Level führen.
- Der Sprite-Multiplexer zeigt 13 Objekte; zu viele in einer Zeile flackern.
`},
	{id: "info", title: "Info", body: `
# C64 TopDown GM

**Version ` + AppVersion + `** (Testversion) · von **` + AppAuthor + `** · Frei für den privaten Gebrauch.

Ein Draufsicht-Spielbaukasten für den Commodore 64 für Windows, macOS und Linux. Er macht aus einer CharPad-Karte, Sprites und Einstellungen ein komplettes C64-Spiel – Programm und ACME-Quelltext. Sprite-, Zeichen- und PETSCII-Editor sind eingebaut. Oberfläche auf Deutsch und Englisch.

## Was das erzeugte Spiel kann

- Flip-Screen: die Karte Raum für Raum; Open World oder Level mit geschlossenen Rändern.
- HUD oben, unten, links oder rechts mit Energiebalken, Leben, Punkten und Story-Punkt.
- Spieler mit 8 Richtungen und Stillstand, je 3 Bilder; Schießen in 8 Richtungen.
- 5 Gegnerarten mit 5 Verhalten, auf Wunsch schießend; bis zu 6 Gegner pro Raum.
- Sprite-Multiplexer für bis zu 13 Objekte; Raster-Interrupt für HUD und Dialogbox.
- Story-Punkte 1–100, Türen, Dialoge mit Seiten; Extra-Energie, Extra-Leben, tödliche Felder, Mauern, Starts und Ziele.
- Hires- oder Multicolor-Spiele; jeder Gegner mit eigenem Tempo.
- 14 Soundeffekte und ein Sound-Generator (Schuss, Tod, Explosion, Laufen, Gegner-Tod, Gegner-Laufen) mit Vorhören; SID-Musik, Titel-, Game-Over- und Gewonnen-Bild.
- Gepackte Daten; das ganze Spiel in einem Programm, dazu sein ACME-Quelltext.

## Grafiken des Tutorials

Die Kacheln, Figuren und Bilder des Tutorial-Spiels „PIXEL QUEST“ wurden für C64 TopDown GM gezeichnet. Du darfst sie frei in eigenen Spielen verwenden und diese Spiele weitergeben.

## Danksagungen

- **Ideen**: Solarus (Räume, Story-Schalter), das Adventure Construction Set und SEUCK (Spiele aus Tabellen), cadavers C64-Spiel-Framework (Objekte, gemultiplexte Sprites).
- **Sprite-Editor**: Ideen aus Spritemate, MagSpriteEd, Sprite Studio 64 (MIT).
- **Zeichen-Editor**: Ideen aus KANJI und dem C64 BDF font editor (MIT).
- **PETSCII-Editor**: Ideen aus Petmate (MIT), petsciirender, ventti/petscii (WTFPL), Image-to-PETSCII.
- **Zeichen**: C64-Zeichen-ROM © Commodore.
- **Paletten**: Palettensammlung von c64gfx.com, Pepto.
- **Schrift**: DejaVu Sans (Bitstream-Vera-/DejaVu-Lizenz).
- **Bibliotheken**: Go und seine Standardbibliothek (BSD); purego von Ebitengine (Apache 2.0, macOS); xgb von BurntSushi und jezek (BSD, Linux); golang.org/x/image und x/text (BSD).
- **C64-Wissen**: C64-Wiki, codebase64, retro-programming.de.
- Entstanden aus dem Game Editor des **C64 DPainter** von IT-Dummköpfen.

-> start | Zurück zum Anfang
`},
}
