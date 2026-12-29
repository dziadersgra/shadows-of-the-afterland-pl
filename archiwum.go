package main

// Format plików gry: assets.dat (archiwum "TUNANTE") i game.bin (tabela języków).
// Tu nie ma nic o oknie ani o pobieraniu.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strings"
)

const magia = "TUNANTE"

var (
	errFormat   = errors.New("ten plik gry ma budowę, której nie znam")
	errMaPolski = errors.New("gra ma już język polski")
)

type wpis struct {
	nazwa   string
	gdzie   uint64
	rozmiar uint64
}

type archiwum struct {
	f       *os.File
	rozmiar int64
	glowa   int64 // długość nagłówka z katalogiem i sumą
	wpisy   []wpis
}

// koduj zamienia bajty na postać z archiwum i z powrotem.
func koduj(b []byte) []byte {
	o := make([]byte, len(b))
	for i, x := range b {
		o[i] = x ^ 0xAA
	}
	return o
}

func otworzArchiwum(sciezka string, tryb int) (*archiwum, error) {
	f, err := os.OpenFile(sciezka, tryb, 0)
	if err != nil {
		return nil, err
	}
	a := &archiwum{f: f}
	if err := a.czytaj(); err != nil {
		f.Close()
		return nil, err
	}
	return a, nil
}

func (a *archiwum) czytaj() error {
	st, err := a.f.Stat()
	if err != nil {
		return err
	}
	a.rozmiar = st.Size()
	p := make([]byte, 11)
	if _, err := a.f.ReadAt(p, 0); err != nil || string(p[:7]) != magia {
		return errFormat
	}
	n := int64(binary.LittleEndian.Uint32(p[7:]))
	if n < 4 || n > 64<<20 || 15+n > a.rozmiar {
		return errFormat
	}
	d := make([]byte, n+4)
	if _, err := a.f.ReadAt(d, 11); err != nil {
		return err
	}
	if crc32.ChecksumIEEE(d[:n]) != binary.LittleEndian.Uint32(d[n:]) {
		return errFormat
	}
	d = d[:n]
	a.glowa, a.wpisy = 15+n, nil
	ile := binary.LittleEndian.Uint32(d)
	d = d[4:]
	for i := uint32(0); i < ile; i++ {
		if len(d) < 2 {
			return errFormat
		}
		l := int(binary.LittleEndian.Uint16(d))
		if len(d) < 18+l {
			return errFormat
		}
		w := wpis{string(d[2 : 2+l]), binary.LittleEndian.Uint64(d[2+l:]), binary.LittleEndian.Uint64(d[10+l:])}
		if w.gdzie > uint64(a.rozmiar) || w.rozmiar > uint64(a.rozmiar)-w.gdzie {
			return errFormat
		}
		a.wpisy = append(a.wpisy, w)
		d = d[18+l:]
	}
	if len(d) != 0 {
		return errFormat
	}
	return nil
}

func (a *archiwum) plik(nazwa string) ([]byte, error) {
	for _, w := range a.wpisy {
		if w.nazwa == nazwa {
			b, err := io.ReadAll(io.NewSectionReader(a.f, int64(w.gdzie), int64(w.rozmiar)))
			if err == nil && uint64(len(b)) != w.rozmiar {
				err = io.ErrUnexpectedEOF
			}
			return koduj(b), err
		}
	}
	return nil, fmt.Errorf("%w: brak %s", errFormat, nazwa)
}

// dolacz liczy nowy nagłówek i dane do dopisania na końcu. Niczego nie zapisuje.
// Pliki, na które wszedłby dłuższy nagłówek, są przepisywane na koniec.
func (a *archiwum) dolacz(nowe map[string][]byte, kolejnosc []string) (glowa, ogon []byte, err error) {
	jest := map[string]bool{}
	for _, w := range a.wpisy {
		jest[w.nazwa] = true
	}
	w2 := append([]wpis{}, a.wpisy...)
	for _, n := range kolejnosc {
		if !jest[n] {
			w2 = append(w2, wpis{nazwa: n})
		}
	}
	dl := 4
	for _, w := range w2 {
		dl += 18 + len(w.nazwa)
	}
	var k, o bytes.Buffer
	binary.Write(&k, binary.LittleEndian, uint32(len(w2)))
	for _, w := range w2 {
		b, ok := nowe[w.nazwa]
		if ok {
			b = koduj(b)
		} else if w.gdzie < uint64(15+dl) {
			b = make([]byte, w.rozmiar)
			if _, err := a.f.ReadAt(b, int64(w.gdzie)); err != nil {
				return nil, nil, err
			}
			ok = true
		}
		if ok {
			w.gdzie, w.rozmiar = uint64(a.rozmiar)+uint64(o.Len()), uint64(len(b))
			o.Write(b)
		}
		binary.Write(&k, binary.LittleEndian, uint16(len(w.nazwa)))
		k.WriteString(w.nazwa)
		binary.Write(&k, binary.LittleEndian, [2]uint64{w.gdzie, w.rozmiar})
	}
	var g bytes.Buffer
	g.WriteString(magia)
	binary.Write(&g, binary.LittleEndian, uint32(k.Len()))
	g.Write(k.Bytes())
	binary.Write(&g, binary.LittleEndian, crc32.ChecksumIEEE(k.Bytes()))
	if k.Len() != dl {
		return nil, nil, errFormat
	}
	return g.Bytes(), o.Bytes(), nil
}

type tekst struct {
	klucz, en string
	czas      uint64
}
type obraz struct {
	en, ich string
	czas    uint64
}
type jezyk struct {
	kod    string
	teksty []tekst
	obrazy []obraz
}

// czytnik czyta game.bin. Wyjście poza dane albo dziwna długość to panika, łapana w jezyki.
type czytnik struct {
	b []byte
	o int
}

func (c *czytnik) u32() int {
	v := binary.LittleEndian.Uint32(c.b[c.o:])
	c.o += 4
	if v > 1<<20 {
		panic("liczba")
	}
	return int(v)
}
func (c *czytnik) u64() uint64 { v := binary.LittleEndian.Uint64(c.b[c.o:]); c.o += 8; return v }
func (c *czytnik) s() string   { n := c.u32(); s := string(c.b[c.o : c.o+n]); c.o += n; return s }

// jezyki czyta tabelę języków od miejsca i. Zwraca też jej koniec.
func jezyki(b []byte, i int) (l []jezyk, koniec int, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	c := &czytnik{b, i}
	ile := c.u32()
	if ile < 1 || ile > 40 {
		return nil, 0, false
	}
	for ; ile > 0; ile-- {
		j := jezyk{kod: c.s()}
		if len(j.kod) < 2 || len(j.kod) > 8 {
			return nil, 0, false
		}
		for n := c.u32(); n > 0; n-- {
			t := tekst{klucz: c.s(), en: c.s()}
			c.s()
			t.czas = c.u64()
			if len(t.klucz) < 1 || len(t.klucz) > 200 {
				return nil, 0, false
			}
			j.teksty = append(j.teksty, t)
		}
		for n := c.u32(); n > 0; n-- {
			j.obrazy = append(j.obrazy, obraz{c.s(), c.s(), c.u64()})
		}
		c.s() // nazwa języka
		l = append(l, j)
	}
	return l, c.o, true
}

// dodajPolski dopisuje do game.bin język "pl". Nieznane teksty zostają po angielsku.
func dodajPolski(b []byte, teksty map[string]string, maPlik func(string) bool) (wynik []byte, brakuje int, err error) {
	wzor := []byte("\x02\x00\x00\x00de")
	for od := 0; ; {
		i := bytes.Index(b[od:], wzor)
		if i < 0 {
			return nil, 0, errFormat
		}
		i += od
		od = i + 1
		if i < 4 {
			continue
		}
		l, koniec, ok := jezyki(b, i-4)
		if !ok || len(l[0].teksty) < 100 {
			continue
		}
		wzorzec := l[0]
		for _, j := range l {
			if strings.HasPrefix(j.kod, "pl") {
				return nil, 0, errMaPolski
			}
			if len(j.teksty) > len(wzorzec.teksty) {
				wzorzec = j
			}
		}
		var o bytes.Buffer
		u32 := func(n int) { binary.Write(&o, binary.LittleEndian, uint32(n)) }
		s := func(t string) { u32(len(t)); o.WriteString(t) }
		o.Write(b[:i-4])
		u32(len(l) + 1)
		o.Write(b[i:koniec])
		s("pl")
		u32(len(wzorzec.teksty))
		for _, t := range wzorzec.teksty {
			pl, jest := teksty[t.klucz]
			if !jest {
				pl = t.en
				brakuje++
			}
			s(t.klucz)
			s(t.en)
			s(pl)
			binary.Write(&o, binary.LittleEndian, t.czas)
		}
		u32(len(wzorzec.obrazy))
		for _, x := range wzorzec.obrazy {
			pl := strings.Replace(x.ich, "_"+wzorzec.kod, "_pl", 1)
			if !maPlik(pl) {
				pl = x.en
			}
			s(x.en)
			s(pl)
			binary.Write(&o, binary.LittleEndian, x.czas)
		}
		s("Polski")
		o.Write(b[koniec:])
		return o.Bytes(), brakuje, nil
	}
}
