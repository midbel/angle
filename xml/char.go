package xml

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

func IsXMLSpace(char rune) bool {
	switch char {
	case 0x20:
	case 0x9:
	case 0xD:
	case 0xA:
	default:
		return false
	}
	return true
}

func IsValidString(str string) bool {
	for _, c := range str {
		if !IsValidChar(c) {
			return false
		}
	}
	return true
}

func IsValidChar(r rune) bool {
	switch {
	case r == 0x09 || r == 0x0A || r == 0x0D:
		return true
	case r >= 0x20 && r <= 0xD7FF:
		return true
	case r >= 0xE000 && r <= 0xFFFD:
		return true
	case r >= 0x10000 && r <= 0x10FFFF:
		return true
	default:
		return false
	}
}

func IsValidStartNameChar(r rune) bool {
	switch {
	case r == colon:
		return true
	case r >= 'A' && r <= 'Z':
		return true
	case r == underscore:
		return true
	case r >= 'a' && r <= 'z':
		return true
	case r >= 0xC0 && r <= 0xD6:
		return true
	case r >= 0xD8 && r <= 0xF6:
		return true
	case r >= 0xF8 && r <= 0x2FF:
		return true
	case r >= 0x370 && r <= 0x37D:
		return true
	case r >= 0x37F && r <= 0x1FFF:
		return true
	case r >= 0x200C && r <= 0x200D:
		return true
	case r >= 0x2070 && r <= 0x218F:
		return true
	case r >= 0x2C00 && r <= 0x2FEF:
		return true
	case r >= 0x3001 && r <= 0xD7FF:
		return true
	case r >= 0xF900 && r <= 0xFDCF:
		return true
	case r >= 0xFDF0 && r <= 0xFFFD:
		return true
	case r >= 0x10000 && r <= 0xEFFFF:
		return true
	default:
		return false
	}
}

func IsValidNameChar(r rune) bool {
	switch {
	case IsValidStartNameChar(r):
		return true
	case r == dash:
		return true
	case r == dot:
		return true
	case r >= '0' && r <= '9':
		return true
	case r == 0xB7:
		return true
	case r >= 0x300 && r <= 0x36F:
		return true
	case r >= 0x203F && r <= 0x2040:
		return true
	default:
		return false
	}
}

func escapeText(str string) string {
	var buf bytes.Buffer
	for i := 0; i < len(str); {
		r, z := utf8.DecodeRuneInString(str[i:])
		i += z

		switch r {
		case langle:
			buf.WriteString("&lt;")
		case ampersand:
			buf.WriteString("&amp;")
		default:
			buf.WriteRune(r)
		}
	}
	return buf.String()
}

func escapeString(str string, quote rune) string {
	var buf bytes.Buffer

	for i := 0; i < len(str); {
		r, size := utf8.DecodeRuneInString(str[i:])
		i += size

		switch r {
		case langle:
			buf.WriteString("&lt;")
		case ampersand:
			buf.WriteString("&amp;")
		case squote:
			if quote == squote {
				buf.WriteString("&apos;")
			} else {
				buf.WriteRune(quote)
			}
		case dquote:
			if quote == dquote {
				buf.WriteString("&quot;")
			} else {
				buf.WriteRune(quote)
			}
		default:
			buf.WriteRune(r)
		}
	}
	return buf.String()
}

func UnescapeString(str string) (string, error) {
	return unescapeString(str)
}

func unescapeString(str string) (string, error) {
	var (
		buf bytes.Buffer
		ptr int
	)
	for ptr < len(str) {
		start := strings.IndexByte(str[ptr:], '&')
		if start < 0 {
			buf.WriteString(str[ptr:])
			break
		}
		end := strings.IndexByte(str[ptr+start:], ';')
		if end < 0 {
			buf.WriteString(str[ptr:])
			break
		} else {
			buf.WriteString(str[ptr : ptr+start])
			entity := str[ptr+start : ptr+start+end+1]
			switch entity {
			case "&lt;":
				buf.WriteRune('<')
			case "&gt;":
				buf.WriteRune('>')
			case "&amp;":
				buf.WriteRune('&')
			case "&apos;":
				buf.WriteRune('\'')
			case "&quot;":
				buf.WriteRune('"')
			default:
				return "", fmt.Errorf("%s: invalid xml entity", entity)
			}
			ptr += start + len(entity)
		}
	}
	return buf.String(), nil
}
