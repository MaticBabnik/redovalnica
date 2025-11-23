# `redovalnica`

Modul za vodenje redovalnice.

## Uporaba

```go
func main() {
    studenti := make(map[string]redovalnica.Student)

    studenti["63230010"] = redovalnica.Student{Ime: "Matic", Priimek: "Babnik", Ocene: []int{10, 10, 10, 10, 10, 10}}
    studenti["63230011"] = redovalnica.Student{Ime: "Matic", Priimek: "Cabnik", Ocene: []int{10, 10, 10, 10, 10}}
    studenti["63230012"] = redovalnica.Student{Ime: "Matic", Priimek: "Dabnik", Ocene: []int{10, 10, 10, 10}}
    studenti["63230013"] = redovalnica.Student{Ime: "Matic", Priimek: "Eabnik", Ocene: []int{10, 1, 1, 1, 1, 1}}
    studenti["63230014"] = redovalnica.Student{Ime: "Matic", Priimek: "Fabnik", Ocene: []int{6, 7, 6, 7, 6, 7, 6, 7}}
    studenti["63230015"] = redovalnica.Student{Ime: "Matic", Priimek: "Gabnik", Ocene: []int{}}

    redovalnica.IzpisRedovalnice(studenti)

    fmt.Print("\nDodajam ocene Gabniku\n\n")

    for range 6 {
        err := redovalnica.DodajOceno(studenti, "63230015", 9)

        if err != nil {
            fmt.Fprintln(os.Stderr, err)
        }
    }

    redovalnica.IzpisRedovalnice(studenti)

    fmt.Print("\nKoncni uspeh:\n\n")
    redovalnica.IzpisiKoncniUspeh(studenti)
}
```
