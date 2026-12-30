# Shadows of the Afterland po polsku

<p align="center">
  <a href="https://github.com/dziadersgra/shadows-of-the-afterland-pl/raw/main/pobierz/Spolszczenie-Shadows-of-the-Afterland.exe"><img src="obrazki/pobierz-launcher.png" width="400" alt="Pobierz launcher (.exe)"></a>
  <a href="https://github.com/dziadersgra/shadows-of-the-afterland-pl/raw/main/pobierz/Spolszczenie-Shadows-of-the-Afterland.zip"><img src="obrazki/launcher-bez-internetu.png" width="400" alt="Launcher bez internetu (ZIP ze spolszczeniem w środku)"></a>
</p>

Nieoficjalne, fanowskie spolszczenie Shadows of the Afterland na Windows. Przetłumaczone są dialogi, przedmioty, menu, ulotka, napisy końcowe i ekrany pomocy do pada. Głosy zostają angielskie. Polski jest dodatkowym językiem, więc angielski, niemiecki i hiszpański nadal działają.

![Launcher](podglad.png)

## Instalacja

**Launcher:** [pobierz launcher](https://github.com/dziadersgra/shadows-of-the-afterland-pl/raw/main/pobierz/Spolszczenie-Shadows-of-the-Afterland.exe), zamknij grę, uruchom program i kliknij „Zainstaluj”. Sam szuka gry ze Steama, a folder można też wskazać ręcznie. Spolszczenie pobiera z tej strony, więc potrzebny jest internet.

**Launcher bez internetu:** [pobierz launcher ze spolszczeniem w środku (ZIP)](https://github.com/dziadersgra/shadows-of-the-afterland-pl/raw/main/pobierz/Spolszczenie-Shadows-of-the-Afterland.zip), rozpakuj go w całości i uruchom program z rozpakowanego folderu. To ten sam launcher, tylko spolszczenie ma już obok siebie, więc niczego nie pobiera. Z tego powodu sam nie zobaczy nowych wersji.

Gra powinna od razu ruszyć po polsku. Jeśli nie, wejdź w Settings → General i jako Language wybierz **Polski**.

**Aktualizacje:** launcher przy każdym uruchomieniu sprawdza, czy jest nowsze spolszczenie, i pobiera je po kliknięciu „Zaktualizuj”.

## Windows ostrzega przed launcherem?

To może się zdarzyć. Windows pokazuje przy launcherze „Nieznany wydawca”, bo to darmowy, fanowski program i jego autor nie wykupił płatnej weryfikacji wydawcy. Przed takimi programami często ostrzega z automatu, nawet gdy nie znalazł w nich niczego złego.

- **Okno z napisem „Nieznany wydawca”** albo „System Windows ochronił ten komputer”: kliknij „Więcej informacji”, a potem „Uruchom mimo to”.
- **Przeglądarka pisze, że plik jest rzadko pobierany:** wybierz w menu pobierania zachowanie pliku.
- **Defender podaje nazwę zagrożenia albo usuwa plik:** to już co innego. Nie wyłączaj ochrony i nie uruchamiaj pliku na siłę, tylko zgłoś to w zakładce Issues, najlepiej ze zrzutem ekranu.

Pobieraj launcher tylko z tej strony. Sumy kontrolne plików są w [`pobierz/SHA256.txt`](pobierz/SHA256.txt), a cały kod programu jest tutaj do wglądu.

## Usuwanie

Kliknij „Usuń spolszczenie” w launcherze. Oryginalny plik gry wraca co do bajta.

Gra trzyma wszystko w jednym pliku `assets.dat`, więc launcher musi go zmienić. Przedtem zapisuje obok kopię zmienianej części: `kopia-oryginalu-spolszczenie.dat`. Nie kasuj jej. Bez niej grę naprawi Steam: Właściwości → Zainstalowane pliki → Sprawdź spójność plików.

## Co warto wiedzieć

- Spolszczenie powstało do wersji 1.0.5 ze Steama. Inne wydania nie były sprawdzane.
- Gdy Steam zaktualizuje grę, spolszczenie może zniknąć. Uruchom wtedy launcher i zainstaluj je ponownie.
- Tłumaczenie powstało z pomocą AI (Claude).
- Całej gry po polsku nikt jeszcze nie przeszedł, więc mogą się trafić literówki i złe formy. Zgłoś je w zakładce Issues, najlepiej ze zrzutem ekranu.
- Po angielsku zostały napisy narysowane w tle.

## Dla ciekawych: kod i nowe wersje

Launcher nie ma w sobie spolszczenia. Czyta `pobierz/wersja.json` i pobiera `pobierz/spolszczenie.zip`, w którym są polskie teksty, czcionka, przerobione obrazki i małe poprawki skryptów. Nie ma tam całych plików z tekstami ani skryptami gry, launcher składa je z plików gracza.

- `archiwum.go`: format `assets.dat` i tabela języków.
- `latka.go`: instalacja, kopia oryginału, usuwanie i naprawa po przerwanym zapisie.
- `wyglad/`: okno. Podgląd: uruchom tam `python3 -m http.server` i otwórz adres z `?podglad=nowa`.
- `buduj.sh` uruchamia testy i buduje program. `narzedzia/paczka.py` robi łatkę z rozpakowanej gry, a `paczka.sh` składa ZIP.

Pixel art w launcherze jest narysowany od zera skryptem `winres/rysuj_grafiki.py`.

## Autor

Spolszczenie udostępnia [Niszownik](https://niszownik.pl/). Jest darmowe. Kawę można postawić na [buycoffee.to/niszownik](https://buycoffee.to/niszownik): to dobrowolne podziękowanie za czas, a nie opłata za pliki ani prawa do gry.

---

Projekt fanowski, niezwiązany z Aruma Studios. Potrzebna jest własna kopia gry. Shadows of the Afterland i materiały z gry należą do Aruma Studios. Czcionka gry to Grand9K Pixel (Jayvee D. Enaguas, [CC BY-SA 3.0](https://creativecommons.org/licenses/by-sa/3.0/)), z dodanymi polskimi literami na tej samej licencji. Czcionki Bungee i JetBrains Mono są na licencji SIL Open Font License.
