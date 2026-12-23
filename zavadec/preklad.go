package main

import (
	"os"
	"path/filepath"
	"strings"
)

type Signal int

const (
	sDal Signal = iota
	sPrerus
	sPokracuj
	sVrat
)

type Ram struct {
	l  []V
	up []*Bunka
	h  V
}

type Bunka struct{ h V }

type nedefT struct{}

var nedef V = nedefT{}

type fv func(f *Ram) V
type fp func(f *Ram) Signal

type Kod struct {
	jm      string
	mini    int
	maxi    int
	pev     int
	n       int
	telo    fp
	vychozi []fp
	metoda  bool
}

type Funkce struct {
	k    *Kod
	up   []*Bunka
	toto V
	ma   bool
}

type Glob struct {
	jm    string
	h     V
	konst bool
}

type Modul struct {
	s      *Soubor
	cesta  string
	g      map[string]*Glob
	aliasy map[string]*Modul
	cizi   map[string]bool
	hotovo bool
	kod    fp
	n      int
}

type Prom struct {
	i     int
	bunka bool
	konst bool
}

type Rozsah struct {
	rodic   *Rozsah
	m       *Modul
	p       map[string]*Prom
	vse     map[string]*Prom
	up      map[string]int
	upZdroj []func(f *Ram) *Bunka
	upK     []bool
	n       int
	hlavni  bool
	dekl    map[string]bool
}

var vestavene = map[string]*Glob{}
var vestaveneBez = map[string]*Glob{}
var moduly = map[string]*Modul{}

type sber struct {
	dekl    []string
	mam     map[string]bool
	vnorene map[string]bool
}

func (s *sber) dej(jm string) {
	if !s.mam[jm] {
		s.mam[jm] = true
		s.dekl = append(s.dekl, jm)
	}
}

func (s *sber) projdi(u *U) {
	if u == nil {
		return
	}
	switch u.t {
	case "funkce":
		vsechna(u, s.vnorene)
		return
	case "nech", "prokazdy":
		for _, j := range u.jm {
			s.dej(j)
		}
	case "pro", "fdecl", "trida":
		s.dej(u.s)
	case "zkus":
		if u.s != "" {
			s.dej(u.s)
		}
	}
	if u.t == "trida" {
		s.projdi(u.a[0])
		for _, c := range u.a[1:] {
			s.projdi(c.a[0])
		}
		return
	}
	for _, x := range u.a {
		s.projdi(x)
	}
}

func vsechna(u *U, m map[string]bool) {
	if u == nil {
		return
	}
	if u.t == "jmeno" {
		m[u.s] = true
	}
	for _, p := range u.par {
		vsechna(p.vychozi, m)
	}
	for _, x := range u.a {
		vsechna(x, m)
	}
}

func (z *Rozsah) docasna() int {
	z.n++
	return z.n - 1
}

func (z *Rozsah) upval(jm string) (int, bool, bool) {
	if i, ok := z.up[jm]; ok {
		return i, z.upK[i], true
	}
	r := z.rodic
	if r == nil || r.hlavni {
		return 0, false, false
	}
	var zdroj func(f *Ram) *Bunka
	k := false
	if p := r.vse[jm]; p != nil {
		i := p.i
		k = p.konst
		zdroj = func(f *Ram) *Bunka {
			if b, ok := f.l[i].(*Bunka); ok {
				return b
			}
			b := &Bunka{nedef}
			f.l[i] = b
			return b
		}
	} else if i, kk, ok := r.upval(jm); ok {
		k = kk
		zdroj = func(f *Ram) *Bunka { return f.up[i] }
	} else {
		return 0, false, false
	}
	z.up[jm] = len(z.upZdroj)
	z.upZdroj = append(z.upZdroj, zdroj)
	z.upK = append(z.upK, k)
	return len(z.upZdroj) - 1, k, true
}

func (z *Rozsah) glob(jm string) *Glob {
	h := z
	for !h.hlavni {
		h = h.rodic
	}
	if h != z && h.m.cizi[jm] && h.dekl[jm] {
		delete(h.m.cizi, jm)
		return h.m.novy(jm)
	}
	if g := h.m.g[jm]; g != nil {
		return g
	}
	if h != z && h.dekl[jm] {
		return h.m.novy(jm)
	}
	if g := vestavene[jm]; g != nil {
		return g
	}
	if g := vestaveneBez[jm]; g != nil {
		return g
	}
	return h.m.novy(jm)
}

func (m *Modul) novy(jm string) *Glob {
	g := &Glob{jm: jm, h: nedef}
	m.g[jm] = g
	return g
}

func (z *Rozsah) cti(jm string, r *Pozice) fv {
	if !z.hlavni {
		if p := z.p[jm]; p != nil {
			i := p.i
			if p.bunka {
				return func(f *Ram) V {
					if b, ok := f.l[i].(*Bunka); ok && b.h != nedef {
						return b.h
					}
					selhej(r, "neznám jméno '%s'", jm)
					return nil
				}
			}
			return func(f *Ram) V {
				h := f.l[i]
				if h == nedef {
					selhej(r, "neznám jméno '%s'", jm)
				}
				return h
			}
		}
		if i, _, ok := z.upval(jm); ok {
			return func(f *Ram) V {
				h := f.up[i].h
				if h == nedef {
					selhej(r, "neznám jméno '%s'", jm)
				}
				return h
			}
		}
	}
	g := z.glob(jm)
	return func(f *Ram) V {
		if g.h == nedef {
			selhej(r, "neznám jméno '%s'", jm)
		}
		return g.h
	}
}

func konstanta(jm string, r *Pozice) {
	selhej(r, "'%s' je konstanta, nejde změnit", jm)
}

func (z *Rozsah) pis(jm string, r *Pozice) func(f *Ram, h V) {
	neni := func() {
		selhej(r, "proměnná '%s' neexistuje, založ ji přes: nech %s = ...", jm, jm)
	}
	if !z.hlavni {
		if p := z.p[jm]; p != nil {
			if p.konst {
				konstanta(jm, r)
			}
			i := p.i
			if p.bunka {
				return func(f *Ram, h V) {
					b, ok := f.l[i].(*Bunka)
					if !ok || b.h == nedef {
						neni()
					}
					b.h = h
				}
			}
			return func(f *Ram, h V) {
				if f.l[i] == nedef {
					neni()
				}
				f.l[i] = h
			}
		}
		if i, k, ok := z.upval(jm); ok {
			if k {
				konstanta(jm, r)
			}
			return func(f *Ram, h V) {
				if f.up[i].h == nedef {
					neni()
				}
				f.up[i].h = h
			}
		}
	}
	g := z.glob(jm)
	if vestavene[g.jm] == g && !z.m.s.knihovna {
		return func(*Ram, V) { neni() }
	}
	return func(f *Ram, h V) {
		if g.konst {
			konstanta(jm, r)
		}
		if g.h == nedef {
			neni()
		}
		g.h = h
	}
}

func (z *Rozsah) deklaruj(jm string, k bool, r *Pozice) (func(f *Ram), func(f *Ram, h V)) {
	nic := func(*Ram) {}
	if z.hlavni {
		g := z.m.g[jm]
		if g == nil || z.m.cizi[jm] {
			delete(z.m.cizi, jm)
			g = z.m.novy(jm)
		}
		return nic, func(f *Ram, h V) { g.h, g.konst = h, k }
	}
	stara := z.p[jm]
	p := z.vse[jm]
	z.p[jm] = p
	p.konst = k
	i := p.i
	if !p.bunka {
		return nic, func(f *Ram, h V) { f.l[i] = h }
	}
	uloz := func(f *Ram, h V) {
		b, ok := f.l[i].(*Bunka)
		if !ok {
			b = &Bunka{}
			f.l[i] = b
		}
		b.h = h
	}
	if stara != nil {
		return nic, uloz
	}
	return func(f *Ram) { f.l[i] = &Bunka{nedef} }, uloz
}

func (z *Rozsah) funkce(u *U) fv {
	n := &Rozsah{rodic: z, m: z.m, p: map[string]*Prom{}, vse: map[string]*Prom{}, up: map[string]int{}}
	s := &sber{mam: map[string]bool{}, vnorene: map[string]bool{}}
	k := &Kod{jm: u.s, metoda: u.flag}
	for _, p := range u.par {
		if s.mam[p.jm] {
			selhej(u.r, "parametr '%s' je tu dvakrát", p.jm)
		}
		s.dej(p.jm)
		s.projdi(p.vychozi)
	}
	s.projdi(u.a[0])
	for i, jm := range s.dekl {
		n.vse[jm] = &Prom{i: i, bunka: s.vnorene[jm]}
	}
	n.n = len(s.dekl)
	for i, p := range u.par {
		pr := n.vse[p.jm]
		i := i
		if p.zbytek {
			k.pev, k.maxi = k.maxi, -1
		} else {
			k.maxi++
			if p.vychozi == nil {
				k.mini++
			} else {
				v := n.vyraz(p.vychozi)
				k.vychozi = append(k.vychozi, func(f *Ram) Signal {
					if f.l[i] == nedef {
						f.l[i] = v(f)
					}
					return sDal
				})
			}
		}
		n.p[p.jm] = pr
		if pr.bunka {
			k.vychozi = append(k.vychozi, func(f *Ram) Signal {
				f.l[i] = &Bunka{f.l[i]}
				return sDal
			})
		}
	}
	k.telo = n.blok(u.a[0])
	k.n = n.n
	zdroje := n.upZdroj
	return func(f *Ram) V {
		fn := &Funkce{k: k}
		if len(zdroje) > 0 {
			fn.up = make([]*Bunka, len(zdroje))
			for i, z := range zdroje {
				fn.up[i] = z(f)
			}
		}
		return fn
	}
}

const maxHloubka = 20000

func zavolej(x V, arg []V, r *Pozice) V {
	switch f := x.(type) {
	case *Funkce:
		if f.ma {
			arg = append([]V{f.toto}, arg...)
		}
		k := f.k
		volani = append(volani, Volani{r, k.jm})
		if len(volani) > maxHloubka {
			selhej(r, "funkce se volají příliš hluboko do sebe")
		}
		if len(arg) < k.mini || k.maxi >= 0 && len(arg) > k.maxi {
			volani = volani[:len(volani)-1]
			spatnyPocet(k, len(arg), r)
		}
		fr := &Ram{l: make([]V, k.n), up: f.up}
		copy(fr.l, arg)
		for i := len(arg); i < k.n; i++ {
			fr.l[i] = nedef
		}
		if k.maxi < 0 {
			z := &Seznam{}
			m := pevnych(k)
			if len(arg) > m {
				z.p = append(z.p, arg[m:]...)
				for i := m + 1; i < len(arg) && i < k.n; i++ {
					fr.l[i] = nedef
				}
			}
			fr.l[m] = z
		}
		for _, v := range k.vychozi {
			v(fr)
		}
		if k.telo(fr) != sVrat {
			fr.h = nil
		}
		volani = volani[:len(volani)-1]
		return fr.h
	case *Trida:
		o := &Objekt{trida: f, p: novySlovnik()}
		if v, ok := f.najdi("vytvor"); ok {
			zavolej(v, append([]V{o}, arg...), r)
		} else if len(arg) > 0 {
			selhej(r, "třída %s nemá funkci vytvoř(), takže nebere žádné argumenty", f.jm)
		}
		return o
	}
	selhej(r, "%s nejde zavolat jako funkci", druh(x))
	return nil
}

func pevnych(k *Kod) int { return k.pev }

func spatnyPocet(k *Kod, n int, r *Pozice) {
	mini, maxi := k.mini, k.maxi
	if k.metoda {
		mini, maxi, n = mini-1, maxi-1, n-1
	}
	jm := "funkce"
	if k.jm != "" {
		jm = "funkce '" + k.jm + "'"
	}
	pocet := naText(int64(mini), false, 0)
	if k.maxi < 0 {
		pocet = "aspoň " + pocet
	} else if mini != maxi {
		pocet += " až " + naText(int64(maxi), false, 0)
	}
	selhej(r, "%s chce argumentů: %s, dostala: %d", jm, pocet, n)
}

func (z *Rozsah) blok(u *U) fp {
	if u == nil {
		return func(*Ram) Signal { return sDal }
	}
	b := make([]fp, len(u.a))
	for i, x := range u.a {
		b[i] = z.prikaz(x)
	}
	switch len(b) {
	case 1:
		return b[0]
	case 2:
		p, q := b[0], b[1]
		return func(f *Ram) Signal {
			if s := p(f); s != sDal {
				return s
			}
			return q(f)
		}
	}
	return func(f *Ram) Signal {
		for _, p := range b {
			if s := p(f); s != sDal {
				return s
			}
		}
		return sDal
	}
}

func (z *Rozsah) podminka(u *U) func(f *Ram) bool {
	v := z.vyraz(u)
	r := u.r
	return func(f *Ram) bool {
		h := v(f)
		b, ok := h.(bool)
		if !ok {
			selhej(r, "podmínka musí být pravda nebo nepravda, ale je to %s", druh(h))
		}
		return b
	}
}

func rozbal(h V, n int, r *Pozice) []V {
	s, ok := h.(*Seznam)
	if !ok {
		selhej(r, "do víc proměnných jde rozdělit jen seznam, ne %s", druh(h))
	}
	if len(s.p) != n {
		selhej(r, "seznam má prvků %d, ale proměnných je %d", len(s.p), n)
	}
	return s.p
}

func (z *Rozsah) prikaz(u *U) fp {
	r := u.r
	switch u.t {
	case "blok":
		return z.blok(u)
	case "vyraz":
		v := z.vyraz(u.a[0])
		return func(f *Ram) Signal { v(f); return sDal }
	case "nech":
		if len(u.jm) == 1 {
			v := z.vyraz(u.a[0])
			prip, uloz := z.deklaruj(u.jm[0], u.flag, r)
			return func(f *Ram) Signal { prip(f); uloz(f, v(f)); return sDal }
		}
		v := z.vyraz(u.a[0])
		var pr []func(*Ram)
		var ul []func(*Ram, V)
		for _, j := range u.jm {
			a, b := z.deklaruj(j, u.flag, r)
			pr, ul = append(pr, a), append(ul, b)
		}
		return func(f *Ram) Signal {
			for _, p := range pr {
				p(f)
			}
			for i, h := range append([]V{}, rozbal(v(f), len(ul), r)...) {
				ul[i](f, h)
			}
			return sDal
		}
	case "fdecl":
		prip, uloz := z.deklaruj(u.s, false, r)
		v := z.funkce(u.a[0])
		return func(f *Ram) Signal { prip(f); uloz(f, v(f)); return sDal }
	case "trida":
		return z.trida(u)
	case "prirad":
		n := len(u.a) - 1
		v := z.vyraz(u.a[n])
		if n == 1 {
			c := z.cil(u.a[0], r)
			return func(f *Ram) Signal { c(f, v(f)); return sDal }
		}
		cile := make([]func(*Ram, V), n)
		for i := range cile {
			cile[i] = z.cil(u.a[i], r)
		}
		return func(f *Ram) Signal {
			for i, h := range append([]V{}, rozbal(v(f), n, r)...) {
				cile[i](f, h)
			}
			return sDal
		}
	case "priop":
		return z.priop(u)
	case "vypis":
		var x []fv
		for _, a := range u.a {
			x = append(x, z.vyraz(a))
		}
		return func(f *Ram) Signal {
			t := ""
			for i, v := range x {
				if i > 0 {
					t += " "
				}
				t += naText(v(f), false, 0)
			}
			pisText(t + "\n")
			return sDal
		}
	case "pokud":
		podm, ano, ne := z.podminka(u.a[0]), z.blok(u.a[1]), z.blok(u.a[2])
		return func(f *Ram) Signal {
			if podm(f) {
				return ano(f)
			}
			return ne(f)
		}
	case "dokud":
		podm, telo := z.podminka(u.a[0]), z.blok(u.a[1])
		return func(f *Ram) Signal {
			for podm(f) {
				if s := telo(f); s == sPrerus {
					break
				} else if s == sVrat {
					return s
				}
			}
			return sDal
		}
	case "opakuj":
		kolik, telo := z.vyraz(u.a[0]), z.blok(u.a[1])
		return func(f *Ram) Signal {
			h := kolik(f)
			n, ok := cele(h)
			if !ok {
				selhej(r, "opakuj chce celé číslo, ne %s", naText(h, true, 0))
			}
			for ; n > 0; n-- {
				if s := telo(f); s == sPrerus {
					break
				} else if s == sVrat {
					return s
				}
			}
			return sDal
		}
	case "pro":
		od, do, krok := z.vyraz(u.a[0]), z.vyraz(u.a[1]), z.vyraz(u.a[2])
		prip, uloz := z.deklaruj(u.s, false, r)
		telo := z.blok(u.a[3])
		return func(f *Ram) Signal {
			i, d, k := od(f), do(f), krok(f)
			if !jeCislo(i) || !jeCislo(d) || !jeCislo(k) {
				selhej(r, "meze a krok cyklu musí být čísla")
			}
			smer := porovnej(k, int64(0))
			if smer == 0 {
				selhej(r, "krok cyklu nesmí být 0")
			}
			for ; porovnej(i, d)*smer <= 0; i = operace("+", i, k, r) {
				prip(f)
				uloz(f, i)
				if s := telo(f); s == sPrerus {
					break
				} else if s == sVrat {
					return s
				}
			}
			return sDal
		}
	case "prokazdy":
		v := z.vyraz(u.a[0])
		prip, uloz := z.deklaruj(u.jm[0], false, r)
		prip2, uloz2 := func(*Ram) {}, func(*Ram, V) {}
		dva := len(u.jm) == 2
		if dva {
			prip2, uloz2 = z.deklaruj(u.jm[1], false, r)
		}
		telo := z.blok(u.a[1])
		return func(f *Ram) Signal {
			a, b := prvky(v(f), dva, r)
			for i := range a {
				prip(f)
				uloz(f, a[i])
				if dva {
					prip2(f)
					uloz2(f, b[i])
				}
				if s := telo(f); s == sPrerus {
					break
				} else if s == sVrat {
					return s
				}
			}
			return sDal
		}
	case "vyber":
		v := z.vyraz(u.a[0])
		type pripad struct {
			h []fv
			b fp
		}
		var pp []pripad
		jinak := z.blok(nil)
		for _, c := range u.a[1:] {
			if c.t != "pripad" {
				jinak = z.blok(c)
				continue
			}
			var q pripad
			for _, x := range c.a[:len(c.a)-1] {
				q.h = append(q.h, z.vyraz(x))
			}
			q.b = z.blok(c.a[len(c.a)-1])
			pp = append(pp, q)
		}
		return func(f *Ram) Signal {
			h := v(f)
			for _, q := range pp {
				for _, x := range q.h {
					if stejne(h, x(f), 0) {
						return q.b(f)
					}
				}
			}
			return jinak(f)
		}
	case "vrat":
		v := z.vyraz(u.a[0])
		return func(f *Ram) Signal { f.h = v(f); return sVrat }
	case "prerus":
		return func(*Ram) Signal { return sPrerus }
	case "pokracuj":
		return func(*Ram) Signal { return sPokracuj }
	case "vyhod":
		v := z.vyraz(u.a[0])
		return func(f *Ram) Signal {
			h := v(f)
			if o, ok := h.(*Objekt); ok && jePotomek(o.trida, tridaChyba) {
				panic(vyjimka(r, o))
			}
			panic(chybaText(r, h))
		}
	case "zkus":
		telo := z.blok(u.a[0])
		var chyt fp
		prip, uloz := func(*Ram) {}, func(*Ram, V) {}
		if u.a[1] != nil {
			if u.s != "" {
				prip, uloz = z.deklaruj(u.s, false, r)
			}
			chyt = z.blok(u.a[1])
		}
		var nakonec fp
		if u.a[2] != nil {
			nakonec = z.blok(u.a[2])
		}
		return func(f *Ram) (s Signal) {
			hl := len(volani)
			if nakonec != nil {
				defer func() {
					x := recover()
					if x != nil {
						if _, ok := x.(*Vyjimka); !ok {
							panic(x)
						}
						volani = volani[:hl]
					}
					h := f.h
					if n := nakonec(f); n != sDal {
						s = n
						return
					}
					f.h = h
					if x != nil {
						panic(x)
					}
				}()
			}
			if chyt == nil {
				return telo(f)
			}
			s, v := zkus(telo, f)
			if v == nil {
				return s
			}
			volani = volani[:hl]
			prip(f)
			uloz(f, v.h)
			return chyt(f)
		}
	case "pouzij":
		if !z.hlavni {
			selhej(r, "'použij' patří do hlavního programu, ne do funkce")
		}
		m := nactiModul(u.s, z.m, r)
		if len(u.jm) > 0 {
			z.m.aliasy[u.jm[0]] = m
		} else {
			for jm, g := range m.g {
				z.m.g[jm] = g
				z.m.cizi[jm] = true
			}
		}
		return func(*Ram) Signal { m.spust(); return sDal }
	}
	panic("neznámý příkaz " + u.t)
}

func zkus(telo fp, f *Ram) (s Signal, v *Vyjimka) {
	defer func() {
		if x := recover(); x != nil {
			c, ok := x.(*Vyjimka)
			if !ok {
				panic(x)
			}
			v = c
		}
	}()
	return telo(f), nil
}

func jePotomek(t, p *Trida) bool {
	for ; t != nil; t = t.rodic {
		if t == p {
			return true
		}
	}
	return false
}

func prvky(x V, dva bool, r *Pozice) (a, b []V) {
	switch s := x.(type) {
	case *Seznam:
		a = append(a, s.p...)
	case string:
		for _, z := range s {
			a = append(a, string(z))
		}
	case *Slovnik:
		s.projdi(func(k, h V) { a, b = append(a, k), append(b, h) })
		return
	default:
		selhej(r, "procházet jde jen seznam, text nebo slovník, ne %s", druh(x))
	}
	if dva {
		b = a
		a = make([]V, len(b))
		for i := range a {
			a[i] = int64(i)
		}
	}
	return
}

func (z *Rozsah) trida(u *U) fp {
	r := u.r
	var rodic fv
	if u.a[0] != nil {
		rodic = z.vyraz(u.a[0])
	}
	prip, uloz := z.deklaruj(u.s, false, r)
	type clen struct {
		jm string
		v  fv
	}
	var cc []clen
	for _, c := range u.a[1:] {
		cc = append(cc, clen{c.s, z.vyraz(c.a[0])})
	}
	jm := u.s
	return func(f *Ram) Signal {
		prip(f)
		t := &Trida{jm: jm, c: map[string]V{}}
		if rodic != nil {
			h := rodic(f)
			p, ok := h.(*Trida)
			if !ok {
				selhej(r, "rodičem může být jen třída, ne %s", druh(h))
			}
			t.rodic = p
		}
		uloz(f, t)
		for _, c := range cc {
			t.c[c.jm] = c.v(f)
		}
		return sDal
	}
}

func (z *Rozsah) cil(c *U, r *Pozice) func(f *Ram, h V) {
	switch c.t {
	case "jmeno":
		return z.pis(c.s, r)
	case "index":
		s, i := z.vyraz(c.a[0]), z.vyraz(c.a[1])
		return func(f *Ram, h V) { ulozIndex(s(f), i(f), h, r) }
	}
	if g := z.modulove(c); g != nil {
		return func(*Ram, V) { selhej(r, "do jiného modulu nejde přiřazovat") }
	}
	o := z.vyraz(c.a[0])
	jm := c.s
	return func(f *Ram, h V) { ulozPole(o(f), jm, h, r) }
}

func (z *Rozsah) priop(u *U) fp {
	r, op, c := u.r, u.s, u.a[0]
	switch c.t {
	case "jmeno":
		cti := z.cti(c.s, c.r)
		v := z.vyraz(u.a[1])
		pis := z.pis(c.s, r)
		return func(f *Ram) Signal { a := cti(f); pis(f, operace(op, a, v(f), r)); return sDal }
	case "index":
		s, i, v := z.vyraz(c.a[0]), z.vyraz(c.a[1]), z.vyraz(u.a[1])
		return func(f *Ram) Signal {
			x, k := s(f), i(f)
			a := ctiIndex(x, k, r)
			ulozIndex(x, k, operace(op, a, v(f), r), r)
			return sDal
		}
	}
	o, v, jm := z.vyraz(c.a[0]), z.vyraz(u.a[1]), c.s
	return func(f *Ram) Signal {
		x := o(f)
		a := ctiPole(x, jm, r)
		ulozPole(x, jm, operace(op, a, v(f), r), r)
		return sDal
	}
}

func ulozIndex(x, k, h V, r *Pozice) {
	switch s := x.(type) {
	case *Seznam:
		s.p[index(len(s.p), k, r)] = h
	case *Slovnik:
		s.dej(k, h, r)
	default:
		selhej(r, "měnit prvky jde jen u seznamu a slovníku, ne u hodnoty druhu %s", druh(x))
	}
}

func ctiIndex(x, k V, r *Pozice) V {
	switch s := x.(type) {
	case *Seznam:
		return s.p[index(len(s.p), k, r)]
	case string:
		z := []rune(s)
		return string(z[index(len(z), k, r)])
	case *Slovnik:
		h, ok := s.vem(k, r)
		if !ok {
			selhej(r, "ve slovníku není klíč %s", naText(k, true, 0))
		}
		return h
	}
	selhej(r, "index jde použít jen na seznam, text nebo slovník, ne na %s", druh(x))
	return nil
}

func index(delka int, x V, r *Pozice) int {
	i, ok := cele(x)
	if !ok {
		selhej(r, "index musí být celé číslo")
	}
	j := i
	if j < 0 {
		j += int64(delka)
	}
	if j < 0 || j >= int64(delka) {
		selhej(r, "index %d je mimo rozsah, délka je %d a počítá se od 0", i, delka)
	}
	return int(j)
}

func vyrez(x, a, b V, r *Pozice) V {
	n := 0
	var ru []rune
	s, seznam := x.(*Seznam)
	if seznam {
		n = len(s.p)
	} else if t, ok := x.(string); ok {
		ru = []rune(t)
		n = len(ru)
	} else {
		selhej(r, "výřez jde udělat jen ze seznamu nebo textu, ne z hodnoty druhu %s", druh(x))
	}
	mez := func(x V, jinak int) int {
		if x == nil {
			return jinak
		}
		i, ok := cele(x)
		if !ok {
			selhej(r, "meze výřezu musí být celá čísla")
		}
		if i < 0 {
			i += int64(n)
		}
		return int(max(0, min(i, int64(n))))
	}
	i, j := mez(a, 0), mez(b, n)
	if j < i {
		j = i
	}
	if seznam {
		return &Seznam{append([]V{}, s.p[i:j]...)}
	}
	return string(ru[i:j])
}

func ulozPole(x V, jm string, h V, r *Pozice) {
	switch o := x.(type) {
	case *Objekt:
		o.p.dej(jm, h, r)
	case *Slovnik:
		o.dej(jm, h, r)
	case *Trida:
		o.c[jm] = h
	default:
		selhej(r, "%s nemá vlastnosti, '%s' nejde uložit", druh(x), jm)
	}
}

func najdiPole(x V, jm string) (h V, metoda, ok bool) {
	switch o := x.(type) {
	case *Objekt:
		if h, ok := o.p.vem(jm, nil); ok {
			return h, false, true
		}
		if h, ok := o.trida.najdi(jm); ok {
			f, je := h.(*Funkce)
			return h, je && f.k.metoda && !f.ma, true
		}
	case *Trida:
		if h, ok := o.najdi(jm); ok {
			f, je := h.(*Funkce)
			return h, je && f.k.metoda && !f.ma, true
		}
	case *Slovnik:
		if h, ok := o.vem(jm, nil); ok {
			return h, false, true
		}
	}
	return nil, false, false
}

func ctiPole(x V, jm string, r *Pozice) V {
	h, metoda, ok := najdiPole(x, jm)
	if !ok {
		switch o := x.(type) {
		case *Slovnik:
			selhej(r, "ve slovníku není klíč \"%s\"", jm)
		case *Objekt:
			selhej(r, "objekt třídy %s nemá '%s'", o.trida.jm, jm)
		case *Trida:
			selhej(r, "třída %s nemá '%s'", o.jm, jm)
		}
		selhej(r, "%s nemá vlastnost '%s'", druh(x), jm)
	}
	if metoda {
		f := h.(*Funkce)
		return &Funkce{k: f.k, up: f.up, toto: x, ma: true}
	}
	return h
}

func vestavena(jm string) *Glob {
	if g := vestavene[jm]; g != nil {
		return g
	}
	return vestaveneBez[jm]
}

func zavolejMetodu(x V, jm string, g *Glob, arg []V, r *Pozice) V {
	h, metoda, ok := najdiPole(x, jm)
	if ok {
		if metoda {
			return zavolej(h, append([]V{x}, arg...), r)
		}
		return zavolej(h, arg, r)
	}
	if g != nil && g.h != nedef {
		if _, ok := g.h.(*Funkce); ok {
			return zavolej(g.h, append([]V{x}, arg...), r)
		}
	}
	switch o := x.(type) {
	case *Objekt:
		selhej(r, "objekt třídy %s nemá funkci '%s'", o.trida.jm, jm)
	case *Trida:
		selhej(r, "třída %s nemá funkci '%s'", o.jm, jm)
	}
	selhej(r, "%s nemá funkci '%s'", druh(x), jm)
	return nil
}

func (z *Rozsah) modulove(u *U) *Glob {
	if u.a[0].t != "jmeno" {
		return nil
	}
	jm := u.a[0].s
	for q := z; q != nil && !q.hlavni; q = q.rodic {
		if q.vse[jm] != nil {
			return nil
		}
	}
	m := z.m.aliasy[jm]
	if m == nil {
		return nil
	}
	g := m.g[u.s]
	if g == nil {
		selhej(u.r, "modul %s nemá '%s'", jm, u.s)
	}
	return g
}

func (z *Rozsah) vyrazy(a []*U) []fv {
	v := make([]fv, len(a))
	for i, x := range a {
		v[i] = z.vyraz(x)
	}
	return v
}

func vyhodnot(a []fv, f *Ram, prvni ...V) []V {
	v := make([]V, len(prvni), len(a)+len(prvni))
	copy(v, prvni)
	for _, x := range a {
		v = append(v, x(f))
	}
	return v
}

func (z *Rozsah) vyraz(u *U) fv {
	r := u.r
	switch u.t {
	case "hodnota":
		h := u.h
		return func(*Ram) V { return h }
	case "jmeno":
		if z.m.aliasy[u.s] != nil && z.m.g[u.s] == nil {
			selhej(r, "'%s' je modul, použij ho s tečkou: %s.něco", u.s, u.s)
		}
		return z.cti(u.s, r)
	case "slep":
		v := z.vyrazy(u.a)
		return func(f *Ram) V {
			var b strings.Builder
			for _, x := range v {
				b.WriteString(naText(x(f), false, 0))
			}
			return b.String()
		}
	case "seznam":
		v := z.vyrazy(u.a)
		return func(f *Ram) V { return &Seznam{vyhodnot(v, f)} }
	case "slovnik":
		v := z.vyrazy(u.a)
		return func(f *Ram) V {
			s := novySlovnik()
			for i := 0; i < len(v); i += 2 {
				k := v[i](f)
				s.dej(k, v[i+1](f), r)
			}
			return s
		}
	case "funkce":
		return z.funkce(u)
	case "op":
		a, b, op := z.vyraz(u.a[0]), z.vyraz(u.a[1]), u.s
		switch op {
		case "+":
			return func(f *Ram) V {
				x, y := a(f), b(f)
				if i, ok := x.(int64); ok {
					if j, ok := y.(int64); ok {
						if s := i + j; (s > i) == (j > 0) {
							return s
						}
					}
				}
				return operace(op, x, y, r)
			}
		case "<":
			return func(f *Ram) V {
				x, y := a(f), b(f)
				if i, ok := x.(int64); ok {
					if j, ok := y.(int64); ok {
						return i < j
					}
				}
				return operace(op, x, y, r)
			}
		}
		return func(f *Ram) V { x := a(f); return operace(op, x, b(f), r) }
	case "zaroven":
		a, b := z.podminka(u.a[0]), z.podminka(u.a[1])
		return func(f *Ram) V { return a(f) && b(f) }
	case "nebo":
		a, b := z.podminka(u.a[0]), z.podminka(u.a[1])
		return func(f *Ram) V { return a(f) || b(f) }
	case "neni":
		a := z.podminka(u.a[0])
		return func(f *Ram) V { return !a(f) }
	case "ternar":
		c, a, b := z.podminka(u.a[0]), z.vyraz(u.a[1]), z.vyraz(u.a[2])
		return func(f *Ram) V {
			if c(f) {
				return a(f)
			}
			return b(f)
		}
	case "minus":
		a := z.vyraz(u.a[0])
		return func(f *Ram) V {
			h := a(f)
			if x, ok := h.(float64); ok {
				return -x
			}
			if !jeCislo(h) {
				selhej(r, "minus jde dát jen před číslo, ne před %s", druh(h))
			}
			return operace("-", int64(0), h, r)
		}
	case "obsahuje":
		a, b := z.vyraz(u.a[0]), z.vyraz(u.a[1])
		return func(f *Ram) V { x := a(f); return obsahuje(b(f), x, r) }
	case "jetypu":
		a, b := z.vyraz(u.a[0]), z.vyraz(u.a[1])
		return func(f *Ram) V {
			x, y := a(f), b(f)
			t, ok := y.(*Trida)
			if !ok {
				selhej(r, "za 'je' patří třída, ne %s", druh(y))
			}
			o, ok := x.(*Objekt)
			return ok && jePotomek(o.trida, t)
		}
	case "index":
		a, b := z.vyraz(u.a[0]), z.vyraz(u.a[1])
		return func(f *Ram) V { x := a(f); return ctiIndex(x, b(f), r) }
	case "rez":
		a := z.vyraz(u.a[0])
		nic := func(*Ram) V { return nil }
		b, c := fv(nic), fv(nic)
		if u.a[1] != nil {
			b = z.vyraz(u.a[1])
		}
		if u.a[2] != nil {
			c = z.vyraz(u.a[2])
		}
		return func(f *Ram) V { x := a(f); y := b(f); return vyrez(x, y, c(f), r) }
	case "pole":
		if g := z.modulove(u); g != nil {
			return func(*Ram) V { return g.h }
		}
		a, jm := z.vyraz(u.a[0]), u.s
		return func(f *Ram) V { return ctiPole(a(f), jm, r) }
	case "volani":
		if c := u.a[0]; c.t == "jmeno" && strings.HasPrefix(c.s, "__") {
			if c.s == "__vloz" {
				b, err := os.ReadFile(filepath.Join(filepath.Dir(z.m.cesta), u.a[1].h.(string)))
				if err != nil {
					selhej(r, "soubor k vložení nejde přečíst")
				}
				return func(*Ram) V { return string(b) }
			}
			g, ok := primitiva[c.s[2:]]
			if !ok {
				if strings.HasPrefix(c.s, "__okno") || strings.HasPrefix(c.s, "__obrazek") || strings.HasPrefix(c.s, "__zvuk") || strings.HasPrefix(c.s, "__schranka") || strings.HasPrefix(c.s, "__dialog") || c.s == "__dotaz" {
					return func(*Ram) V { selhej(r, "okno, obrázky a zvuky umí jen hlavní cestina.exe"); return nil }
				}
				return func(*Ram) V { selhej(r, "neznám jméno '%s'", c.s); return nil }
			}
			arg := z.vyrazy(u.a[1:])
			return func(f *Ram) V { return g(vyhodnot(arg, f), r) }
		}
		a, arg := z.vyraz(u.a[0]), z.vyrazy(u.a[1:])
		return func(f *Ram) V { x := a(f); return zavolej(x, vyhodnot(arg, f), r) }
	case "metoda":
		if g := z.modulove(u); g != nil {
			arg := z.vyrazy(u.a[1:])
			return func(f *Ram) V { return zavolej(g.h, vyhodnot(arg, f), r) }
		}
		a, arg, jm := z.vyraz(u.a[0]), z.vyrazy(u.a[1:]), u.s
		g := vestavena(jm)
		return func(f *Ram) V { x := a(f); return zavolejMetodu(x, jm, g, vyhodnot(arg, f), r) }
	case "rodic":
		t, arg, jm := z.vyraz(u.a[0]), z.vyrazy(u.a[1:]), u.s
		return func(f *Ram) V {
			p := t(f).(*Trida)
			h, ok := p.najdi(jm)
			if !ok {
				if jm == "vytvor" && len(arg) == 1 {
					return nil
				}
				selhej(r, "třída %s nemá funkci '%s'", p.jm, jm)
			}
			return zavolej(h, vyhodnot(arg, f), r)
		}
	}
	panic("neznámý výraz " + u.t)
}

func obsahuje(kde, co V, r *Pozice) bool {
	switch s := kde.(type) {
	case *Seznam:
		for _, x := range s.p {
			if stejne(x, co, 0) {
				return true
			}
		}
		return false
	case *Slovnik:
		_, ok := s.vem(co, r)
		return ok
	case string:
		if t, ok := co.(string); ok {
			return strings.Contains(s, t)
		}
		selhej(r, "v textu jde hledat jen text, ne %s", druh(co))
	}
	selhej(r, "'v' funguje jen na seznam, text a slovník, ne na %s", druh(kde))
	return false
}

func novyModul(s *Soubor, cesta string) *Modul {
	return &Modul{s: s, cesta: cesta, g: map[string]*Glob{}, aliasy: map[string]*Modul{}, cizi: map[string]bool{}}
}

func (m *Modul) preloz(zdroj string, prvniRadek int) (*U, *Rozsah) {
	m.s.zdroj = zdroj
	pozice := map[int]*Pozice{}
	u := parsuj(zdroj, prvniRadek, func(n int) *Pozice {
		if pozice[n] == nil {
			pozice[n] = &Pozice{m.s, n}
		}
		return pozice[n]
	})
	s := &sber{mam: map[string]bool{}, vnorene: map[string]bool{}}
	s.projdi(u)
	return u, &Rozsah{m: m, hlavni: true, dekl: s.mam}
}

func (m *Modul) spust() {
	if m.hotovo {
		return
	}
	m.hotovo = true
	m.kod(&Ram{l: make([]V, m.n)})
}

func nactiModul(jm string, odkud *Modul, r *Pozice) *Modul {
	if zdroj, ok := knihovny[norm(jm)]; ok {
		klic := "knihovna:" + norm(jm)
		if moduly[klic] == nil {
			nahraj(novyModul(&Soubor{jmeno: jm, knihovna: true}, klic), klic, zdroj)
		}
		return moduly[klic]
	}
	c := najdiSoubor(filepath.Join(filepath.Dir(odkud.cesta), jm))
	if filepath.IsAbs(jm) {
		c = najdiSoubor(jm)
	}
	if m := moduly[c]; m != nil {
		if m.kod == nil {
			selhej(r, "soubory se používají navzájem dokola: %s", jm)
		}
		return m
	}
	b, err := os.ReadFile(c)
	if err != nil {
		selhej(r, "soubor '%s' nejde otevřít", jm)
	}
	m := novyModul(&Soubor{jmeno: filepath.Base(c)}, c)
	nahraj(m, c, string(b))
	return m
}

func nahraj(m *Modul, klic, zdroj string) {
	moduly[klic] = m
	defer func() {
		if m.kod == nil {
			delete(moduly, klic)
		}
	}()
	u, z := m.preloz(zdroj, 1)
	for jm := range z.dekl {
		m.novy(jm)
	}
	m.kod = z.blok(u)
	m.n = z.n
}
