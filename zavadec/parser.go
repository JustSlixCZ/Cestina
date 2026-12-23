package main

import "strconv"

type U struct {
	t    string
	r    *Pozice
	s    string
	a    []*U
	h    V
	jm   []string
	par  []Par
	flag bool
}

type Par struct {
	jm      string
	vychozi *U
	zbytek  bool
}

type Parser struct {
	t      []Token
	i      int
	pos    func(int) *Pozice
	funkce int
	smycka int
	rodice []string
}

var trid = 0

func parsuj(zdroj string, radek int, pos func(int) *Pozice) *U {
	p := &Parser{t: lexer(zdroj, radek, pos), pos: pos}
	return p.program()
}

func (p *Parser) tok() Token   { return p.t[p.i] }
func (p *Parser) r() *Pozice   { return p.pos(p.t[p.i].radek) }
func (p *Parser) dalsi() Token { return p.t[min(p.i+1, len(p.t)-1)] }

func (p *Parser) je(hodnoty ...string) bool {
	t := p.tok()
	if t.druh == tKlic || t.druh == tZnak || t.druh == tRadek {
		for _, h := range hodnoty {
			if t.s == h {
				return true
			}
		}
	}
	return false
}

func (p *Parser) vezmi(hodnoty ...string) bool {
	if p.je(hodnoty...) {
		p.i++
		return true
	}
	return false
}

func (p *Parser) selhani(cekal string) {
	t := p.tok()
	if t.druh == tEOF {
		panic(&Neuplny{chybaText(p.r(), "program skončil předčasně, chybí "+cekal)})
	}
	co := "'" + t.puvodni + "'"
	if t.druh == tRadek {
		co = "konec řádku"
	}
	selhej(p.r(), "čekal jsem %s, ale je tu %s", cekal, co)
}

func (p *Parser) chci(h string) {
	if !p.vezmi(h) {
		if h == "\n" {
			p.selhani("konec řádku")
		}
		p.selhani("'" + h + "'")
	}
}

func (p *Parser) jmeno() string {
	if p.tok().druh != tJmeno {
		p.selhani("jméno")
	}
	p.i++
	return p.t[p.i-1].s
}

func (p *Parser) slovo(s string) bool {
	if t := p.tok(); t.druh == tJmeno && norm(t.s) == s {
		p.i++
		return true
	}
	return false
}

func (p *Parser) konecPrikazu() bool {
	return p.tok().druh == tEOF || p.je("\n", ";", "konec", "jinak", "chyt", "nakonec", "pripad")
}

func (p *Parser) oddel() {
	if p.vezmi("\n", ";") || p.konecPrikazu() {
		return
	}
	p.chci("\n")
}

func (p *Parser) program() *U {
	b := &U{t: "blok", r: p.r()}
	for {
		for p.vezmi("\n", ";") {
		}
		if p.tok().druh == tEOF {
			return b
		}
		b.a = append(b.a, p.prikaz())
		if !p.vezmi("\n", ";") {
			p.chci("\n")
		}
	}
}

func (p *Parser) blok(konce ...string) *U {
	b := &U{t: "blok", r: p.r()}
	for {
		for p.vezmi("\n", ";") {
		}
		if p.je(konce...) {
			return b
		}
		if p.tok().druh == tEOF {
			p.selhani("'konec'")
		}
		b.a = append(b.a, p.prikaz())
		p.oddel()
	}
}

func (p *Parser) telo() *U {
	p.smycka++
	b := p.blok("konec")
	p.smycka--
	p.i++
	return b
}

func (p *Parser) jmena() []string {
	v := []string{p.jmeno()}
	for p.vezmi(",") {
		v = append(v, p.jmeno())
	}
	return v
}

func (p *Parser) prikaz() *U {
	u := &U{r: p.r()}
	t := p.tok()
	if t.druh == tKlic {
		p.i++
		switch t.s {
		case "nech", "konst":
			u.t, u.flag = "nech", t.s == "konst"
			u.jm = p.jmena()
			if !u.flag && len(u.jm) == 1 && p.konecPrikazu() {
				u.a = []*U{{t: "hodnota", r: u.r}}
				return u
			}
			p.chci("=")
			u.a = []*U{p.vyrazy()}
			return u
		case "vypis":
			u.t = "vypis"
			if !p.konecPrikazu() {
				u.a = p.seznam()
			}
			return u
		case "pokud":
			return p.pokud(u)
		case "dokud":
			u.t = "dokud"
			u.a = []*U{p.vyraz()}
			u.a = append(u.a, p.telo())
			return u
		case "opakuj":
			u.t = "opakuj"
			u.a = []*U{p.vyraz()}
			p.slovo("krat")
			u.a = append(u.a, p.telo())
			return u
		case "pro":
			if p.vezmi("kazdy") {
				u.t = "prokazdy"
				u.jm = p.jmena()
				if len(u.jm) > 2 {
					selhej(u.r, "pro každý může mít nejvýš dvě proměnné")
				}
				if !p.slovo("v") && !p.slovo("ve") {
					p.selhani("'v'")
				}
				u.a = []*U{p.vyraz()}
				u.a = append(u.a, p.telo())
				return u
			}
			u.t = "pro"
			u.s = p.jmeno()
			p.chci("od")
			od := p.vyraz()
			p.chci("do")
			do := p.vyraz()
			krok := &U{t: "hodnota", r: u.r, h: int64(1)}
			if p.vezmi("krok") {
				krok = p.vyraz()
			}
			u.a = []*U{od, do, krok, p.telo()}
			return u
		case "vyber":
			u.t = "vyber"
			u.a = []*U{p.vyraz()}
			for p.vezmi("\n", ";") {
			}
			for p.je("pripad") {
				c := &U{t: "pripad", r: p.r()}
				p.i++
				c.a = p.seznam()
				p.vezmi("pak")
				c.a = append(c.a, p.blok("pripad", "jinak", "konec"))
				u.a = append(u.a, c)
			}
			if p.vezmi("jinak") {
				u.a = append(u.a, p.blok("konec"))
			}
			p.chci("konec")
			return u
		case "funkce":
			if p.tok().druh == tJmeno {
				jm := p.jmeno()
				u.t, u.s = "fdecl", jm
				u.a = []*U{p.funkceDo(u.r, jm, false)}
				return u
			}
			p.i--
		case "trida":
			return p.trida(u)
		case "zkus":
			u.t = "zkus"
			b := p.blok("chyt", "nakonec", "konec")
			u.a = []*U{b, nil, nil}
			if p.vezmi("chyt") {
				if p.tok().druh == tJmeno {
					u.s = p.jmeno()
				}
				u.a[1] = p.blok("nakonec", "konec")
			}
			if p.vezmi("nakonec") {
				u.a[2] = p.blok("konec")
			}
			if u.a[1] == nil && u.a[2] == nil {
				p.selhani("'chyť'")
			}
			p.chci("konec")
			return u
		case "vyhod":
			u.t = "vyhod"
			u.a = []*U{p.vyraz()}
			return u
		case "pouzij":
			u.t = "pouzij"
			if p.tok().druh != tText {
				p.selhani("jméno souboru v uvozovkách")
			}
			u.s = p.tok().s
			p.i++
			if p.slovo("jako") {
				u.jm = []string{p.jmeno()}
			}
			return u
		case "vrat":
			if p.funkce == 0 {
				selhej(u.r, "'vrať' může být jen uvnitř funkce")
			}
			u.t = "vrat"
			if p.konecPrikazu() {
				u.a = []*U{{t: "hodnota", r: u.r}}
			} else {
				u.a = []*U{p.vyrazy()}
			}
			return u
		case "prerus", "pokracuj":
			if p.smycka == 0 {
				selhej(u.r, "'přeruš' a 'pokračuj' mohou být jen uvnitř cyklu")
			}
			u.t = t.s
			return u
		default:
			p.i--
		}
	}
	v := p.vyraz()
	cile := []*U{v}
	for p.je(",") {
		p.i++
		cile = append(cile, p.vyraz())
	}
	if p.je("=") {
		p.i++
		for _, c := range cile {
			p.cil(c, u.r)
		}
		u.t = "prirad"
		u.a = append(cile, p.vyrazy())
		return u
	}
	if len(cile) > 1 {
		p.selhani("'='")
	}
	if p.je("+=", "-=", "*=", "/=") {
		p.cil(v, u.r)
		u.t, u.s = "priop", p.tok().s[:1]
		p.i++
		u.a = []*U{v, p.vyraz()}
		return u
	}
	u.t = "vyraz"
	u.a = cile
	return u
}

func (p *Parser) cil(c *U, r *Pozice) {
	if c.t != "jmeno" && c.t != "index" && c.t != "pole" {
		selhej(r, "přiřadit jde jen do proměnné, prvku seznamu nebo slovníku a do vlastnosti objektu")
	}
}

func (p *Parser) pokud(u *U) *U {
	u.t = "pokud"
	podm := p.vyraz()
	p.vezmi("pak")
	u.a = []*U{podm, p.blok("jinak", "konec"), nil}
	if p.vezmi("jinak") {
		r2 := p.r()
		if p.vezmi("pokud") {
			u.a[2] = &U{t: "blok", r: r2, a: []*U{p.pokud(&U{r: r2})}}
			return u
		}
		u.a[2] = p.blok("konec")
	}
	p.chci("konec")
	return u
}

func (p *Parser) parametry() (v []Par) {
	for !p.je(")") {
		if len(v) > 0 {
			p.chci(",")
			if v[len(v)-1].zbytek {
				p.selhani("')', parametr s ... musí být poslední")
			}
		}
		var q Par
		q.zbytek = p.vezmi("...")
		q.jm = p.jmeno()
		if !q.zbytek && p.vezmi("=") {
			q.vychozi = p.vyraz()
		} else if !q.zbytek && len(v) > 0 && v[len(v)-1].vychozi != nil {
			p.selhani("'=', za nepovinným parametrem nemůže být povinný")
		}
		v = append(v, q)
	}
	p.i++
	return
}

func (p *Parser) funkceDo(r *Pozice, jm string, metoda bool) *U {
	f := &U{t: "funkce", r: r, s: jm}
	p.chci("(")
	f.par = p.parametry()
	if metoda {
		f.par = append([]Par{{jm: "toto"}}, f.par...)
		f.flag = true
	}
	stara := p.smycka
	p.smycka = 0
	p.funkce++
	f.a = []*U{p.blok("konec")}
	p.i++
	p.funkce--
	p.smycka = stara
	return f
}

func (p *Parser) trida(u *U) *U {
	u.t = "trida"
	u.s = p.jmeno()
	var rodic *U
	if p.vezmi("(") {
		rodic = p.vyraz()
		p.chci(")")
	} else if p.slovo("je") {
		rodic = p.vyraz()
	}
	u.a = []*U{nil}
	obal := u
	skryte := ""
	if rodic != nil {
		trid++
		skryte = "#rodic" + strconv.Itoa(trid)
		u.a[0] = &U{t: "jmeno", r: u.r, s: skryte}
		obal = &U{t: "blok", r: u.r, a: []*U{{t: "nech", r: u.r, jm: []string{skryte}, a: []*U{rodic}}, u}}
	}
	p.rodice = append(p.rodice, skryte)
	for {
		for p.vezmi("\n", ";") {
		}
		if p.vezmi("konec") {
			break
		}
		r := p.r()
		if p.vezmi("funkce") {
			jm := kanon(p.jmeno())
			f := p.funkceDo(r, jm, true)
			u.a = append(u.a, &U{t: "fdecl", r: r, s: jm, a: []*U{f}})
		} else if p.vezmi("nech", "konst") {
			jm := p.jmeno()
			p.chci("=")
			u.a = append(u.a, &U{t: "nech", r: r, s: jm, a: []*U{p.vyraz()}})
		} else {
			p.selhani("'funkce', 'nech' nebo 'konec'")
		}
		p.oddel()
	}
	p.rodice = p.rodice[:len(p.rodice)-1]
	return obal
}

func kanon(jm string) string {
	if n := norm(jm); specialni[n] {
		return n
	}
	return jm
}

func (p *Parser) seznam() []*U {
	v := []*U{p.vyraz()}
	for p.vezmi(",") {
		v = append(v, p.vyraz())
	}
	return v
}

func (p *Parser) vyrazy() *U {
	r := p.r()
	v := p.seznam()
	if len(v) == 1 {
		return v[0]
	}
	return &U{t: "seznam", r: r, a: v}
}

func (p *Parser) lambda() *U {
	r := p.r()
	var par []Par
	if p.tok().druh == tJmeno && p.dalsi().druh == tZnak && p.dalsi().s == "=>" {
		par = []Par{{jm: p.jmeno()}}
	} else if p.je("(") {
		hl, j := 0, p.i
		for ; j < len(p.t)-1; j++ {
			if t := p.t[j]; t.druh == tZnak {
				if t.s == "(" || t.s == "[" || t.s == "{" {
					hl++
				} else if t.s == ")" || t.s == "]" || t.s == "}" {
					if hl--; hl == 0 {
						break
					}
				}
			}
		}
		if t := p.t[min(j+1, len(p.t)-1)]; t.druh != tZnak || t.s != "=>" {
			return nil
		}
		p.i++
		par = p.parametry()
	} else {
		return nil
	}
	p.chci("=>")
	p.funkce++
	v := p.vyraz()
	p.funkce--
	return &U{t: "funkce", r: r, par: par, a: []*U{{t: "blok", r: r, a: []*U{{t: "vrat", r: r, a: []*U{v}}}}}}
}

func (p *Parser) vyraz() *U {
	if f := p.lambda(); f != nil {
		return f
	}
	v := p.uroven(0)
	if r := p.r(); p.vezmi("?") {
		a := p.vyraz()
		p.chci(":")
		return &U{t: "ternar", r: r, a: []*U{v, a, p.vyraz()}}
	}
	return v
}

var priority = [][]string{{"nebo"}, {"zaroven"}, {"==", "!="}, {"<", ">", "<=", ">="}, {"+", "-"}, {"*", "/", "%", "//"}}

func (p *Parser) uroven(n int) *U {
	if n == len(priority) {
		return p.unarni()
	}
	a := p.uroven(n + 1)
	for {
		r, s := p.r(), p.tok().s
		if p.vezmi(priority[n]...) {
			u := &U{t: "op", r: r, s: s, a: []*U{a, p.uroven(n + 1)}}
			if n < 2 {
				u.t = s
			}
			a = u
			continue
		}
		if n == 2 {
			neg := false
			if p.je("neni") && p.dalsi().druh == tJmeno && (p.dalsi().s == "v" || p.dalsi().s == "ve" || p.dalsi().s == "je") {
				neg = true
				p.i++
			}
			var u *U
			if p.slovo("v") || p.slovo("ve") {
				u = &U{t: "obsahuje", r: r, a: []*U{a, p.uroven(n + 1)}}
			} else if p.slovo("je") {
				u = &U{t: "jetypu", r: r, a: []*U{a, p.uroven(n + 1)}}
			} else {
				return a
			}
			if neg {
				u = &U{t: "neni", r: r, a: []*U{u}}
			}
			a = u
			continue
		}
		return a
	}
}

func (p *Parser) unarni() *U {
	r := p.r()
	if p.vezmi("-") {
		return &U{t: "minus", r: r, a: []*U{p.unarni()}}
	}
	if p.vezmi("neni") {
		return &U{t: "neni", r: r, a: []*U{p.uroven(2)}}
	}
	z := p.pripony(p.atom())
	r = p.r()
	if p.vezmi("^") {
		return &U{t: "op", r: r, s: "^", a: []*U{z, p.unarni()}}
	}
	return z
}

func (p *Parser) argumenty() (v []*U) {
	if !p.je(")") {
		v = p.seznam()
	}
	p.chci(")")
	return
}

func (p *Parser) pripony(v *U) *U {
	for {
		r := p.r()
		switch {
		case p.vezmi("("):
			v = &U{t: "volani", r: r, a: append([]*U{v}, p.argumenty()...)}
		case p.vezmi("["):
			var a, b *U
			if !p.je(":") {
				a = p.vyraz()
				if p.vezmi("]") {
					v = &U{t: "index", r: r, a: []*U{v, a}}
					continue
				}
			}
			p.chci(":")
			if !p.je("]") {
				b = p.vyraz()
			}
			p.chci("]")
			v = &U{t: "rez", r: r, a: []*U{v, a, b}}
		case p.vezmi("."):
			jm := kanon(p.jmeno())
			if v.t == "jmeno" && norm(v.s) == "rodic" && len(p.rodice) > 0 {
				s := p.rodice[len(p.rodice)-1]
				if s == "" {
					selhej(r, "třída nemá rodiče")
				}
				p.chci("(")
				v = &U{t: "rodic", r: r, s: jm, a: append([]*U{{t: "jmeno", r: r, s: s}, {t: "jmeno", r: r, s: "toto"}}, p.argumenty()...)}
			} else if p.vezmi("(") {
				v = &U{t: "metoda", r: r, s: jm, a: append([]*U{v}, p.argumenty()...)}
			} else {
				v = &U{t: "pole", r: r, s: jm, a: []*U{v}}
			}
		default:
			return v
		}
	}
}

func (p *Parser) atom() *U {
	t := p.tok()
	r := p.r()
	switch {
	case t.druh == tCislo || t.druh == tText:
		p.i++
		return &U{t: "hodnota", r: r, h: t.h}
	case t.druh == tSlep:
		p.i++
		u := &U{t: "slep", r: r}
		for _, c := range t.casti {
			if !c.vyraz {
				if c.text != "" {
					u.a = append(u.a, &U{t: "hodnota", r: r, h: c.text})
				}
				continue
			}
			q := &Parser{t: lexer(c.text, c.radek, p.pos), pos: p.pos, funkce: p.funkce, rodice: p.rodice}
			u.a = append(u.a, q.vyraz())
			if q.vezmi("\n"); q.tok().druh != tEOF {
				q.selhani("'}'")
			}
		}
		return u
	case t.druh == tJmeno:
		p.i++
		return &U{t: "jmeno", r: r, s: t.s}
	case p.vezmi("pravda"):
		return &U{t: "hodnota", r: r, h: true}
	case p.vezmi("nepravda"):
		return &U{t: "hodnota", r: r, h: false}
	case p.vezmi("nic"):
		return &U{t: "hodnota", r: r}
	case p.vezmi("funkce"):
		return p.funkceDo(r, "", false)
	case p.vezmi("("):
		v := p.vyraz()
		p.chci(")")
		return v
	case p.vezmi("["):
		u := &U{t: "seznam", r: r}
		for !p.je("]") {
			u.a = append(u.a, p.vyraz())
			if !p.vezmi(",") {
				break
			}
		}
		p.chci("]")
		return u
	case p.vezmi("{"):
		u := &U{t: "slovnik", r: r}
		for !p.je("}") {
			var k *U
			if d := p.dalsi(); (p.tok().druh == tJmeno || p.tok().druh == tKlic) && d.druh == tZnak && d.s == ":" {
				k = &U{t: "hodnota", r: p.r(), h: p.tok().puvodni}
				p.i++
			} else {
				k = p.vyraz()
			}
			p.chci(":")
			u.a = append(u.a, k, p.vyraz())
			if !p.vezmi(",") {
				break
			}
		}
		p.chci("}")
		return u
	}
	p.selhani("výraz")
	return nil
}
