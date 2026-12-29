package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func klucz(i int) string { return fmt.Sprintf("%032x", i) }

// sztucznyGameBin ma śmieci, tabelę de i es (es ma o jeden tekst więcej) i ciąg dalszy.
func sztucznyGameBin(dodatkowy string) []byte {
	var o bytes.Buffer
	u := func(n int) { binary.Write(&o, binary.LittleEndian, uint32(n)) }
	s := func(t string) { u(len(t)); o.WriteString(t) }
	o.WriteString("początek\x02\x00\x00\x00de śmieci")
	kody := []string{"de", "es"}
	if dodatkowy != "" {
		kody = append(kody, dodatkowy)
	}
	u(len(kody))
	for i, k := range kody {
		s(k)
		u(120 + i)
		for j := 0; j < 120+i; j++ {
			s(klucz(j))
			s(fmt.Sprint("en", j))
			s(k)
			binary.Write(&o, binary.LittleEndian, uint64(j))
		}
		u(2)
		for _, x := range []string{"a", "b"} {
			s("sprites/" + x + ".png")
			s("sprites/" + x + "_" + k + ".png")
			binary.Write(&o, binary.LittleEndian, uint64(1))
		}
		s("Język " + k)
	}
	o.WriteString("koniec")
	return o.Bytes()
}

func sztuczneArchiwum(gameBin []byte) []byte {
	pl := []struct {
		n string
		b []byte
	}{{"pierwszy.png", bytes.Repeat([]byte("p"), 300)}, {"logic/x.js", []byte("a = 1;\nb = 2;\n")}, {"fonts/f.ttf", []byte("stara")}, {"game.bin", gameBin}, {"audio/ą.ogg", bytes.Repeat([]byte("o"), 5000)}}
	dl := 4
	for _, p := range pl {
		dl += 18 + len(p.n)
	}
	var k, d bytes.Buffer
	binary.Write(&k, binary.LittleEndian, uint32(len(pl)))
	for _, p := range pl {
		binary.Write(&k, binary.LittleEndian, uint16(len(p.n)))
		k.WriteString(p.n)
		binary.Write(&k, binary.LittleEndian, [2]uint64{uint64(15 + dl + d.Len()), uint64(len(p.b))})
		d.Write(koduj(p.b))
	}
	var o bytes.Buffer
	o.WriteString(magia)
	binary.Write(&o, binary.LittleEndian, uint32(k.Len()))
	o.Write(k.Bytes())
	binary.Write(&o, binary.LittleEndian, crc32.ChecksumIEEE(k.Bytes()))
	o.Write(d.Bytes())
	return o.Bytes()
}

func nowaGra(t *testing.T) (dir, res string, oryginal []byte) {
	dir = filepath.Join(t.TempDir(), "Gra ze spacją i ą")
	res = filepath.Join(dir, gra.Podfolder)
	os.MkdirAll(res, 0o755)
	oryginal = sztuczneArchiwum(sztucznyGameBin(""))
	os.WriteFile(filepath.Join(res, gra.PlikGry), oryginal, 0o644)
	os.WriteFile(filepath.Join(res, gra.Program), []byte("exe"), 0o755)
	ust := t.TempDir()
	os.WriteFile(filepath.Join(ust, "settings.json"), []byte(`{"musicVolume": 0.3,"language": "es","clickToSkip": true}`), 0o644)
	stary := folderUstawien
	folderUstawien = func() string { return ust }
	t.Cleanup(func() { folderUstawien = stary })
	return
}

func paczka(tekst string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	teksty, _ := json.Marshal(map[string]string{klucz(0): tekst, klucz(120): "ostatni"})
	ed, _ := json.Marshal([]edycja{{"logic/x.js", "a = 1;\n", "a = 1;\npl = 3;\n"}, {"logic/x.js", "b = 2;\n", "b = 5;\n"}, {"logic/brak.js", "x", "y"}})
	for _, p := range [][2]string{{"teksty.json", string(teksty)}, {"edycje.json", string(ed)}, {"pliki/fonts/f.ttf", "nowa czcionka"}, {"pliki/sprites/a_pl.png", "obrazek"}} {
		f, _ := z.Create(p[0])
		f.Write([]byte(p[1]))
	}
	z.Close()
	return b.Bytes()
}

func nowe(wersja, tekst string) wydanie { return wydanie{Wersja: wersja, Sha256: suma(paczka(tekst))} }

// serwer udaje folder pobierz/ na GitHubie. Pusta paczka oznacza awarię pobierania.
func serwer(t *testing.T, w wydanie, wPaczce []byte) wydanie {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/"+plikWersji:
			json.NewEncoder(o).Encode(w)
		case r.URL.Path == "/"+gra.Paczka && wPaczce != nil:
			o.Write(wPaczce)
		default:
			http.Error(o, "awaria", 500)
		}
	}))
	stary := adresPobierania
	adresPobierania = s.URL + "/"
	t.Cleanup(func() { s.Close(); adresPobierania = stary })
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	return cel
}

func zwykly(t *testing.T, wersja, tekst string) wydanie {
	t.Helper()
	return serwer(t, nowe(wersja, tekst), paczka(tekst))
}

func maStan(t *testing.T, dir string, cel wydanie, chce string) {
	t.Helper()
	if s, err := sprawdz(dir, cel); err != nil || s != chce {
		t.Fatalf("stan %q (%v), miał być %q", s, err, chce)
	}
}

func jezykGry() string {
	b, _ := os.ReadFile(filepath.Join(folderUstawien(), "settings.json"))
	return string(b)
}

func jakOryginal(t *testing.T, res string, oryginal []byte) {
	t.Helper()
	if b, _ := os.ReadFile(filepath.Join(res, gra.PlikGry)); !bytes.Equal(b, oryginal) {
		t.Fatal("plik gry nie jest taki jak przed instalacją")
	}
	if e, _ := os.ReadDir(res); len(e) != 2 {
		t.Fatal("zostały śmieci", e)
	}
}

// maPolski sprawdza zawartość archiwum po instalacji.
func maPolski(t *testing.T, res, tekst string) {
	t.Helper()
	a, err := otworzArchiwum(filepath.Join(res, gra.PlikGry), os.O_RDONLY)
	if err != nil {
		t.Fatal(err)
	}
	defer a.f.Close()
	for n, chce := range map[string]string{"logic/x.js": "a = 1;\npl = 3;\nb = 5;\n", "fonts/f.ttf": "nowa czcionka", "sprites/a_pl.png": "obrazek",
		"pierwszy.png": strings.Repeat("p", 300), "audio/ą.ogg": strings.Repeat("o", 5000)} {
		if b, err := a.plik(n); err != nil || string(b) != chce {
			t.Fatal(n, err, len(b))
		}
	}
	b, err := a.plik("game.bin")
	if err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(b, []byte("\x03\x00\x00\x00\x02\x00\x00\x00de"))
	l, koniec, ok := jezyki(b, i)
	if !ok || len(l) != 3 || l[2].kod != "pl" || string(b[koniec:]) != "koniec" || len(l[2].teksty) != 121 {
		t.Fatal("zła tabela języków", ok, len(l))
	}
	if l[2].obrazy[0].ich != "sprites/a_pl.png" || l[2].obrazy[1].ich != "sprites/b.png" {
		t.Fatal(l[2].obrazy)
	}
	if !bytes.Contains(b, []byte(tekst)) || !bytes.Contains(b, []byte("ostatni")) {
		t.Fatal("brak polskiego tekstu")
	}
}

func TestPelnyCykl(t *testing.T) {
	dir, res, ory := nowaGra(t)
	cel := zwykly(t, "1.3", "a jeden")
	maStan(t, dir, cel, stanBrak)
	ostatni := 0
	if err := wgraj(dir, cel, func(p int) { ostatni = p }); err != nil || ostatni != 100 {
		t.Fatal(err, ostatni)
	}
	maStan(t, dir, cel, stanAktualne)
	maStan(t, res, cel, stanAktualne) // wskazany od razu podfolder
	maPolski(t, res, "a jeden")
	if jezykGry() != `{"musicVolume": 0.3,"language": "pl","clickToSkip": true}` {
		t.Fatal(jezykGry())
	}
	st1, _ := os.Stat(filepath.Join(res, gra.PlikGry))

	nowszy := zwykly(t, "1.10", "b dwa")
	maStan(t, dir, nowszy, stanStarsze)
	for i := 0; i < 3; i++ { // kolejne instalacje nie powiększają pliku gry
		if err := wgraj(dir, nowszy, nil); err != nil {
			t.Fatal(err)
		}
	}
	maPolski(t, res, "b dwa")
	if st2, _ := os.Stat(filepath.Join(res, gra.PlikGry)); st2.Size() > st1.Size()+10 {
		t.Fatal("plik gry rośnie", st1.Size(), st2.Size())
	}

	// GitHub może przez chwilę podawać poprzedni opis: nie wolno cofnąć gry.
	maStan(t, dir, cel, stanNowsze)
	if err := wgraj(dir, cel, nil); !errors.Is(err, errNowsza) {
		t.Fatal("cofnęło", err)
	}
	if err := odinstaluj(dir, nowszy); err != nil {
		t.Fatal(err)
	}
	jakOryginal(t, res, ory)
	if !strings.Contains(jezykGry(), `"language": "en"`) {
		t.Fatal(jezykGry())
	}
	if !errors.Is(odinstaluj(dir, nowszy), errBrak) {
		t.Fatal("brak błędu")
	}
}

func TestBezInternetu(t *testing.T) {
	dir, res, ory := nowaGra(t)
	if err := wgraj(dir, zwykly(t, "1.3", "a jeden"), nil); err != nil {
		t.Fatal(err)
	}
	adresPobierania = "http://127.0.0.1:1/"
	cel, err := najnowsze()
	if !errors.Is(err, errPobieranie) || cel.znane() {
		t.Fatal(cel, err)
	}
	maStan(t, dir, cel, stanAktualne) // można grać
	if err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) {
		t.Fatal(err)
	}
	maPolski(t, res, "a jeden")
	if err := odinstaluj(dir, cel); err != nil {
		t.Fatal(err)
	}
	jakOryginal(t, res, ory)
	if err := wgraj(dir, cel, nil); !errors.Is(err, errPobieranie) {
		t.Fatal(err)
	}
	jakOryginal(t, res, ory)
}

func TestZlaPaczkaNiczegoNieZmienia(t *testing.T) {
	smiec := []byte("to nie zip")
	for nazwa, c := range map[string]struct {
		w      wydanie
		paczka []byte
		blad   error
	}{
		"awaria":   {nowe("1.4", "b"), nil, errPobieranie},
		"zła suma": {nowe("1.4", "b"), paczka("inna"), errSuma},
		"nie zip":  {wydanie{Wersja: "1.4", Sha256: suma(smiec)}, smiec, errPobieranie},
	} {
		t.Run(nazwa, func(t *testing.T) {
			dir, res, _ := nowaGra(t)
			if err := wgraj(dir, zwykly(t, "1.3", "a jeden"), nil); err != nil {
				t.Fatal(err)
			}
			if err := wgraj(dir, serwer(t, c.w, c.paczka), nil); !errors.Is(err, c.blad) {
				t.Fatal(err)
			}
			maPolski(t, res, "a jeden")
		})
	}
}

// Prąd mógł zgasnąć w dowolnym miejscu zapisu nowego spisu plików.
func TestPrzerwanyZapis(t *testing.T) {
	dir, res, ory := nowaGra(t)
	cel := zwykly(t, "1.3", "a jeden")
	p := filepath.Join(res, gra.PlikGry)
	for _, naprawa := range []bool{true, false} {
		if err := wgraj(dir, cel, nil); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p)
		copy(b, ory[:100]) // początek stary, reszta spisu nowa
		os.WriteFile(p, b, 0o644)
		maStan(t, dir, cel, stanPrzerwane)
		if naprawa {
			if err := wgraj(dir, cel, nil); err != nil {
				t.Fatal(err)
			}
			maPolski(t, res, "a jeden")
		}
		if err := odinstaluj(dir, cel); err != nil {
			t.Fatal(err)
		}
		jakOryginal(t, res, ory)
	}
	// Zapisał się koniec, a spis jeszcze nie: gra działa po staremu.
	if err := os.WriteFile(p, append(bytes.Clone(ory), "resztki"...), 0o644); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, cel, stanBrak)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maPolski(t, res, "a jeden")
}

// Steam podmienił assets.dat na nową wersję: stara kopia nie może jej zepsuć.
func TestAktualizacjaGry(t *testing.T) {
	dir, res, _ := nowaGra(t)
	cel := zwykly(t, "1.3", "a jeden")
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	nowa := sztuczneArchiwum(append([]byte("nowa wersja gry, dłuższa"), sztucznyGameBin("")...))
	os.WriteFile(filepath.Join(res, gra.PlikGry), nowa, 0o644)
	maStan(t, dir, cel, stanBrak)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maPolski(t, res, "a jeden")
	if err := odinstaluj(dir, cel); err != nil {
		t.Fatal(err)
	}
	jakOryginal(t, res, nowa)
}

func TestBrakKopii(t *testing.T) {
	dir, res, _ := nowaGra(t)
	cel := zwykly(t, "1.3", "a jeden")
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(res, gra.PlikKopii), []byte("{}\nzepsuta"), 0o644)
	if err := odinstaluj(dir, cel); !errors.Is(err, errKopia) {
		t.Fatal(err)
	}
	maPolski(t, res, "a jeden") // gra działa dalej
}

func TestGraKtorejNieZnamy(t *testing.T) {
	for nazwa, c := range map[string]struct {
		b    []byte
		blad error
	}{"oficjalny polski": {sztuczneArchiwum(sztucznyGameBin("pl")), errMaPolski}, "inny game.bin": {sztuczneArchiwum([]byte("co innego")), errFormat}, "inne archiwum": {[]byte("co innego zupełnie"), errZepsute}} {
		t.Run(nazwa, func(t *testing.T) {
			dir, res, _ := nowaGra(t)
			os.WriteFile(filepath.Join(res, gra.PlikGry), c.b, 0o644)
			if err := wgraj(dir, zwykly(t, "1.3", "a"), nil); !errors.Is(err, c.blad) {
				t.Fatal(err)
			}
			jakOryginal(t, res, c.b)
		})
	}
}

func TestZlyFolder(t *testing.T) {
	d := t.TempDir()
	w := zwykly(t, "1.3", "a")
	if !errors.Is(wgraj(d, w, nil), errBrakGry) || !errors.Is(wgraj("", w, nil), errBrakGry) {
		t.Fatal("zainstalowało poza grą")
	}
}

func TestFolderTestowy(t *testing.T) {
	d := t.TempDir()
	stary := folderTestowy
	folderTestowy = func() string { return d }
	defer func() { folderTestowy = stary }()
	b, _ := json.Marshal(nowe("1.7", "z dysku"))
	os.WriteFile(filepath.Join(d, plikWersji), b, 0o644)
	os.WriteFile(filepath.Join(d, gra.Paczka), paczka("z dysku"), 0o644)
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	dir, res, _ := nowaGra(t)
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maPolski(t, res, "z dysku")
}

func TestZlyOpisWersji(t *testing.T) {
	for _, s := range []string{`{}`, `{"wersja":"9"}`, `{"wersja":"<b>9</b>","sha256":"` + suma(nil) + `"}`, `{"wersja":"9","sha256":"../x"}`, `<html>`} {
		h := httptest.NewServer(http.HandlerFunc(func(o http.ResponseWriter, r *http.Request) { o.Write([]byte(s)) }))
		stary := adresPobierania
		adresPobierania = h.URL + "/"
		if w, err := najnowsze(); err == nil || w.znane() {
			t.Error("przyjęło zły opis", s)
		}
		h.Close()
		adresPobierania = stary
	}
}

func TestNowsza(t *testing.T) {
	for _, c := range []struct {
		a, b string
		chce bool
	}{{"1.1", "1.0", true}, {"1.0", "1.1", false}, {"1.1", "1.1", false}, {"1.10", "1.9", true}, {"1.1.1", "1.1", true}, {"", "1.0", false}} {
		if nowsza(c.a, c.b) != c.chce {
			t.Errorf("nowsza(%q, %q) != %v", c.a, c.b, c.chce)
		}
	}
}

func TestBiblioteki(t *testing.T) {
	got := bibliotekiSteam("\"libraryfolders\"\n{\n\t\"1\"\n\t{\n\t\t\"path\"\t\t\"D:\\\\Gry\"\n\t}\n}")
	if len(got) != 1 || got[0] != `D:\Gry` {
		t.Fatal(got)
	}
}

// Nazwa i wersja we właściwościach pliku mają zgadzać się z programem.
func TestWinres(t *testing.T) {
	b, _ := os.ReadFile("winres/winres.json")
	for _, s := range []string{gra.Tytul, `"FileVersion": "` + wersjaLaunchera + `"`} {
		if !strings.Contains(string(b), s) {
			t.Error("brak w winres.json:", s)
		}
	}
}

// Prawdziwa gra (KOPIA!) i prawdziwa paczka z pobierz/: GRA=folder go test -run PrawdziwaGra
func TestPrawdziwaGra(t *testing.T) {
	dir := os.Getenv("GRA")
	if dir == "" {
		t.Skip("bez GRA=")
	}
	stary, ust := folderTestowy, folderUstawien
	folderTestowy = func() string { return cmp.Or(os.Getenv("POBIERZ"), "pobierz") }
	folderUstawien = func() string { return t.TempDir() }
	defer func() { folderTestowy, folderUstawien = stary, ust }()
	cel, err := najnowsze()
	if err != nil {
		t.Fatal(err)
	}
	if stan, err := sprawdz(dir, cel); err != nil {
		t.Fatal(err)
	} else if stan == stanBrak {
		w, _ := pobrane(cel, nil)
		l, err := czytajLatke(w.dane)
		if err != nil {
			t.Fatal(err)
		}
		d, err := folderPlikow(dir)
		if err != nil {
			t.Fatal(err)
		}
		a, err := otworzArchiwum(filepath.Join(d, gra.PlikGry), os.O_RDONLY)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := a.plik("game.bin")
		if _, brak, err := dodajPolski(b, l.Teksty, func(string) bool { return true }); err != nil || brak != 0 {
			t.Fatal("teksty bez przekładu:", brak, err)
		}
		n, _, err := l.pliki(a)
		if err != nil || n["logic/credits.js"] == nil || n["ui/settings.js"] == nil {
			t.Fatal("poprawki skryptów nie pasują", err)
		}
		a.f.Close()
	} else {
		maStan(t, dir, cel, stanStarsze)
	}
	if err := wgraj(dir, cel, nil); err != nil {
		t.Fatal(err)
	}
	maStan(t, dir, cel, stanAktualne)
}

// Usuwanie z prawdziwej kopii gry: GRA=folder USUN=1 go test -run PrawdziweUsuwanie
func TestPrawdziweUsuwanie(t *testing.T) {
	if os.Getenv("GRA") == "" || os.Getenv("USUN") == "" {
		t.Skip("bez GRA= i USUN=")
	}
	if err := odinstaluj(os.Getenv("GRA"), wydanie{}); err != nil {
		t.Fatal(err)
	}
}
