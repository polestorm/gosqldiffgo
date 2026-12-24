package sqlread

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/polestorm/gosqldiffgo/schema"
)

// token to kawałek skryptu: 'w' słowo, 'q' nazwa w cudzysłowie, 's' napis, 'n' liczba, 'p' znak.
type token struct {
	kind     byte
	text     string
	line     int
	pos, end int // położenie w źródle, do wycinania tekstu tak, jak go napisano
}

func (t token) is(word string) bool { return t.kind == 'w' && strings.EqualFold(t.text, word) }
func (t token) sign(s string) bool  { return t.kind == 'p' && t.text == s }

// maxName ogranicza szukanie końca nazwy w cudzysłowie: bez tego wejście z samych znaków otwierających
// kosztowałoby czas kwadratowy.
const maxName = 1024

// scanner dzieli skrypt na polecenia. Komentarze i polecenia klienta (\c, DELIMITER, dane po COPY) znikają.
type scanner struct {
	src    string
	engine schema.Engine
	i      int
	line   int
	delim  string
	toks   []token
}

func newScanner(src string, engine schema.Engine) *scanner {
	return &scanner{src: strings.TrimPrefix(src, "\uFEFF"), engine: engine, line: 1, delim: ";"}
}

var dollarRe = regexp.MustCompile(`^\$[A-Za-z_][A-Za-z_0-9]{0,62}\$|^\$\$`)

// statement zwraca następne polecenie; tokeny są ważne do następnego wywołania.
func (s *scanner) statement() ([]token, bool) {
	s.toks = s.toks[:0]
	src := s.src
	depth := 0
	body := 0        // begin i case bez end w treści wyzwalacza
	routine := false // polecenie tworzy wyzwalacz, funkcję albo procedurę z treścią
	startOfLine := s.i == 0 || src[s.i-1] == '\n'
	emit := func(kind byte, text string, line, pos, end int) {
		s.toks = append(s.toks, token{kind, text, line, pos, end})
	}
	for s.i < len(src) {
		i := s.i
		c := src[i]
		switch {
		case c == '\n':
			s.line++
			s.i++
			startOfLine = true
			continue
		case c == ' ' || c == '\t' || c == '\r' || c == '\f':
			s.i++
			continue
		case c == '\\' && startOfLine:
			s.skipLine()
			continue
		case startOfLine && len(s.toks) == 0 && s.engine != schema.PostgreSQL && hasFoldPrefix(src[i:], "delimiter") &&
			i+9 < len(src) && (src[i+9] == ' ' || src[i+9] == '\t'):
			start := i + 9
			s.skipLine()
			if d := strings.TrimSpace(src[start:s.i]); d != "" && len(d) <= 16 {
				s.delim = d
			}
			continue
		case c == '-' && i+1 < len(src) && src[i+1] == '-', c == '#' && s.engine == schema.MySQL:
			s.skipLine()
			continue
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			stop := len(src)
			if end >= 0 {
				stop = i + 2 + end + 2
			}
			s.line += strings.Count(src[i:stop], "\n")
			s.i = stop
			continue
		}
		startOfLine = false
		// koniec polecenia
		if (s.delim == ";" && c == ';' && depth == 0) || (s.delim != ";" && strings.HasPrefix(src[i:], s.delim)) {
			if s.delim == ";" && routine && body > 0 {
				emit('p', ";", s.line, i, i+1)
				s.i++
				continue
			}
			s.i += len(s.delim)
			if len(s.toks) == 0 {
				continue
			}
			s.afterStatement()
			return s.toks, true
		}
		at := s.line
		switch {
		case c == '\'':
			var b strings.Builder
			j := i + 1
			for j < len(src) {
				if src[j] == '\\' && s.engine == schema.MySQL && j+1 < len(src) {
					b.WriteByte(src[j+1])
					if src[j+1] == '\n' {
						s.line++
					}
					j += 2
					continue
				}
				if src[j] == '\'' {
					if j+1 < len(src) && src[j+1] == '\'' {
						b.WriteByte('\'')
						j += 2
						continue
					}
					j++
					break
				}
				if src[j] == '\n' {
					s.line++
				}
				b.WriteByte(src[j])
				j++
			}
			emit('s', b.String(), at, i, j)
			s.i = j
		case c == '"' || c == '`' && s.engine != schema.PostgreSQL || c == '[' && s.engine == schema.SQLite:
			closing := c
			if c == '[' {
				closing = ']'
			}
			// Podwojony znak zamykający wewnątrz nazwy to jeden taki znak ("a""b" to nazwa a"b, `c``d` to c`d);
			// nawias kwadratowy SQLite tego nie zna.
			limit := min(len(src), i+1+maxName)
			var b strings.Builder
			j, closed := i+1, false
			for j < limit && src[j] != '\n' {
				if src[j] == closing {
					if closing != ']' && j+1 < limit && src[j+1] == closing {
						b.WriteByte(closing)
						j += 2
						continue
					}
					closed = true
					break
				}
				b.WriteByte(src[j])
				j++
			}
			if !closed || b.Len() == 0 {
				emit('p', string(c), at, i, i+1)
				s.i++
				break
			}
			emit('q', b.String(), at, i, j+1)
			s.i = j + 1
		case c == '$' && s.engine != schema.MySQL && dollarRe.MatchString(src[i:min(len(src), i+80)]):
			tag := dollarRe.FindString(src[i:min(len(src), i+80)])
			end := strings.Index(src[i+len(tag):], tag)
			stop := len(src)
			if end >= 0 {
				stop = i + len(tag) + end + len(tag)
			}
			emit('s', "", at, i, stop)
			s.line += strings.Count(src[i:stop], "\n")
			s.i = stop
		case c >= '0' && c <= '9':
			j := i
			for j < len(src) && (src[j] >= '0' && src[j] <= '9' || src[j] == '.') {
				j++
			}
			emit('n', src[i:j], at, i, j)
			s.i = j
		case c == '_' || c >= 0x80 || unicode.IsLetter(rune(c)):
			j := i
			for j < len(src) && (src[j] == '_' || src[j] == '$' || src[j] >= 0x80 || src[j] >= '0' && src[j] <= '9' || unicode.IsLetter(rune(src[j]))) {
				j++
			}
			emit('w', src[i:j], at, i, j)
			s.i = j
			if s.engine != schema.PostgreSQL && s.delim == ";" {
				n := len(s.toks)
				last := s.toks[n-1]
				switch {
				case n <= 6 && s.toks[0].is("create") && (last.is("trigger") || last.is("procedure") || last.is("function")):
					routine = true
				case routine && (last.is("begin") || last.is("case")):
					body++
				case routine && last.is("end") && body > 0:
					body--
				}
			}
		default:
			if c == '(' {
				depth++
			} else if c == ')' && depth > 0 {
				depth--
			}
			if c == ':' && i+1 < len(src) && src[i+1] == ':' {
				emit('p', "::", at, i, i+2)
				s.i += 2
				break
			}
			emit('p', string(c), at, i, i+1)
			s.i++
		}
	}
	return s.toks, len(s.toks) > 0
}

func (s *scanner) skipLine() {
	for s.i < len(s.src) && s.src[s.i] != '\n' {
		s.i++
	}
}

// afterStatement pomija dane po COPY … FROM stdin: wiersze do „\.”.
func (s *scanner) afterStatement() {
	t := s.toks
	if !t[0].is("copy") || len(t) < 3 || !t[len(t)-1].is("stdin") && !(len(t) > 3 && hasWords(t, "from", "stdin")) {
		return
	}
	for s.i < len(s.src) {
		start := s.i
		s.skipLine()
		line := strings.TrimRight(s.src[start:s.i], "\r")
		if s.i < len(s.src) {
			s.i++
			s.line++
		}
		if line == `\.` {
			return
		}
	}
}

func hasWords(t []token, a, b string) bool {
	for i := 0; i+1 < len(t); i++ {
		if t[i].is(a) && t[i+1].is(b) {
			return true
		}
	}
	return false
}

func hasFoldPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix)
}

// detectLimit: ile początku skryptu ogląda Detect.
const detectLimit = 1 << 20

var detectPatterns = func() map[schema.Engine][]*regexp.Regexp {
	out := map[schema.Engine][]*regexp.Regexp{}
	for engine, patterns := range map[schema.Engine][]string{
		schema.MySQL:      {`(?i)\bauto_increment\b`, `(?i)\bengine\s*=`, `(?i)\bunsigned\b`, `(?i)^\s*use\s+\S+;`, `(?i)/\*!\d+`},
		schema.SQLite:     {`(?i)\bautoincrement\b`, `(?i)^\s*pragma\b`, `(?i)\bwithout\s+rowid\b`, `(?i)create\s+table\s+(if\s+not\s+exists\s+)?\[`, `(?i)begin\s+transaction`},
		schema.PostgreSQL: {`::\w`, `(?i)\b(big|small)?serial\b`, `(?i)^\s*\\c(onnect)?\b`, `(?i)alter\s+table\s+only\b`, `(?i)\bcharacter\s+varying\b`, `(?i)\bpg_catalog\b`, `(?i)set\s+search_path`, `(?i)\bnextval\s*\(`, `(?i)owner\s+to\b`, `(?i)\btimestamp\s+with(out)?\s+time\s+zone\b`, `(?i)\bgenerated\s+(always|by\s+default)\s+as\s+identity\b`},
	} {
		for _, p := range patterns {
			out[engine] = append(out[engine], regexp.MustCompile("(?m)"+p))
		}
	}
	return out
}()

// Detect guesses the engine a script was written for from what only one engine writes. It returns "" when
// nothing in the first megabyte of the script tells.
func Detect(src []byte) schema.Engine {
	if len(src) > detectLimit {
		src = src[:detectLimit]
	}
	text := string(src)
	score := map[schema.Engine]int{}
	if strings.Contains(text, "`") {
		score[schema.MySQL] += 2
	}
	for engine, patterns := range detectPatterns {
		for _, re := range patterns {
			if re.MatchString(text) {
				score[engine]++
			}
		}
	}
	best, top := schema.Engine(""), 0
	for _, e := range schema.Engines {
		if score[e] > top {
			best, top = e, score[e]
		}
	}
	return best
}
