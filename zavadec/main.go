package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"unicode/utf8"
)

const verze = "3.0"

//go:embed knihovna/*.cestina
var soubory embed.FS

var knihovny = map[string]string{}

func nactiKnihovny() {
	d, _ := soubory.ReadDir("knihovna")
	for _, f := range d {
		b, _ := soubory.ReadFile("knihovna/" + f.Name())
		knihovny[strings.TrimSuffix(f.Name(), ".cestina")] = string(b)
	}
	m := novyModul(&Soubor{jmeno: "knihovna", knihovna: true}, "")
	if v := (&Beh{m: m}).spust(knihovny["zaklad"]); v != nil {
		panic(v.Error())
	}
	delete(knihovny, "zaklad")
	for jm, g := range m.g {
		if g.h != nedef && !strings.HasPrefix(jm, "_") {
			vestavene[jm] = g
			if n := norm(jm); jm == strings.ToLower(jm) && n != jm {
				vestaveneBez[n] = g
			}
		}
	}
}

type Beh struct {
	m      *Modul
	neupl  bool
	posl   V
	ukazat bool
}

func (b *Beh) spust(zdroj string) (chyba *Vyjimka) {
	defer func() {
		if x := recover(); x != nil {
			switch c := x.(type) {
			case *Vyjimka:
				chyba = c
			case *Neuplny:
				chyba, b.neupl = c.v, true
			default:
				panic(x)
			}
		}
		volani = volani[:0]
		vystup.Flush()
	}()
	b.neupl = false
	u, z := b.m.preloz(zdroj, 1)
	if b.ukazat && len(u.a) > 0 && u.a[len(u.a)-1].t == "vyraz" {
		k := u.a[len(u.a)-1]
		u.a = u.a[:len(u.a)-1]
		p := z.blok(u)
		v := z.vyraz(k.a[0])
		f := &Ram{l: make([]V, z.n)}
		p(f)
		if h := v(f); h != nil {
			pisText(naText(h, true, 0) + "\n")
		}
		return nil
	}
	k := z.blok(u)
	k(&Ram{l: make([]V, z.n)})
	return nil
}

func interaktivne() {
	fmt.Println("Čeština " + verze + ". Piš příkazy, prázdný řádek zruší rozepsaný blok, Ctrl+C ukončí.")
	fmt.Println("Program ze souboru spustíš takhle: spusť C:/cesta/k/souboru.cestina")
	b, zasobnik := &Beh{m: novyModul(&Soubor{}, ""), ukazat: true}, ""
	for {
		vyzva := ">>> "
		if zasobnik != "" {
			vyzva = "... "
		}
		radek, ok := ctiRadek(vyzva)
		if !ok {
			fmt.Println()
			return
		}
		if zasobnik != "" && strings.TrimSpace(radek) == "" {
			zasobnik = ""
			continue
		}
		if cesta, ano := prikazSpust(radek); ano && zasobnik == "" {
			if cesta == "" {
				fmt.Println("Napiš za to cestu k souboru, třeba: spusť C:/programy/hra.cestina")
			} else {
				spustSoubor(najdiSoubor(cesta))
			}
			continue
		}
		zasobnik += radek + "\n"
		if ch := b.spust(zasobnik); ch != nil {
			if b.neupl {
				continue
			}
			fmt.Println(ch.Error())
		}
		zasobnik = ""
	}
}

func prikazSpust(radek string) (cesta string, ano bool) {
	radek = strings.TrimSpace(slozHacky.Replace(radek))
	slovo, zbytek, _ := strings.Cut(radek, " ")
	zbytek = strings.TrimSpace(zbytek)
	if norm(slovo) == "spust" {
		if strings.HasPrefix(zbytek, "=") {
			return "", false
		}
		return strings.Trim(zbytek, `"`), true
	}
	cesta = strings.Trim(radek, `"`)
	if strings.HasSuffix(strings.ToLower(cesta), ".cestina") && !strings.Contains(cesta, `"`) {
		return cesta, true
	}
	return "", false
}

func najdiSoubor(cesta string) string {
	for _, p := range []string{"", ".cestina", ".txt", ".cestina.txt"} {
		if s, err := os.Stat(cesta + p); err == nil && !s.IsDir() {
			return cesta + p
		}
	}
	return cesta
}

func spustSoubor(cesta string) int {
	b, err := os.ReadFile(cesta)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Chyba: soubor '%s' nejde otevřít\n", cesta)
		return 1
	}
	if !utf8.Valid(b) {
		fmt.Fprintln(os.Stderr, "Chyba: soubor není uložený v kódování UTF-8")
		return 1
	}
	if c, err := filepath.Abs(cesta); err == nil {
		slozkaProgramu = filepath.Dir(c) + string(os.PathSeparator)
	}
	for k := range moduly {
		delete(moduly, k)
	}
	if ch := (&Beh{m: novyModul(&Soubor{}, cesta)}).spust(string(b)); ch != nil {
		fmt.Fprintln(os.Stderr, ch.Error())
		return 1
	}
	return 0
}

func main() {
	debug.SetMaxStack(4 << 30)
	debug.SetGCPercent(300)
	pripravTerminal()
	nactiKnihovny()
	if len(os.Args) < 2 {
		interaktivne()
		return
	}
	argumenty = os.Args[2:]
	kod := spustSoubor(najdiSoubor(os.Args[1]))
	if vlastniOkno() {
		ctiRadek("\nHotovo, Enter zavře okno.")
	}
	konec(kod)
}
