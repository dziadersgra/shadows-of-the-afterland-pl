package main

// Logika instalacji. Ta gra trzyma wszystko w jednym pliku assets.dat (676 MB), więc spolszczenie
// dopisuje się na jego końcu, a zmienia się tylko spis plików na początku. Ten początek jest
// wcześniej kopiowany do osobnego pliku, więc usunięcie przywraca oryginał co do bajta.
// Ten plik nic nie wie o wyglądzie okna (wygląd jest w folderze wyglad/).

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const wersjaLaunchera = "1.0"

var (
	errBrakGry = errors.New("w tym folderze nie ma tej gry")
	errNowsza  = errors.New("w grze jest nowsza wersja spolszczenia niż na GitHubie, więc jej nie cofam")
	errBrak    = errors.New("spolszczenie nie jest zainstalowane")
	errKopia   = errors.New("brakuje kopii oryginału zrobionej przez launcher albo jest uszkodzona")
	errZepsute = errors.New("plik gry assets.dat jest uszkodzony")
)

const (
	stanBrak      = "brak"      // gra bez spolszczenia
	stanAktualne  = "aktualne"  // najnowsza znana wersja łatki
	stanStarsze   = "starsze"   // inna wersja tego spolszczenia
	stanNowsze    = "nowsze"    // wersja nowsza niż najnowsza znana
	stanPrzerwane = "przerwane" // przerwany zapis; kopia oryginału jest i pozwala to naprawić
)

// wpisZnacznika to plik dopisany do archiwum gry. Po nim poznajemy, co jest zainstalowane,
// więc gdy Steam podmieni assets.dat, launcher od razu widzi grę bez spolszczenia.
const wpisZnacznika = "spolszczenie-pl.json"

type znacznik struct {
	Wersja string `json:"wersja"`
	Sha256 string `json:"sha256"` // suma łatki
	Kopia  string `json:"kopia"`  // suma skopiowanego początku oryginału
}

// Kopia oryginału: wiersz JSON z opisem, a po nim początek assets.dat.
type opisKopii struct {
	Rozmiar int64  `json:"rozmiar"` // rozmiar oryginału
	Po      int64  `json:"po"`      // rozmiar po wgraniu spolszczenia
	Sha256  string `json:"sha256"`  // suma skopiowanego początku
}

// folderPlikow zwraca folder, w którym leży plik gry: wskazany albo jego podfolder.
func folderPlikow(dir string) (string, error) {
	if dir == "" {
		return "", errBrakGry
	}
	for _, d := range []string{filepath.Join(dir, gra.Podfolder), dir} {
		if st, err := os.Stat(filepath.Join(d, gra.PlikGry)); err == nil && st.Mode().IsRegular() {
			if _, err := os.Stat(filepath.Join(d, gra.Program)); err == nil {
				return d, nil
			}
		}
	}
	return "", errBrakGry
}

func suma(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// nowsza porównuje wersje liczbami, więc 1.10 jest nowsza niż 1.9.
func nowsza(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		m, n := 0, 0
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

func czytajKopie(d string) (o opisKopii, glowa []byte, err error) {
	b, err := os.ReadFile(filepath.Join(d, gra.PlikKopii))
	if err != nil {
		return o, nil, errKopia
	}
	i := bytes.IndexByte(b, '\n')
	if i < 0 || json.Unmarshal(b[:i], &o) != nil || suma(b[i+1:]) != o.Sha256 || o.Rozmiar < int64(len(b)) {
		return o, nil, errKopia
	}
	return o, b[i+1:], nil
}

// zainstalowane czyta z gry znacznik spolszczenia. Pusty znaczy: gra bez spolszczenia.
func zainstalowane(d string) (z znacznik, err error) {
	a, err := otworzArchiwum(filepath.Join(d, gra.PlikGry), os.O_RDONLY)
	if err != nil {
		return z, err
	}
	defer a.f.Close()
	if !slices.ContainsFunc(a.wpisy, func(w wpis) bool { return w.nazwa == wpisZnacznika }) {
		return z, nil
	}
	b, err := a.plik(wpisZnacznika)
	if err == nil && json.Unmarshal(b, &z) != nil {
		err = errFormat
	}
	return z, err
}

// sprawdz mówi, co jest teraz w grze w porównaniu z najnowszym wydaniem cel.
// Gdy cel jest nieznany (brak internetu), każda wersja spolszczenia jest „aktualna”.
func sprawdz(dir string, cel wydanie) (string, error) {
	d, err := folderPlikow(dir)
	if err != nil {
		return "", err
	}
	z, err := zainstalowane(d)
	if errors.Is(err, errFormat) {
		if o, _, e := czytajKopie(d); e == nil {
			if st, e := os.Stat(filepath.Join(d, gra.PlikGry)); e == nil && (st.Size() == o.Po || st.Size() == o.Rozmiar) {
				return stanPrzerwane, nil
			}
		}
		return "", errZepsute
	}
	switch {
	case err != nil:
		return "", err
	case z.Sha256 == "":
		return stanBrak, nil
	case !cel.znane(), z.Sha256 == cel.Sha256:
		return stanAktualne, nil
	case nowsza(z.Wersja, cel.Wersja):
		return stanNowsze, nil
	}
	return stanStarsze, nil
}

// graWylaczona nie pozwala ruszać plików działającej gry: Windows nie da wtedy otworzyć programu do zapisu.
func graWylaczona(d string) error {
	f, err := os.OpenFile(filepath.Join(d, gra.Program), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	return f.Close()
}

// przywroc oddaje oryginał: stary początek i stara długość pliku.
func przywroc(d string, z znacznik) error {
	o, glowa, err := czytajKopie(d)
	if err != nil {
		return err
	}
	if z.Kopia != "" && z.Kopia != o.Sha256 {
		return errKopia
	}
	f, err := os.OpenFile(filepath.Join(d, gra.PlikGry), os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	if st, err := f.Stat(); err != nil || st.Size() < o.Rozmiar {
		return errKopia
	}
	if _, err := f.WriteAt(glowa, 0); err != nil {
		return err
	}
	if err := f.Truncate(o.Rozmiar); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	a := &archiwum{f: f}
	return a.czytaj() // sprawdza sumę spisu plików
}

// oczysc doprowadza grę do oryginału, jeśli jest w niej spolszczenie albo przerwany zapis.
func oczysc(d, stan string) error {
	if stan == stanBrak {
		return nil
	}
	z := znacznik{}
	if stan != stanPrzerwane {
		var err error
		if z, err = zainstalowane(d); err != nil {
			return err
		}
	}
	return przywroc(d, z)
}

// instaluj wgrywa łatkę do gry. Wszystko, co może się nie udać, liczy przed pierwszą zmianą w pliku.
func instaluj(dir string, w wydanie) error {
	stan, err := sprawdz(dir, w)
	if err != nil {
		return err
	}
	if stan == stanNowsze {
		return errNowsza
	}
	d, _ := folderPlikow(dir)
	if err := graWylaczona(d); err != nil {
		return err
	}
	l, err := czytajLatke(w.dane)
	if err != nil {
		return err
	}
	if err := oczysc(d, stan); err != nil {
		return err
	}
	a, err := otworzArchiwum(filepath.Join(d, gra.PlikGry), os.O_RDWR)
	if err != nil {
		return err
	}
	defer a.f.Close()

	nowe, kolejnosc, err := l.pliki(a)
	if err != nil {
		return err
	}
	// Pierwszy przebieg daje długość nowego nagłówka, a od niej zależy, ile oryginału skopiować.
	kolejnosc = append(kolejnosc, wpisZnacznika)
	nowe[wpisZnacznika] = nil
	glowa, _, err := a.dolacz(nowe, kolejnosc)
	if err != nil {
		return err
	}
	stara := make([]byte, max(int64(len(glowa)), a.glowa))
	if _, err := a.f.ReadAt(stara, 0); err != nil {
		return err
	}
	o := opisKopii{Rozmiar: a.rozmiar, Sha256: suma(stara)}
	nowe[wpisZnacznika], _ = json.Marshal(znacznik{w.Wersja, w.Sha256, o.Sha256})
	glowa, ogon, err := a.dolacz(nowe, kolejnosc)
	if err != nil {
		return err
	}
	o.Po = o.Rozmiar + int64(len(ogon))
	opis, _ := json.Marshal(o)
	if err := zapiszPewnie(filepath.Join(d, gra.PlikKopii), append(append(opis, '\n'), stara...)); err != nil {
		return err
	}

	// Od tego miejsca zmienia się plik gry. Najpierw koniec, który bez spisu nic nie znaczy.
	cofnij := func(err error) error {
		a.f.WriteAt(stara, 0)
		a.f.Truncate(o.Rozmiar)
		a.f.Sync()
		return err
	}
	if _, err := a.f.WriteAt(ogon, o.Rozmiar); err != nil {
		return cofnij(err)
	}
	if err := a.f.Sync(); err != nil {
		return cofnij(err)
	}
	if _, err := a.f.WriteAt(glowa, 0); err != nil {
		return cofnij(err)
	}
	if err := a.f.Sync(); err != nil {
		return cofnij(err)
	}
	if err := a.czytaj(); err != nil {
		return cofnij(fmt.Errorf("plik zapisał się z błędem (%w)", err))
	}
	for n, b := range nowe {
		if c, err := a.plik(n); err != nil || !bytes.Equal(b, c) {
			return cofnij(fmt.Errorf("plik zapisał się z błędem (%s)", n))
		}
	}
	ustawJezyk("pl", "")
	return nil
}

// zapiszPewnie nie zostawia pół pliku pod docelową nazwą.
func zapiszPewnie(sciezka string, b []byte) error {
	tmp := sciezka + ".tmp"
	defer os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, sciezka)
}

// odinstaluj przywraca oryginalny plik gry i usuwa kopię.
func odinstaluj(dir string, cel wydanie) error {
	stan, err := sprawdz(dir, cel)
	if err != nil {
		return err
	}
	if stan == stanBrak {
		return errBrak
	}
	d, _ := folderPlikow(dir)
	if err := graWylaczona(d); err != nil {
		return err
	}
	if err := oczysc(d, stan); err != nil {
		return err
	}
	ustawJezyk("en", "pl")
	return os.Remove(filepath.Join(d, gra.PlikKopii))
}

// --- zawartość łatki

type edycja struct {
	Plik  string `json:"plik"`
	Stare string `json:"stare"`
	Nowe  string `json:"nowe"`
}

type latka struct {
	Teksty map[string]string
	Edycje []edycja
	Pliki  map[string][]byte
	nazwy  []string
}

func czytajLatke(b []byte) (l latka, err error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return l, fmt.Errorf("%w: %v", errPobieranie, err)
	}
	l.Pliki = map[string][]byte{}
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "/") {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return l, err
		}
		dane, err := io.ReadAll(io.LimitReader(r, limitPliku))
		r.Close()
		if err != nil {
			return l, fmt.Errorf("%w: %v", errPobieranie, err)
		}
		switch n, plik := strings.CutPrefix(f.Name, "pliki/"); {
		case plik:
			l.Pliki[n] = dane
			l.nazwy = append(l.nazwy, n)
		case f.Name == "teksty.json":
			err = json.Unmarshal(dane, &l.Teksty)
		case f.Name == "edycje.json":
			err = json.Unmarshal(dane, &l.Edycje)
		}
		if err != nil {
			return l, fmt.Errorf("%w: %v", errPobieranie, err)
		}
	}
	if len(l.Teksty) == 0 {
		return l, fmt.Errorf("%w: łatka bez tekstów", errPobieranie)
	}
	slices.Sort(l.nazwy)
	return l, nil
}

// pliki składa z oryginałów gracza i łatki to, co trafi do archiwum.
func (l latka) pliki(a *archiwum) (map[string][]byte, []string, error) {
	nowe, kol := map[string][]byte{}, slices.Clone(l.nazwy)
	for n, b := range l.Pliki {
		nowe[n] = b
	}
	b, err := a.plik("game.bin")
	if err != nil {
		return nil, nil, err
	}
	if b, _, err = dodajPolski(b, l.Teksty, func(n string) bool { _, ok := l.Pliki[n]; return ok }); err != nil {
		return nil, nil, err
	}
	nowe["game.bin"] = b
	// Poprawki w skryptach: jeśli nowa wersja gry ma inny skrypt, zostaje oryginalny.
	zle := map[string]bool{}
	tresc := map[string]string{}
	for _, e := range l.Edycje {
		if _, ok := tresc[e.Plik]; !ok {
			b, err := a.plik(e.Plik)
			if err != nil {
				zle[e.Plik] = true
			}
			tresc[e.Plik] = string(b)
		}
		if strings.Count(tresc[e.Plik], e.Stare) != 1 {
			zle[e.Plik] = true
		}
		tresc[e.Plik] = strings.Replace(tresc[e.Plik], e.Stare, e.Nowe, 1)
	}
	for n, t := range tresc {
		if !zle[n] {
			nowe[n] = []byte(t)
		}
	}
	return nowe, kol, nil
}

// --- język w ustawieniach gry

var reJezyk = regexp.MustCompile(`("language"\s*:\s*")([^"]*)(")`)

// folderUstawien to zmienna, żeby testy nie dotykały prawdziwych ustawień.
var folderUstawien = func() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, gra.Ustawienia)
}

// ustawJezyk zmienia tylko język. Gdy tylkoZ nie jest puste, zmienia go tylko z tego języka.
// Niepowodzenie nie psuje instalacji: język można wybrać w grze.
func ustawJezyk(na, tylkoZ string) {
	p := filepath.Join(folderUstawien(), "settings.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	m := reJezyk.FindSubmatch(b)
	if m == nil || string(m[2]) == na || tylkoZ != "" && string(m[2]) != tylkoZ {
		return
	}
	_ = zapiszPewnie(p, reJezyk.ReplaceAll(b, []byte("${1}"+na+"${3}")))
}
