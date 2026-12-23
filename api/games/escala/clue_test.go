package escala

import (
	"strconv"
	"testing"
)

func TestAClueIsNotANumber(t *testing.T) {
	for n := 1; n <= 100; n++ {
		if !isNumber(strconv.Itoa(n)) {
			t.Fatalf("%d is a number", n)
		}
	}
	for _, c := range []string{"34", " 34! ", "“34”", "34%", "034", "um", "Uma", "TRÊS", "dez", "quatorze", "Cem", "trinta e quatro", "Vinte e uma", "noventa  e nove."} {
		if !isNumber(c) {
			t.Fatalf("%q is only a number", c)
		}
	}
	for _, c := range []string{"Fusca 68", "68 fuscas", "0", "101", "1000", "3,5", "dez reais", "um gato", "cem anos de solidão", "sessenta e poucos", "e", "...", "meia dúzia"} {
		if isNumber(c) {
			t.Fatalf("%q is a clue", c)
		}
	}
	s := newMatch(t, 3, 3)
	if err := Apply(s, "a", Action{Type: "clue", Text: "34"}, rng()); err == nil || len(s.Clues) != 0 {
		t.Fatal("a number is not a clue")
	}
	if err := Apply(s, "a", Action{Type: "clue", Text: "Fusca 68"}, rng()); err != nil {
		t.Fatal(err)
	}
}
