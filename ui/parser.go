package ui

import (
	"MTKProject/parser"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/antlr4-go/antlr/v4"
)

type tokenType int

const (
	tEOF     tokenType = iota
	tIdent             // writeLines, c, stdout, example ...
	tLParen            // (
	tRParen            // )
	tComma             // ,
	tEq                // =
	tString            // " ... "
	tSemi              // ;
	tInvalid           // invalid single-character tokens
)

type token struct {
	tt  tokenType
	lit string
	pos int
	end int
}

type lexer struct {
	src string
	i   int
}

func newLexer(s string) *lexer { return &lexer{src: s} }

func (lx *lexer) peek() rune {
	if lx.i >= len(lx.src) {
		return 0
	}
	r, _ := utf8.DecodeRuneInString(lx.src[lx.i:])
	return r
}

func (lx *lexer) advance(n int) { lx.i += n }

func (lx *lexer) skipSpaces() {
	for {
		r := lx.peek()
		if r == 0 || !unicode.IsSpace(r) {
			return
		}
		_, sz := utf8.DecodeRuneInString(lx.src[lx.i:])
		lx.advance(sz)
	}
}

func (lx *lexer) next() token {
	lx.skipSpaces()
	start := lx.i
	r := lx.peek()
	if r == 0 {
		return token{tt: tEOF, pos: lx.i, end: lx.i}
	}
	switch r {
	case '(':
		lx.advance(1)
		return token{tt: tLParen, lit: "(", pos: start, end: start + 1}
	case ')':
		lx.advance(1)
		return token{tt: tRParen, lit: ")", pos: start, end: start + 1}
	case ',':
		lx.advance(1)
		return token{tt: tComma, lit: ",", pos: start, end: start + 1}
	case '=':
		lx.advance(1)
		return token{tt: tEq, lit: "=", pos: start, end: start + 1}
	case ';':
		lx.advance(1)
		return token{tt: tSemi, lit: ";", pos: start, end: start + 1}
	case '"':

		lx.advance(1)
		var b strings.Builder
		unclosed := false
		for {
			r := lx.peek()
			if r == 0 || r == '\n' {

				unclosed = true
				break
			}
			if r == '"' {
				lx.advance(1)
				break
			}
			if r == ',' || r == ')' || r == ';' {
				unclosed = true
				break
			}
			_, sz := utf8.DecodeRuneInString(lx.src[lx.i:])
			b.WriteRune(r)
			lx.advance(sz)
		}
		lit := b.String()
		if unclosed {
			lit = "\x00UNCLOSED\x00" + lit
		}
		return token{tt: tString, lit: lit, pos: start, end: lx.i}
	default:

		if unicode.IsLetter(r) || r == '_' {
			var b strings.Builder
			for {
				r := lx.peek()
				if r == 0 || !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_') {
					break
				}
				_, sz := utf8.DecodeRuneInString(lx.src[lx.i:])
				b.WriteRune(r)
				lx.advance(sz)
			}
			return token{tt: tIdent, lit: b.String(), pos: start, end: lx.i}
		}

		_, sz := utf8.DecodeRuneInString(lx.src[lx.i:])
		ch := lx.src[lx.i : lx.i+sz]
		lx.advance(sz)
		return token{tt: tInvalid, lit: ch, pos: start, end: lx.i}
	}
}

type llParser struct {
	tokens      []token
	pos         int
	corrections []string
	src         string
	result      strings.Builder
	valueDepth  int
}

func newParser(s string) *llParser {
	lx := newLexer(s)
	tokens := []token{}
	for {
		tok := lx.next()
		tokens = append(tokens, tok)
		if tok.tt == tEOF {
			break
		}
	}
	return &llParser{
		tokens:      tokens,
		pos:         0,
		src:         s,
		corrections: []string{},
		valueDepth:  0,
	}
}

func (p *llParser) current() token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return token{tt: tEOF}
}

func (p *llParser) advance() {
	if p.pos < len(p.tokens) {
		p.pos++
	}
}

func (p *llParser) expect(tt tokenType, lit string) bool {
	cur := p.current()
	if cur.tt == tt && (lit == "" || cur.lit == lit) {
		p.result.WriteString(tokenToString(cur))
		p.advance()
		return true
	}
	return false
}

func (p *llParser) replace(expected tokenType, expectedLit string) {
	cur := p.current()
	oldStr := tokenToString(cur)
	newStr := expectedLit
	if newStr == "" {
		newStr = tokenToString(token{tt: expected})
	}

	tempResult := p.result.String() + oldStr
	correctedResult := p.result.String() + newStr
	p.corrections = append(p.corrections, fmt.Sprintf("%s\nзаменён '%s' на '%s'\n%s", tempResult, oldStr, newStr, correctedResult))

	p.result.WriteString(newStr)
	p.advance()
}

func (p *llParser) insert(expected tokenType, expectedLit string) {
	newStr := expectedLit
	if newStr == "" {
		newStr = tokenToString(token{tt: expected})
	}

	beforeResult := p.result.String()
	correctedResult := beforeResult + newStr
	p.corrections = append(p.corrections, fmt.Sprintf("%s\nвставлен '%s'\n%s", beforeResult, newStr, correctedResult))

	p.result.WriteString(newStr)
}

func (p *llParser) delete() {
	cur := p.current()
	oldStr := tokenToString(cur)

	tempResult := p.result.String() + oldStr
	correctedResult := p.result.String()
	p.corrections = append(p.corrections, fmt.Sprintf("%s\nудалён '%s'\n%s", tempResult, oldStr, correctedResult))

	p.advance()
}

func tokenToString(tok token) string {
	switch tok.tt {
	case tLParen:
		return "("
	case tRParen:
		return ")"
	case tComma:
		return ","
	case tEq:
		return "="
	case tSemi:
		return ";"
	case tString:
		if strings.HasPrefix(tok.lit, "\x00UNCLOSED\x00") {
			return `"` + strings.TrimPrefix(tok.lit, "\x00UNCLOSED\x00")
		}
		return `"` + tok.lit + `"`
	case tIdent:
		return tok.lit
	case tInvalid:
		return tok.lit
	case tEOF:
		return ""
	}
	return ""
}

func (p *llParser) parse() error {
	// Проверяем что начинается с writeLines
	if !p.expect(tIdent, "writeLines") {
		return fmt.Errorf("строка не начинается с writeLines")
	}

	// Ожидаем '('
	if !p.expect(tLParen, "") {
		return fmt.Errorf("ожидается '(' после writeLines")
	}

	// Парсим аргументы
	p.parseArguments()

	// Ожидаем ')'
	if !p.expect(tRParen, "") {
		cur := p.current()
		if cur.tt == tSemi {
			// Нет ')' перед ';'
			p.insert(tRParen, ")")
			p.advance() // пропускаем ';'
			p.result.WriteString(";")
			return nil // Уже обработали ';', выходим
		} else if cur.tt == tEOF {
			// Нет ')' в конце
			p.insert(tRParen, ")")
		} else {
			p.replace(tRParen, ")")
		}
	}

	// Ожидаем ';'
	if !p.expect(tSemi, "") {
		cur := p.current()
		if cur.tt == tEOF {
			p.insert(tSemi, ";")
		} else if cur.tt == tRParen {
			// Лишняя ')' после правильной ')'
			p.delete()
			// Теперь проверяем ';'
			if p.current().tt == tSemi {
				p.expect(tSemi, "")
			} else {
				p.insert(tSemi, ";")
			}
		} else {
			// Неожиданный токен - заменяем на ';'
			p.replace(tSemi, ";")
		}
	}

	// Проверяем EOF
	if p.current().tt != tEOF {
		// Лишние токены в конце - удаляем
		for p.current().tt != tEOF {
			p.delete()
		}
	}

	return nil
}

func (p *llParser) parseArguments() {
	// Удаляем все неподходящие символы в начале (запятые, точки с запятой, недопустимые символы)
	for {
		cur := p.current()
		if cur.tt == tComma || cur.tt == tSemi || cur.tt == tInvalid {
			p.delete()
		} else {
			break
		}
	}

	cur := p.current()
	if cur.tt == tRParen || cur.tt == tEOF {
		// Нет аргументов - вставляем пустую строку
		tempResult := p.result.String()
		correctedResult := tempResult + `""`
		p.corrections = append(p.corrections, fmt.Sprintf("%s\nдолжен быть хотя бы один аргумент\n%s", tempResult, correctedResult))
		p.result.WriteString(`""`)
		return
	}

	// Парсим первый аргумент
	if !p.parseArgument() {
		// Не удалось распарсить аргумент - вставляем пустую строку
		tempResult := p.result.String()
		correctedResult := tempResult + `""`
		p.corrections = append(p.corrections, fmt.Sprintf("%s\nдолжен быть хотя бы один аргумент\n%s", tempResult, correctedResult))
		p.result.WriteString(`""`)
		return
	}

	// Парсим остальные аргументы
	maxIterations := 100
	for i := 0; i < maxIterations; i++ {
		cur := p.current()

		if cur.tt == tRParen || cur.tt == tSemi || cur.tt == tEOF {
			break
		}

		if cur.tt != tComma {
			if cur.tt == tString || cur.tt == tIdent {
				p.insert(tComma, ",")
			} else {

				p.delete()
				continue
			}
		} else {
			p.expect(tComma, "")
		}

		cur = p.current()

		for cur.tt == tComma || cur.tt == tInvalid {
			p.delete()
			cur = p.current()
		}

		if cur.tt == tRParen || cur.tt == tSemi || cur.tt == tEOF {
			s := p.result.String()
			if strings.HasSuffix(s, ",") {
				p.result.Reset()
				p.result.WriteString(s[:len(s)-1])
				if len(p.corrections) > 0 && strings.Contains(p.corrections[len(p.corrections)-1], "вставлен ','") {
					p.corrections = p.corrections[:len(p.corrections)-1]
				}
			}
			break
		}

		if !p.parseArgument() {
			break
		}
	}
}

func (p *llParser) parseArgument() bool {
	cur := p.current()

	switch cur.tt {
	case tString:
		if strings.HasPrefix(cur.lit, "\x00UNCLOSED\x00") {
			cleanLit := strings.TrimPrefix(cur.lit, "\x00UNCLOSED\x00")

			tempResult := p.result.String() + `"` + cleanLit
			correctedResult := p.result.String() + `"` + cleanLit + `"`
			p.corrections = append(p.corrections, fmt.Sprintf("%s\nзакрыта кавычка\n%s", tempResult, correctedResult))
			p.result.WriteString(`"` + cleanLit + `"`)
			p.advance()
			return true
		}

		p.expect(tString, "")
		return true

	case tIdent:
		if cur.lit == "c" {
			return p.parseVector()
		}

		p.expect(tIdent, "")
		next := p.current()

		if next.tt == tEq {
			p.expect(tEq, "")
			p.valueDepth++
			ok := p.parseArgument()
			p.valueDepth--
			if !ok {
				p.insert(tString, `"example"`)
			}
			return true
		} else {
			if p.valueDepth == 0 {
				p.insert(tEq, "=")
				p.insert(tString, `"example"`)
			}
			return true
		}

	case tLParen:
		p.delete()
		return p.parseArgument()

	case tRParen, tSemi, tEOF:
		return false

	case tComma:
		p.delete()
		return false

	default:
		p.delete()
		return false
	}
}

func (p *llParser) parseVector() bool {
	if !p.expect(tIdent, "c") {
		return false
	}

	if !p.expect(tLParen, "") {
		p.insert(tLParen, "(")
	}

	cur := p.current()
	if cur.tt == tRParen {
		p.expect(tRParen, ")")
		return true
	}

	if !p.parseVectorElement() {
		if p.current().tt != tRParen {
			p.insert(tRParen, ")")
		} else {
			p.expect(tRParen, ")")
		}
		return true
	}

	for {
		cur := p.current()
		if cur.tt == tRParen || cur.tt == tEOF {
			break
		}

		if !p.expect(tComma, "") {

			if cur.tt == tString {
				p.insert(tComma, ",")
			} else {
				p.delete()
				continue
			}
		}

		cur = p.current()
		if cur.tt == tComma {
			p.delete()
			continue
		}
		if cur.tt == tRParen {
			s := p.result.String()
			if strings.HasSuffix(s, ",") {
				beforeResult := s[:len(s)-1]
				afterResult := p.result.String()
				p.corrections = append(p.corrections, fmt.Sprintf("%s\nудалена лишняя запятая\n%s", afterResult, beforeResult))
				p.result.Reset()
				p.result.WriteString(beforeResult)
			}
			break
		}

		if !p.parseVectorElement() {
			break
		}
	}

	if !p.expect(tRParen, "") {
		p.insert(tRParen, ")")
	}

	return true
}

func (p *llParser) parseVectorElement() bool {
	cur := p.current()

	if cur.tt == tString {
		if strings.HasPrefix(cur.lit, "\x00UNCLOSED\x00") {
			cleanLit := strings.TrimPrefix(cur.lit, "\x00UNCLOSED\x00")
			tempResult := p.result.String() + `"` + cleanLit
			correctedResult := p.result.String() + `"` + cleanLit + `"`
			p.corrections = append(p.corrections, fmt.Sprintf("%s\nдобавлена закрывающая кавычка\n%s", tempResult, correctedResult))
			p.result.WriteString(`"` + cleanLit + `"`)
			p.advance()
			return true
		}
		p.expect(tString, "")
		return true
	}

	if cur.tt == tLParen {
		p.delete()
		return p.parseVectorElement()
	}

	return false
}

//func AnalyzeText(src string) (bool, string) {
//	src = strings.TrimSpace(src)
//
//	if !strings.HasPrefix(src, "writeLines") {
//		return false, "игнорируется"
//	}
//
//	p := newParser(src)
//	err := p.parse()
//
//	if err != nil {
//		return false, fmt.Sprintf("игнорируется\n%s", err.Error())
//	}
//
//	if len(p.corrections) == 0 {
//		return true, fmt.Sprintf("корректно\n%s", src)
//	}
//
//	var result strings.Builder
//	result.WriteString("ошибка\n")
//
//	for _, corr := range p.corrections {
//		result.WriteString(corr)
//		result.WriteString("\n")
//	}
//
//	result.WriteString(p.result.String())
//
//	return false, result.String()
//}

func AnalyzeText(text string) string {
	input := antlr.NewInputStream(text)
	lexer := parser.NewWriteLinesLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, 0)
	p := parser.NewWriteLinesParser(stream)

	errorListener := NewErrorListener()
	p.RemoveErrorListeners()
	p.AddErrorListener(errorListener)

	p.Start_()

	if len(errorListener.Errors) > 0 {
		return strings.Join(errorListener.Errors, "\n")
	}
	return "Текст корректен"
}
