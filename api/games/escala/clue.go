package escala

import (
	"strconv"
	"strings"
	"unicode"
)

var (
	numberUnits = map[string]int{
		"um": 1, "uma": 1, "dois": 2, "duas": 2, "tres": 3, "quatro": 4, "cinco": 5, "seis": 6, "sete": 7, "oito": 8, "nove": 9,
	}
	numberTeens = map[string]int{
		"dez": 10, "onze": 11, "doze": 12, "treze": 13, "catorze": 14, "quatorze": 14, "quinze": 15, "dezesseis": 16, "dezessete": 17, "dezoito": 18, "dezenove": 19, "cem": 100,
	}
	numberTens = map[string]int{
		"vinte": 20, "trinta": 30, "quarenta": 40, "cinquenta": 50, "sessenta": 60, "setenta": 70, "oitenta": 80, "noventa": 90,
	}
	unaccent = strings.NewReplacer("ê", "e", "é", "e")
)

// isNumber reports whether a clue is nothing but a number from 1 to 100, in digits ("34")
// or written out ("trinta e quatro"): that is the secret, not a clue. A number inside a
// clue ("Fusca 68") is fine.
func isNumber(clue string) bool {
	words := strings.FieldsFunc(unaccent.Replace(strings.ToLower(clue)), func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsSymbol(r)
	})
	switch len(words) {
	case 1:
		if n, err := strconv.Atoi(words[0]); err == nil {
			return n >= 1 && n <= 100
		}
		return numberUnits[words[0]]+numberTeens[words[0]]+numberTens[words[0]] > 0
	case 3:
		return numberTens[words[0]] > 0 && words[1] == "e" && numberUnits[words[2]] > 0
	}
	return false
}
