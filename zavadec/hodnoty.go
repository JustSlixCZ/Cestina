package main

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

type V = any

type Seznam struct{ p []V }

type Slovnik struct {
	kde  map[V]int
	k, h []V
	pryc int
}

type diraT struct{}

var dira V = diraT{}

func novySlovnik() *Slovnik { return &Slovnik{kde: map[V]int{}} }

func klic(k V, r *Pozice) V {
	switch x := k.(type) {
	case string, int64, bool:
		return k
	case float64:
		if i, ok := cele(x); ok {
			return i
		}
		return k
	case *big.Int:
		return "\x00" + x.String()
	}
	selhej(r, "klíčem slovníku může být text, číslo nebo pravdivost, ne %s", druh(k))
	return nil
}

func (s *Slovnik) dej(k, h V, r *Pozice) {
	kk := klic(k, r)
	if i, ok := s.kde[kk]; ok {
		s.h[i] = h
		return
	}
	s.kde[kk] = len(s.k)
	if f, ok := k.(float64); ok {
		if i, ok := cele(f); ok {
			k = i
		}
	}
	s.k = append(s.k, k)
	s.h = append(s.h, h)
}

func (s *Slovnik) vem(k V, r *Pozice) (V, bool) {
	if i, ok := s.kde[klic(k, r)]; ok {
		return s.h[i], true
	}
	return nil, false
}

func (s *Slovnik) smaz(k V) bool {
	kk := klic(k, nil)
	i, ok := s.kde[kk]
	if !ok {
		return false
	}
	delete(s.kde, kk)
	s.k[i], s.h[i] = dira, nil
	if s.pryc++; s.pryc > 16 && s.pryc > len(s.k)/2 {
		n := novySlovnik()
		s.projdi(func(k, h V) { n.dej(k, h, nil) })
		*s = *n
	}
	return true
}

func (s *Slovnik) projdi(f func(k, h V)) {
	for i, k := range s.k {
		if k != dira {
			f(k, s.h[i])
		}
	}
}

type Trida struct {
	jm    string
	rodic *Trida
	c     map[string]V
}

func (t *Trida) najdi(jm string) (V, bool) {
	for ; t != nil; t = t.rodic {
		if h, ok := t.c[jm]; ok {
			return h, true
		}
	}
	return nil, false
}

type Objekt struct {
	trida *Trida
	p     *Slovnik
	puvod *Vyjimka
}

func zmensi(n *big.Int) V {
	if n.IsInt64() {
		return n.Int64()
	}
	return n
}

func velke(x V) *big.Int {
	switch x := x.(type) {
	case int64:
		return big.NewInt(x)
	case *big.Int:
		return x
	}
	return nil
}

func desetinne(x V) float64 {
	switch x := x.(type) {
	case int64:
		return float64(x)
	case float64:
		return x
	case *big.Int:
		f, _ := new(big.Float).SetInt(x).Float64()
		return f
	}
	return 0
}

func jeCislo(x V) bool {
	switch x.(type) {
	case int64, float64, *big.Int:
		return true
	}
	return false
}

func druh(x V) string {
	switch x.(type) {
	case nil:
		return "nic"
	case bool:
		return "pravdivost"
	case int64, float64, *big.Int:
		return "číslo"
	case string:
		return "text"
	case *Seznam:
		return "seznam"
	case *Slovnik:
		return "slovník"
	case *Trida:
		return "třída"
	case *Objekt:
		return "objekt"
	}
	return "funkce"
}

func naText(x V, uvnitr bool, hloubka int) string {
	switch x := x.(type) {
	case nil:
		return "nic"
	case bool:
		if x {
			return "pravda"
		}
		return "nepravda"
	case int64:
		return strconv.FormatInt(x, 10)
	case *big.Int:
		return x.String()
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'g', 12, 64)
	case string:
		if uvnitr {
			return `"` + x + `"`
		}
		return x
	case *Seznam:
		if hloubka > 50 {
			return "[...]"
		}
		c := make([]string, len(x.p))
		for i, h := range x.p {
			if s, ok := h.(*Seznam); ok && s == x {
				c[i] = "[...]"
				continue
			}
			c[i] = naText(h, true, hloubka+1)
		}
		return "[" + strings.Join(c, ", ") + "]"
	case *Slovnik:
		if hloubka > 50 {
			return "{...}"
		}
		var c []string
		x.projdi(func(k, h V) {
			if h == V(x) {
				c = append(c, naText(k, true, 0)+": {...}")
				return
			}
			c = append(c, naText(k, true, 0)+": "+naText(h, true, hloubka+1))
		})
		return "{" + strings.Join(c, ", ") + "}"
	case *Funkce:
		if x.k.jm == "" {
			return "<funkce>"
		}
		return "<funkce " + x.k.jm + ">"
	case *Trida:
		return "<třída " + x.jm + ">"
	case *Objekt:
		if f, ok := x.trida.najdi("na_text"); ok && hloubka < 50 {
			t := zavolej(f, []V{x}, nil)
			if s, ok := t.(string); ok {
				return s
			}
			selhej(nil, "na_text() musí vrátit text, ne %s", druh(t))
		}
		return "<" + x.trida.jm + ">"
	}
	return "<?>"
}

func porovnej(a, b V) int {
	if x, ok := a.(int64); ok {
		if y, ok := b.(int64); ok {
			switch {
			case x < y:
				return -1
			case x > y:
				return 1
			}
			return 0
		}
	}
	if x, y := velke(a), velke(b); x != nil && y != nil {
		return x.Cmp(y)
	}
	x, y := desetinne(a), desetinne(b)
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	}
	return 0
}

func stejne(a, b V, hloubka int) bool {
	if druh(a) != druh(b) {
		return false
	}
	if jeCislo(a) {
		return porovnej(a, b) == 0
	}
	if x, ok := a.(*Seznam); ok {
		y := b.(*Seznam)
		if x == y {
			return true
		}
		if len(x.p) != len(y.p) {
			return false
		}
		if hloubka > 1000 {
			selhej(nil, "seznamy jsou do sebe vnořené příliš hluboko")
		}
		for i := range x.p {
			if !stejne(x.p[i], y.p[i], hloubka+1) {
				return false
			}
		}
		return true
	}
	if x, ok := a.(*Slovnik); ok {
		y := b.(*Slovnik)
		if x == y {
			return true
		}
		if len(x.kde) != len(y.kde) {
			return false
		}
		if hloubka > 1000 {
			selhej(nil, "slovníky jsou do sebe vnořené příliš hluboko")
		}
		ok := true
		x.projdi(func(k, h V) {
			if ok {
				g, je := y.vem(k, nil)
				ok = je && stejne(h, g, hloubka+1)
			}
		})
		return ok
	}
	if x, ok := a.(*Objekt); ok && a != b {
		if f, ok := x.trida.najdi("rovna_se"); ok {
			return zavolej(f, []V{a, b}, nil) == true
		}
	}
	return a == b
}

var operatory = map[string]string{"+": "plus", "-": "minus", "*": "krat", "/": "deleno"}

func operace(op string, a, b V, r *Pozice) V {
	if op == "==" || op == "!=" {
		return stejne(a, b, 0) == (op == "==")
	}
	if x, ok := a.(*Objekt); ok {
		if jm := operatory[op]; jm != "" {
			if f, ok := x.trida.najdi(jm); ok {
				return zavolej(f, []V{a, b}, r)
			}
		} else if y, ok := b.(*Objekt); ok && strings.ContainsAny(op, "<>") {
			if f, ok := x.trida.najdi("mensi_nez"); ok {
				p, q := V(x), V(y)
				if op == ">" || op == "<=" {
					p, q = q, p
				}
				h, ok := zavolej(f, []V{p, q}, r).(bool)
				if !ok {
					selhej(r, "menší_než() musí vrátit pravdu nebo nepravdu")
				}
				return h == (len(op) == 1)
			}
		}
	}
	cisla := jeCislo(a) && jeCislo(b)
	sa, ta := a.(string)
	sb, tb := b.(string)
	if op == "+" && !cisla {
		if ta || tb {
			return naText(a, false, 0) + naText(b, false, 0)
		}
		x, ok1 := a.(*Seznam)
		y, ok2 := b.(*Seznam)
		if ok1 && ok2 {
			return &Seznam{append(append(make([]V, 0, len(x.p)+len(y.p)), x.p...), y.p...)}
		}
	}
	switch op {
	case "<", ">", "<=", ">=":
		if cisla || ta && tb {
			c := strings.Compare(sa, sb)
			if cisla {
				c = porovnej(a, b)
			}
			switch op {
			case "<":
				return c < 0
			case ">":
				return c > 0
			case "<=":
				return c <= 0
			}
			return c >= 0
		}
	}
	if !cisla {
		selhej(r, "operace '%s' nejde použít na %s a %s", op, druh(a), druh(b))
	}
	if (op == "/" || op == "%" || op == "//") && desetinne(b) == 0 {
		selhej(r, "nulou se dělit nedá")
	}
	if x, ok := a.(int64); ok {
		if y, ok := b.(int64); ok {
			switch op {
			case "+":
				if s := x + y; (s > x) == (y > 0) {
					return s
				}
			case "-":
				if s := x - y; (s < x) == (y > 0) {
					return s
				}
			case "*":
				if x == 0 || y == 0 {
					return int64(0)
				}
				if s := x * y; s/y == x && !(x == -1 && y == math.MinInt64) && !(y == -1 && x == math.MinInt64) {
					return s
				}
			case "%":
				m := x % y
				if m != 0 && (m < 0) != (y < 0) {
					m += y
				}
				return m
			case "//":
				if !(y == -1 && x == math.MinInt64) {
					d := x / y
					if x%y != 0 && (x < 0) != (y < 0) {
						d--
					}
					return d
				}
			case "/":
				if x%y != 0 {
					return float64(x) / float64(y)
				}
				if !(y == -1 && x == math.MinInt64) {
					return x / y
				}
			}
		}
	}
	if x, y := velke(a), velke(b); x != nil && y != nil {
		z := new(big.Int)
		switch op {
		case "+":
			return zmensi(z.Add(x, y))
		case "-":
			return zmensi(z.Sub(x, y))
		case "*":
			if x.BitLen()+y.BitLen() > 1_000_000 {
				selhej(r, "výsledek je příliš velký")
			}
			return zmensi(z.Mul(x, y))
		case "%":
			z.Rem(x, y)
			if z.Sign() != 0 && (z.Sign() < 0) != (y.Sign() < 0) {
				z.Add(z, y)
			}
			return zmensi(z)
		case "//":
			m := new(big.Int)
			z.QuoRem(x, y, m)
			if m.Sign() != 0 && (m.Sign() < 0) != (y.Sign() < 0) {
				z.Sub(z, big.NewInt(1))
			}
			return zmensi(z)
		case "/":
			zb := new(big.Int)
			if z.QuoRem(x, y, zb); zb.Sign() == 0 {
				return zmensi(z)
			}
			f, _ := new(big.Rat).SetFrac(x, y).Float64()
			return hlidej(f, r)
		case "^":
			if y.Sign() >= 0 {
				if x.BitLen() > 1 && (!y.IsInt64() || y.Int64() > 1_000_000/int64(x.BitLen())) {
					selhej(r, "výsledek je příliš velký")
				}
				if x.BitLen() <= 1 {
					if y.Sign() == 0 || x.Sign() < 0 && y.Bit(0) == 0 {
						return int64(1)
					}
					return zmensi(x)
				}
				return zmensi(z.Exp(x, y, nil))
			}
		}
	}
	x, y := desetinne(a), desetinne(b)
	hlidej(x, r)
	hlidej(y, r)
	switch op {
	case "+":
		return hlidej(x+y, r)
	case "-":
		return hlidej(x-y, r)
	case "*":
		return hlidej(x*y, r)
	case "/":
		return hlidej(x/y, r)
	case "//":
		return zFloatu(math.Floor(x/y), r)
	case "%":
		m := math.Mod(x, y)
		if m != 0 && (m < 0) != (y < 0) {
			m += y
		}
		return m
	}
	if x == 0 && y < 0 {
		selhej(r, "nulou se dělit nedá")
	}
	h := math.Pow(x, y)
	if math.IsNaN(h) {
		selhej(r, "výsledek mocniny není reálné číslo")
	}
	return hlidej(h, r)
}

func hlidej(f float64, r *Pozice) V {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		selhej(r, "výsledek je příliš velký")
	}
	return f
}

func zFloatu(f float64, r *Pozice) V {
	hlidej(f, r)
	n, _ := big.NewFloat(f).Int(nil)
	return zmensi(n)
}
