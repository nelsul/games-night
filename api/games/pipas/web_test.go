package pipas

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The web code explains the rules and draws the lobby with its own copy of these numbers.
func TestTheWebKnowsTheSameNumbers(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "lib", "games", "pipas", "types.ts"))
	if err != nil {
		t.Skip("web source not here:", err)
	}
	// find returns what comes after "export const <name>", up to the semicolon.
	find := func(name string) string {
		m := regexp.MustCompile(`export const ` + name + `\b[^=]*= ([^;]+);`).FindSubmatch(src)
		if m == nil {
			t.Errorf("%s isn't in types.ts", name)
			return ""
		}
		return string(m[1])
	}
	for name, n := range map[string]int{"MAX_N": MaxN, "MIN_SET": MinSet, "FLIGHT_LEN": FlightLen, "VARAL_SIZE": VaralSize, "WIND_POINTS": WindPoints} {
		if got := find(name); got != strconv.Itoa(n) {
			t.Errorf("%s: %d here, %s on the web", name, n, got)
		}
	}
	for name, want := range map[string][]int{"takeoffChoices": takeoffChoices, "startChoices": startChoices, "clockChoices": clockChoices} {
		var got []int
		if err := json.Unmarshal([]byte(find(name)), &got); err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: %v here, %v on the web (%v)", name, want, got, err)
		}
	}
	// The defaults: every option the server has, with the same value.
	var want map[string]any
	raw, _ := json.Marshal(DefaultOptions())
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	web := find("defaultOptions")
	for key, v := range want {
		if !strings.Contains(web, fmt.Sprintf("%s: %v", key, v)) {
			t.Errorf("default %s is %v here, but not in %s", key, v, web)
		}
	}
	if n := strings.Count(web, ":"); n != len(want) {
		t.Errorf("%d options here, %d on the web", len(want), n)
	}
	var suits []string
	for _, s := range Suits {
		suits = append(suits, "'"+string(s)+"'")
	}
	if got := find("suits"); got != "["+strings.Join(suits, ", ")+"]" {
		t.Errorf("suits %v here, %s on the web", suits, got)
	}
}
