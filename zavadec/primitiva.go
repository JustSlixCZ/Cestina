package main

import (
	"bufio"
	"math"
	"math/rand"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var vystup = bufio.NewWriterSize(os.Stdout, 1<<16)
var klavesnice = bufio.NewReader(os.Stdin)
var argumenty []string
var slozkaProgramu V

var naObrazovku = func() bool {
	s, err := os.Stdout.Stat()
	return err == nil && s.Mode()&os.ModeCharDevice != 0
}()

func pisText(s string) {
	vystup.WriteString(s)
	if naObrazovku {
		vystup.Flush()
	}
}

func ctiRadek(vyzva string) (string, bool) {
	vystup.WriteString(vyzva)
	vystup.Flush()
	s, err := klavesnice.ReadString('\n')
	if err != nil && s == "" {
		return "", false
	}
	return strings.TrimRight(s, "\r\n"), true
}

func chciDruh(r *Pozice, x V, druhy ...string) V {
	for _, d := range druhy {
		if druh(x) == d {
			return x
		}
	}
	selhej(r, "čekal jsem %s, ale dostal jsem %s", strings.Join(druhy, " nebo "), druh(x))
	return nil
}

func cele(x V) (int64, bool) {
	switch x := x.(type) {
	case int64:
		return x, true
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return int64(x), true
		}
	}
	return 0, false
}

func pTxt(r *Pozice, x V) string { return chciDruh(r, x, "text").(string) }
func pSez(r *Pozice, x V) *Seznam {
	return chciDruh(r, x, "seznam").(*Seznam)
}
func pSlo(r *Pozice, x V) *Slovnik { return chciDruh(r, x, "slovník").(*Slovnik) }
func pFlo(r *Pozice, x V) float64  { f := desetinne(chciDruh(r, x, "číslo")); hlidej(f, r); return f }
func pInt(r *Pozice, x V) int64 {
	chciDruh(r, x, "číslo")
	i, ok := cele(x)
	if !ok {
		selhej(r, "tady musí být celé číslo, ne %s", naText(x, true, 0))
	}
	return i
}

func texty(s []string) *Seznam {
	v := &Seznam{p: []V{}}
	for _, x := range s {
		v.p = append(v.p, x)
	}
	return v
}

func fce(f func(float64) float64) func(a []V, r *Pozice) V {
	return func(a []V, r *Pozice) V {
		x := f(pFlo(r, a[0]))
		if math.IsNaN(x) || math.IsInf(x, 0) {
			selhej(r, "výsledek není reálné číslo")
		}
		return x
	}
}

func zaokr(f func(float64) float64) func(a []V, r *Pozice) V {
	return func(a []V, r *Pozice) V {
		if x, ok := chciDruh(r, a[0], "číslo").(float64); ok {
			return zFloatu(f(x), r)
		}
		return a[0]
	}
}

var vzorCisla = regexp.MustCompile(`^[-+]?[0-9]+(\.[0-9]+)?$`)

var primitiva map[string]func(a []V, r *Pozice) V

func init() {
	primitiva = map[string]func(a []V, r *Pozice) V{
		"delka": func(a []V, r *Pozice) V {
			switch x := a[0].(type) {
			case string:
				return int64(utf8.RuneCountInString(x))
			case *Seznam:
				return int64(len(x.p))
			case *Slovnik:
				return int64(len(x.kde))
			}
			chciDruh(r, a[0], "text", "seznam", "slovník")
			return nil
		},
		"napln": func(a []V, r *Pozice) V {
			s := pSez(r, a[0])
			n, ok := a[1].(int64)
			if !ok || n < 1 {
				return false
			}
			for ; n > 0; n-- {
				s.p = append(s.p, a[2])
			}
			return true
		},
		"pridej": func(a []V, r *Pozice) V {
			s := pSez(r, a[0])
			s.p = append(s.p, a[1])
			return nil
		},
		"vloz_na": func(a []V, r *Pozice) V {
			s := pSez(r, a[0])
			i := pInt(r, a[1])
			if i < 0 {
				i += int64(len(s.p))
			}
			if i < 0 || i > int64(len(s.p)) {
				selhej(r, "pozice %s je mimo rozsah, délka je %d", naText(a[1], false, 0), len(s.p))
			}
			s.p = append(s.p, nil)
			copy(s.p[i+1:], s.p[i:])
			s.p[i] = a[2]
			return nil
		},
		"odeber": func(a []V, r *Pozice) V {
			s := pSez(r, a[0])
			if len(s.p) == 0 {
				selhej(r, "seznam je prázdný")
			}
			i := len(s.p) - 1
			if a[1] != nil {
				i = index(len(s.p), a[1], r)
			}
			h := s.p[i]
			copy(s.p[i:], s.p[i+1:])
			s.p[len(s.p)-1] = nil
			s.p = s.p[:len(s.p)-1]
			return h
		},
		"cislo": func(a []V, r *Pozice) V {
			t, ok := chciDruh(r, a[0], "text", "číslo").(string)
			if !ok {
				return a[0]
			}
			s := strings.Replace(strings.TrimSpace(t), ",", ".", 1)
			if !vzorCisla.MatchString(s) {
				return nil
			}
			return ctiCislo(strings.TrimPrefix(s, "+"))
		},
		"text":  func(a []V, r *Pozice) V { return naText(a[0], false, 0) },
		"zapis": func(a []V, r *Pozice) V { return naText(a[0], true, 0) },
		"druh":  func(a []V, r *Pozice) V { return druh(a[0]) },
		"vstup": func(a []V, r *Pozice) V {
			s, ok := ctiRadek(naText(a[0], false, 0))
			if !ok {
				return nil
			}
			return s
		},
		"serad": func(a []V, r *Pozice) V { return nil },
		"nahodne": func(a []V, r *Pozice) V {
			x, y := pInt(r, a[0]), pInt(r, a[1])
			if x > y || y-x < 0 || y-x > 1<<60 {
				selhej(r, "náhodně(od, do) chce od nejvýše do")
			}
			return x + rand.Int63n(y-x+1)
		},
		"odmocnina": func(a []V, r *Pozice) V {
			x := pFlo(r, a[0])
			if x < 0 {
				selhej(r, "odmocnina ze záporného čísla neexistuje")
			}
			return hlidej(math.Sqrt(x), r)
		},
		"zaokrouhli": func(a []V, r *Pozice) V {
			chciDruh(r, a[0], "číslo")
			mist := pInt(r, a[1])
			if mist < 0 || mist > 15 {
				selhej(r, "počet desetinných míst musí být celé číslo od 0 do 15")
			}
			x, ok := a[0].(float64)
			if !ok {
				return a[0]
			}
			if mist > 0 {
				p := math.Pow(10, float64(mist))
				if math.Abs(x)*p > 1e15 {
					return x
				}
				return math.Round(x*p) / p
			}
			return zFloatu(math.Round(x), r)
		},
		"dolu":   zaokr(math.Floor),
		"nahoru": zaokr(math.Ceil),
		"cele":   zaokr(math.Trunc),
		"sin":    fce(math.Sin),
		"cos":    fce(math.Cos),
		"tan":    fce(math.Tan),
		"ln": func(a []V, r *Pozice) V {
			x := pFlo(r, a[0])
			if x <= 0 {
				selhej(r, "logaritmus jde spočítat jen z kladného čísla")
			}
			return math.Log(x)
		},
		"exp":          func(a []V, r *Pozice) V { return hlidej(math.Exp(pFlo(r, a[0])), r) },
		"atan2":        func(a []V, r *Pozice) V { return math.Atan2(pFlo(r, a[0]), pFlo(r, a[1])) },
		"bit_a":        func(a []V, r *Pozice) V { return pInt(r, a[0]) & pInt(r, a[1]) },
		"bit_nebo":     func(a []V, r *Pozice) V { return pInt(r, a[0]) | pInt(r, a[1]) },
		"bit_xor":      func(a []V, r *Pozice) V { return pInt(r, a[0]) ^ pInt(r, a[1]) },
		"posun_vlevo":  func(a []V, r *Pozice) V { return pInt(r, a[0]) << uint(posun(r, a[1])) },
		"posun_vpravo": func(a []V, r *Pozice) V { return pInt(r, a[0]) >> uint(posun(r, a[1])) },
		"bity": func(a []V, r *Pozice) V {
			b := math.Float64bits(pFlo(r, a[0]))
			return &Seznam{[]V{int64(b & 0xffffffff), int64(b >> 32)}}
		},
		"kod": func(a []V, r *Pozice) V {
			s := pTxt(r, a[0])
			if s == "" {
				selhej(r, "prázdný text nemá kód")
			}
			c, _ := utf8.DecodeRuneInString(s)
			return int64(c)
		},
		"znak": func(a []V, r *Pozice) V {
			n := pInt(r, a[0])
			if n < 0 || n > 0x10ffff {
				selhej(r, "kód znaku musí být od 0 do 1114111")
			}
			return string(rune(n))
		},
		"znaky": func(a []V, r *Pozice) V {
			v := &Seznam{p: []V{}}
			for _, c := range pTxt(r, a[0]) {
				v.p = append(v.p, string(c))
			}
			return v
		},
		"bajty": func(a []V, r *Pozice) V {
			v := &Seznam{p: []V{}}
			for _, c := range []byte(pTxt(r, a[0])) {
				v.p = append(v.p, int64(c))
			}
			return v
		},
		"z_bajtu": func(a []V, r *Pozice) V {
			s := pSez(r, a[0])
			b := make([]byte, len(s.p))
			for i, x := range s.p {
				n := pInt(r, x)
				if n < 0 || n > 255 {
					selhej(r, "bajt musí být od 0 do 255, ne %d", n)
				}
				b[i] = byte(n)
			}
			return string(b)
		},
		"hledej": func(a []V, r *Pozice) V {
			t, co, od := []rune(pTxt(r, a[0])), pTxt(r, a[1]), pInt(r, a[2])
			if od < 0 || od > int64(len(t)) {
				return int64(-1)
			}
			z := string(t[od:])
			i := strings.Index(z, co)
			if i < 0 {
				return int64(-1)
			}
			return od + int64(utf8.RuneCountInString(z[:i]))
		},
		"spoj": func(a []V, r *Pozice) V {
			s, o := pSez(r, a[0]), pTxt(r, a[1])
			var b strings.Builder
			for i, x := range s.p {
				if i > 0 {
					b.WriteString(o)
				}
				b.WriteString(naText(x, false, 0))
			}
			return b.String()
		},
		"klice": func(a []V, r *Pozice) V {
			v := &Seznam{p: []V{}}
			pSlo(r, a[0]).projdi(func(k, h V) { v.p = append(v.p, k) })
			return v
		},
		"smaz": func(a []V, r *Pozice) V { return pSlo(r, a[0]).smaz(a[1]) },
		"vlastnosti": func(a []V, r *Pozice) V {
			v := &Seznam{p: []V{}}
			chciDruh(r, a[0], "objekt").(*Objekt).p.projdi(func(k, h V) { v.p = append(v.p, k) })
			return v
		},
		"ma_vlastnost":  func(a []V, r *Pozice) V { _, _, ok := najdiPole(a[0], pTxt(r, a[1])); return ok },
		"vem_vlastnost": func(a []V, r *Pozice) V { return ctiPole(a[0], pTxt(r, a[1]), r) },
		"trida":         func(a []V, r *Pozice) V { return chciDruh(r, a[0], "objekt").(*Objekt).trida },
		"jmeno": func(a []V, r *Pozice) V {
			switch x := chciDruh(r, a[0], "funkce", "třída").(type) {
			case *Funkce:
				return x.k.jm
			case *Trida:
				return x.jm
			}
			return ""
		},
		"volej":        func(a []V, r *Pozice) V { return zavolej(a[0], pSez(r, a[1]).p, r) },
		"nastav_chybu": func(a []V, r *Pozice) V { tridaChyba = a[0].(*Trida); return nil },
		"cti_soubor": func(a []V, r *Pozice) V {
			b, err := os.ReadFile(pTxt(r, a[0]))
			if err != nil {
				return nil
			}
			return string(b)
		},
		"nastav_ikonu":   func(a []V, r *Pozice) V { return nil },
		"obrazek_nacti":  func(a []V, r *Pozice) V { return nil },
		"cti_kus":        func(a []V, r *Pozice) V { return nil },
		"delka_bajtu":    func(a []V, r *Pozice) V { return int64(len(pTxt(r, a[0]))) },
		"docasna_slozka": func(a []V, r *Pozice) V { return os.TempDir() + "/" },
		"zapis_soubor": func(a []V, r *Pozice) V {
			m := os.O_TRUNC
			if a[2] == true {
				m = os.O_APPEND
			}
			f, err := os.OpenFile(pTxt(r, a[0]), os.O_CREATE|os.O_WRONLY|m, 0644)
			if err != nil {
				return false
			}
			_, err = f.WriteString(pTxt(r, a[1]))
			return f.Close() == nil && err == nil
		},
		"existuje": func(a []V, r *Pozice) V {
			s, err := os.Stat(pTxt(r, a[0]))
			if err != nil {
				return int64(0)
			}
			if s.IsDir() {
				return int64(2)
			}
			return int64(1)
		},
		"smaz_soubor":   func(a []V, r *Pozice) V { return os.Remove(pTxt(r, a[0])) == nil },
		"vytvor_slozku": func(a []V, r *Pozice) V { return os.Mkdir(pTxt(r, a[0]), 0755) == nil },
		"soubory": func(a []V, r *Pozice) V {
			d, err := os.ReadDir(pTxt(r, a[0]))
			if err != nil {
				return nil
			}
			v := &Seznam{p: []V{}}
			for _, x := range d {
				v.p = append(v.p, x.Name())
			}
			return v
		},
		"cas":        func(a []V, r *Pozice) V { return float64(time.Now().UnixMilli()) / 1000 },
		"posun_casu": func(a []V, r *Pozice) V { _, s := time.Unix(pInt(r, a[0]), 0).Zone(); return int64(s / 60) },
		"cekej": func(a []V, r *Pozice) V {
			vystup.Flush()
			time.Sleep(time.Duration(pFlo(r, a[0]) * float64(time.Millisecond)))
			return nil
		},
		"argumenty": func(a []V, r *Pozice) V { return texty(argumenty) },
		"ukonci": func(a []V, r *Pozice) V {
			konec(int(pInt(r, a[0])))
			return nil
		},
		"pis":             func(a []V, r *Pozice) V { pisText(naText(a[0], false, 0)); return nil },
		"splachni":        func(a []V, r *Pozice) V { vystup.Flush(); return nil },
		"klavesa":         func(a []V, r *Pozice) V { vystup.Flush(); return klavesa(a[0] == true) },
		"pipni":           func(a []V, r *Pozice) V { vystup.Flush(); pipni(pInt(r, a[0]), pInt(r, a[1])); return nil },
		"okno":            func(a []V, r *Pozice) V { s, v := velikostOkna(); return &Seznam{[]V{int64(s), int64(v)}} },
		"windows":         func(a []V, r *Pozice) V { return os.PathSeparator == '\\' },
		"je_des":          func(a []V, r *Pozice) V { _, ok := a[0].(float64); return ok },
		"slozka_programu": func(a []V, r *Pozice) V { return slozkaProgramu },
		"program":         func(a []V, r *Pozice) V { return os.Args[0] },
		"stopa":           func(a []V, r *Pozice) V { return nil },
		"spustitelny":     func(a []V, r *Pozice) V { os.Chmod(pTxt(r, a[0]), 0755); return nil },
		"vlastni_okno":    func(a []V, r *Pozice) V { return false },
		"argumenty_od":    func(a []V, r *Pozice) V { return nil },
		"do_chyb":         func(a []V, r *Pozice) V { vystup.Flush(); os.Stderr.WriteString(pTxt(r, a[0])); return nil },
		"nativni":         func(a []V, r *Pozice) V { return false },
	}
}

func konec(kod int) {
	vystup.Flush()
	obnovTerminal()
	os.Exit(kod)
}

func posun(r *Pozice, x V) int64 {
	n := pInt(r, x)
	if n < 0 || n > 63 {
		selhej(r, "posun musí být od 0 do 63")
	}
	return n
}

func klavesaZeSekvence(b []byte) string {
	switch s := string(b); s {
	case "\x1b[A", "\x1bOA":
		return "nahoru"
	case "\x1b[B", "\x1bOB":
		return "dolů"
	case "\x1b[C", "\x1bOC":
		return "vpravo"
	case "\x1b[D", "\x1bOD":
		return "vlevo"
	case "\x1b[3~":
		return "delete"
	case "\x1b":
		return "esc"
	case "\r", "\n":
		return "enter"
	case "\t":
		return "tab"
	case "\x7f", "\b":
		return "backspace"
	case " ":
		return "mezerník"
	default:
		if b[0] == 0x1b {
			return "?"
		}
		if b[0] == 3 {
			konec(130)
		}
		return s
	}
}

var _ = strconv.Itoa
