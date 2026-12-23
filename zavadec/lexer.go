package main

import (
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

var bezHacku = strings.NewReplacer(
	"á", "a", "č", "c", "ď", "d", "é", "e", "ě", "e", "í", "i", "ň", "n", "ó", "o",
	"ř", "r", "š", "s", "ť", "t", "ú", "u", "ů", "u", "ý", "y", "ž", "z")

func norm(s string) string { return bezHacku.Replace(strings.ToLower(s)) }

var slozHacky = func() *strings.Replacer {
	var p []string
	pridej := func(znamenko, zaklad, hotove string) {
		h := []rune(hotove)
		for i, z := range []rune(zaklad) {
			p = append(p, string(z)+znamenko, string(h[i]))
		}
	}
	pridej("\u0301", "aeiouyAEIOUY", "áéíóúýÁÉÍÓÚÝ")
	pridej("\u030c", "cdenrstzCDENRSTZ", "čďěňřšťžČĎĚŇŘŠŤŽ")
	pridej("\u030a", "uU", "ůŮ")
	return strings.NewReplacer(p...)
}()

func mnozina(s string) map[string]bool {
	m := map[string]bool{}
	for _, k := range strings.Fields(s) {
		m[k] = true
	}
	return m
}

var klicova = mnozina(`nech vypis pokud pak jinak konec dokud pro kazdy od do krok
	funkce vrat prerus pokracuj zaroven nebo neni pravda nepravda nic
	trida zkus chyt nakonec vyhod pouzij konst`)
var naZacatku = mnozina(`opakuj vyber pripad`)
var otevira = mnozina(`dokud pro funkce trida zkus opakuj vyber`)
var specialni = mnozina(`vytvor na_text plus minus krat deleno rovna_se mensi_nez`)

type Druh int

const (
	tRadek Druh = iota
	tCislo
	tText
	tSlep
	tJmeno
	tKlic
	tZnak
	tEOF
)

type Token struct {
	druh    Druh
	s       string
	puvodni string
	h       V
	radek   int
	casti   []Cast
}

type Cast struct {
	text  string
	vyraz bool
	radek int
}

type Lexer struct {
	z     []rune
	i     int
	radek int
	t     []Token
	st    []byte
	pos   func(int) *Pozice
}

func jeCislice(r rune) bool { return r >= '0' && r <= '9' }
func jePismeno(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func (l *Lexer) chyba(f string, a ...any) { selhej(l.pos(l.radek), f, a...) }

func (l *Lexer) kouk(n int) rune {
	if l.i+n < len(l.z) {
		return l.z[l.i+n]
	}
	return 0
}

func (l *Lexer) dej(t Token) {
	t.radek = l.radek
	if t.puvodni == "" {
		t.puvodni = t.s
	}
	l.t = append(l.t, t)
}

func (l *Lexer) posledni() Token {
	if len(l.t) == 0 {
		return Token{druh: tRadek}
	}
	return l.t[len(l.t)-1]
}

func (l *Lexer) vrchol() byte {
	if len(l.st) == 0 {
		return 'B'
	}
	return l.st[len(l.st)-1]
}

var dvojznaky = []string{"...", "==", "!=", "<=", ">=", "=>", "+=", "-=", "*=", "/=", "//"}

func lexer(zdroj string, radek int, pos func(int) *Pozice) []Token {
	l := &Lexer{z: []rune(slozHacky.Replace(zdroj)), radek: radek, pos: pos}
	for l.i < len(l.z) {
		c := l.z[l.i]
		switch {
		case c == '\n':
			if l.vrchol() == 'B' {
				l.dej(Token{druh: tRadek, s: "\n"})
			}
			l.radek++
			l.i++
		case unicode.IsSpace(c) || c == '\ufeff':
			l.i++
		case c == '#':
			for l.i < len(l.z) && l.z[l.i] != '\n' {
				l.i++
			}
		case jeCislice(c):
			l.cislo()
		case c == '"':
			l.text(false)
		case c == '$' && l.kouk(1) == '"':
			l.i++
			l.text(true)
		case jePismeno(c):
			l.slovo()
		default:
			l.znak()
		}
	}
	if l.vrchol() == 'B' {
		l.dej(Token{druh: tRadek, s: "\n"})
	}
	l.dej(Token{druh: tEOF})
	return l.t
}

func (l *Lexer) cislo() {
	zac := l.i
	if l.z[l.i] == '0' && l.kouk(1) == 'x' {
		l.i += 2
		n := int64(0)
		k := 0
		for ; ; l.i, k = l.i+1, k+1 {
			c := strings.IndexRune("0123456789abcdef", unicode.ToLower(l.kouk(0)))
			if c < 0 || l.kouk(0) == 0 {
				break
			}
			n = n*16 + int64(c)
		}
		if k == 0 || k > 16 {
			l.chyba("divné šestnáctkové číslo")
		}
		l.dej(Token{druh: tCislo, s: string(l.z[zac:l.i]), h: n})
		return
	}
	cifry := func() {
		for jeCislice(l.kouk(0)) || l.kouk(0) == '_' && jeCislice(l.kouk(1)) {
			l.i++
		}
	}
	cifry()
	if l.kouk(0) == '.' && jeCislice(l.kouk(1)) {
		l.i++
		cifry()
	}
	s := string(l.z[zac:l.i])
	l.dej(Token{druh: tCislo, s: s, h: ctiCislo(strings.ReplaceAll(s, "_", ""))})
}

func ctiCislo(s string) V {
	if strings.Contains(s, ".") {
		f, _ := strconv.ParseFloat(s, 64)
		return f
	}
	n, _ := new(big.Int).SetString(s, 10)
	return zmensi(n)
}

func (l *Lexer) text(slep bool) {
	zacRadek := l.radek
	dlouhy := l.kouk(1) == '"' && l.kouk(2) == '"'
	l.i++
	if dlouhy {
		l.i += 2
		if l.kouk(0) == '\r' {
			l.i++
		}
		if l.kouk(0) == '\n' {
			l.i++
			l.radek++
		}
	}
	var b strings.Builder
	var casti []Cast
	for ; ; l.i++ {
		if l.i >= len(l.z) || l.z[l.i] == '\n' && !dlouhy {
			if dlouhy {
				panic(&Neuplny{chybaText(l.pos(zacRadek), "text nemá koncové uvozovky")})
			}
			l.chyba("text nemá koncové uvozovky")
		}
		c := l.z[l.i]
		if c == '\n' {
			l.radek++
		}
		if c == '"' && (!dlouhy || l.kouk(1) == '"' && l.kouk(2) == '"') {
			l.i++
			if dlouhy {
				l.i += 2
			}
			break
		}
		if c == '\\' && l.i+1 < len(l.z) && l.z[l.i+1] != '\n' {
			l.i++
			switch d := l.z[l.i]; {
			case d == 'n':
				b.WriteByte('\n')
			case d == 't':
				b.WriteByte('\t')
			case d == '"' || d == '\\' || slep && (d == '{' || d == '}'):
				b.WriteRune(d)
			default:
				b.WriteByte('\\')
				b.WriteRune(d)
			}
			continue
		}
		if slep && c == '{' {
			casti = append(casti, Cast{text: b.String()})
			b.Reset()
			l.i++
			zac, hl, uv := l.i, 1, false
			for ; ; l.i++ {
				if l.i >= len(l.z) || l.z[l.i] == '\n' {
					l.chyba("v textu chybí }")
				}
				d := l.z[l.i]
				if d == '"' {
					uv = !uv
				} else if uv {
					continue
				} else if d == '{' {
					hl++
				} else if d == '}' {
					if hl--; hl == 0 {
						break
					}
				}
			}
			casti = append(casti, Cast{string(l.z[zac:l.i]), true, l.radek})
			continue
		}
		b.WriteRune(c)
	}
	if slep {
		casti = append(casti, Cast{text: b.String()})
		l.dej(Token{druh: tSlep, s: "text", casti: casti})
		return
	}
	l.dej(Token{druh: tText, s: b.String(), h: b.String()})
}

func (l *Lexer) slovo() {
	zac := l.i
	for l.i < len(l.z) && (jePismeno(l.z[l.i]) || jeCislice(l.z[l.i])) {
		l.i++
	}
	s := string(l.z[zac:l.i])
	k := norm(s)
	p := l.posledni()
	klic := klicova[k] && !(p.druh == tZnak && p.s == ".")
	if naZacatku[k] && (p.druh == tRadek || p.druh == tKlic && p.s == "pak" || p.druh == tZnak && p.s == ";") {
		j := l.i
		for j < len(l.z) && (l.z[j] == ' ' || l.z[j] == '\t') {
			j++
		}
		if j > l.i && j < len(l.z) {
			c := l.z[j]
			klic = jePismeno(c) || jeCislice(c) || c == '"' || c == '$' || k == "pripad" && (c == '-' || c == '(' || c == '[')
		}
	}
	if !klic {
		l.dej(Token{druh: tJmeno, s: s})
		return
	}
	j := l.i
	for j < len(l.z) && l.z[j] == ' ' {
		j++
	}
	if j < len(l.z) && l.z[j] == ':' {
	} else if otevira[k] || k == "pokud" && !(p.druh == tKlic && p.s == "jinak") {
		l.st = append(l.st, 'B')
	} else if k == "konec" && len(l.st) > 0 && l.vrchol() == 'B' {
		l.st = l.st[:len(l.st)-1]
	}
	l.dej(Token{druh: tKlic, s: k, puvodni: s})
}

func (l *Lexer) znak() {
	s := ""
	for _, d := range dvojznaky {
		if strings.HasPrefix(string(l.z[l.i:min(l.i+3, len(l.z))]), d) {
			s = d
			break
		}
	}
	if s == "" {
		s = string(l.z[l.i])
		if !strings.Contains("+-*/%^<>=()[]{},.:;?", s) {
			l.chyba("neznámý znak '%s'", s)
		}
	}
	l.i += len(s)
	switch s {
	case "(", "[", "{":
		l.st = append(l.st, '(')
	case ")", "]", "}":
		for j := len(l.st) - 1; j >= 0; j-- {
			if l.st[j] == '(' {
				l.st = l.st[:j]
				break
			}
		}
	}
	l.dej(Token{druh: tZnak, s: s})
}
