package redovalnica

import (
	"errors"
	"fmt"
)

// Student predstavlja studenta z imenom, priimkom in seznamom ocen.
type Student struct {
	Ime     string
	Priimek string
	Ocene   []int
}

// DodajOceno doda oceno študentu z dano vpisno številko.
func DodajOceno(studenti map[string]Student, vpisnaStevilka string, ocena int) error {
	if ocena < 0 || ocena > 10 {
		return errors.New("Ocena ni veljavna")
	}

	if student, o := studenti[vpisnaStevilka]; o {
		student.Ocene = append(student.Ocene, ocena)
		studenti[vpisnaStevilka] = student
		return nil
	}

	return errors.New("Student ne obstaja")
}

// Povprecje izračuna povprečno oceno študenta z dano vpisno številko.
func Povprecje(studenti map[string]Student, vpisnaStevilka string) float64 {
	if student, o := studenti[vpisnaStevilka]; o {
		if len(student.Ocene) < 6 {
			return 0.0
		}

		var s float64 = 0.0

		for _, ocena := range student.Ocene {
			s += float64(ocena)
		}

		return s / float64(len(student.Ocene))
	}

	return -1.0
}

// IzpisRedovalnice izpiše vse študente in njihove ocene.
func IzpisRedovalnice(studenti map[string]Student) {
	for vpisna, student := range studenti {
		fmt.Printf("Vpisna številka: %s, Ime: %s, Priimek: %s, Ocene: %v\n", vpisna, student.Ime, student.Priimek, student.Ocene)
	}
}

// IzpisiKoncniUspeh izpiše končni uspeh vseh študentov.
func IzpisiKoncniUspeh(studenti map[string]Student) {
	for vpisna, student := range studenti {
		povprecje := Povprecje(studenti, vpisna)

		var a string = "Neuspesen student"

		if povprecje >= 9.0 {
			a = "Odlicen student"
		} else if povprecje >= 6.0 {
			a = "Povprecen student"
		}

		fmt.Printf("%s %s: povprecna ocena %.1f -> %s\n", student.Ime, student.Priimek, povprecje, a)
	}
}
