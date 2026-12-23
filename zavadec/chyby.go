package main

import "fmt"

type Soubor struct {
	jmeno    string
	knihovna bool
	zdroj    string
}

type Pozice struct {
	s     *Soubor
	radek int
}

func (p *Pozice) text() string {
	if p.s.jmeno != "" {
		return fmt.Sprintf("na řádku %d v %s", p.radek, p.s.jmeno)
	}
	return fmt.Sprintf("na řádku %d", p.radek)
}

type Vyjimka struct {
	h     *Objekt
	poz   *Pozice
	stopa []string
}

type Neuplny struct{ v *Vyjimka }

type Volani struct {
	r  *Pozice
	jm string
}

var volani []Volani

var tridaChyba *Trida

func chybaText(r *Pozice, z V) *Vyjimka {
	o := &Objekt{trida: tridaChyba, p: novySlovnik()}
	o.p.dej("zpráva", z, nil)
	return vyjimka(r, o)
}

func vyjimka(r *Pozice, o *Objekt) *Vyjimka {
	if o.puvod != nil {
		return o.puvod
	}
	v := &Vyjimka{h: o}
	o.puvod = v
	i := len(volani) - 1
	if r == nil || r.s.knihovna {
		for r = nil; i >= 0 && r == nil; i-- {
			if q := volani[i].r; q != nil && !q.s.knihovna {
				r = q
			}
		}
	}
	v.poz = r
	for ; i >= 0; i-- {
		if q := volani[i]; q.r != nil && !q.r.s.knihovna {
			v.stopa = append(v.stopa, q.r.text())
		}
	}
	if r != nil {
		if _, ma := o.p.vem("řádek", nil); !ma {
			o.p.dej("řádek", int64(r.radek), nil)
		}
	}
	return v
}

func selhej(r *Pozice, f string, a ...any) {
	panic(chybaText(r, fmt.Sprintf(f, a...)))
}

func (v *Vyjimka) Error() string {
	z := naText(v.h, false, 0)
	if v.h.trida != tridaChyba {
		z = v.h.trida.jm + ": " + z
	}
	if v.poz == nil {
		return "Chyba: " + z
	}
	t := "Chyba " + v.poz.text() + ": " + z
	if r := radekZdroje(v.poz); r != "" {
		t += "\n    " + r
	}
	for i, s := range v.stopa {
		if i == 5 {
			t += "\n  ..."
			break
		}
		t += "\n  voláno " + s
	}
	return t
}

func radekZdroje(p *Pozice) string {
	n := 1
	zac := 0
	for i, c := range p.s.zdroj + "\n" {
		if c == '\n' {
			if n == p.radek {
				s := p.s.zdroj[zac:i]
				for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
					s = s[1:]
				}
				for len(s) > 0 && s[len(s)-1] == '\r' {
					s = s[:len(s)-1]
				}
				return s
			}
			n++
			zac = i + 1
		}
	}
	return ""
}
