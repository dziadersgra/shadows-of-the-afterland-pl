package main

import (
	_ "embed"
	"encoding/json"
)

//go:embed wyglad/gra.json
var graJSON []byte

// gra to wszystko, co zależy od konkretnej gry. Dla następnej gry zmienia się wyglad/gra.json,
// obrazki w wyglad/ i nazwy w winres/winres.json.
var gra = func() (g struct {
	Tytul        string   `json:"tytul"`
	Adres        string   `json:"adres"`        // folder z wersja.json i paczką ZIP
	Paczka       string   `json:"paczka"`       // łatka: teksty, obrazki i poprawki
	Projekt      string   `json:"projekt"`      // strona z ręcznym pobieraniem
	Steam        int      `json:"steam"`        // numer gry na Steamie
	Foldery      []string `json:"foldery"`      // nazwy folderu gry w bibliotekach
	Program      string   `json:"program"`      // plik, który uruchamia grę
	Podfolder    string   `json:"podfolder"`    // gdzie w folderze gry leżą jej pliki
	PlikGry      string   `json:"plikGry"`      // w nim gra trzyma wszystkie dane
	PlikKopii    string   `json:"plikKopii"`    // kopia oryginalnego początku tego pliku
	Ustawienia   string   `json:"ustawienia"`   // folder ustawień gry w APPDATA
	DaneProgramu string   `json:"daneProgramu"` // folder w LOCALAPPDATA
	PoInstalacji string   `json:"poInstalacji"`
}) {
	if err := json.Unmarshal(graJSON, &g); err != nil {
		panic("zły plik wyglad/gra.json: " + err.Error())
	}
	return g
}()
