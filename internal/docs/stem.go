package docs

import "strings"

// Stem is a lower-case English word's stem by the Porter2 (Snowball
// English) algorithm, so "organizations" and "organize" meet at "organ".
func Stem(w string) string {
	if len(w) <= 2 {
		return w
	}
	if s, ok := stemExceptions[w]; ok {
		return s
	}
	b := []byte(strings.TrimPrefix(w, "'"))
	if len(b) <= 2 {
		return string(b)
	}
	for i := range b {
		if b[i] == 'y' && (i == 0 || isVowel(b[i-1])) {
			b[i] = 'Y'
		}
	}
	r1, r2 := regions(b)
	st := &stemmer{b, r1, r2}
	st.step0()
	st.step1a()
	if s := string(st.b); invariant2[s] {
		return s
	}
	st.step1b()
	st.step1c()
	st.step2()
	st.step3()
	st.step4()
	st.step5()
	return strings.ReplaceAll(string(st.b), "Y", "y")
}

var stemExceptions = map[string]string{
	"skis": "ski", "skies": "sky", "dying": "die", "lying": "lie", "tying": "tie",
	"idly": "idl", "gently": "gentl", "ugly": "ugli", "early": "earli", "only": "onli", "singly": "singl",
	"sky": "sky", "news": "news", "howe": "howe", "atlas": "atlas", "cosmos": "cosmos", "bias": "bias", "andes": "andes",
}

// invariant2 are the words Porter2 leaves as they are after step 1a.
var invariant2 = map[string]bool{"inning": true, "outing": true, "canning": true, "herring": true,
	"earring": true, "proceed": true, "exceed": true, "succeed": true}

type stemmer struct {
	b      []byte
	r1, r2 int
}

func isVowel(c byte) bool { return strings.IndexByte("aeiouy", c) >= 0 }

// regions are R1 and R2: where each starts (len(b) when empty).
func regions(b []byte) (int, int) {
	next := func(from int) int {
		for i := from + 1; i < len(b); i++ {
			if !isVowel(b[i]) && isVowel(b[i-1]) {
				return i + 1
			}
		}
		return len(b)
	}
	r1 := -1
	for _, p := range []string{"gener", "commun", "arsen"} {
		if strings.HasPrefix(string(b), p) {
			r1 = len(p)
		}
	}
	if r1 < 0 {
		r1 = next(0)
	}
	return r1, max(next(r1), r1)
}

// shortEnd reports whether the word ends in a short syllable.
func (s *stemmer) shortEnd() bool {
	b, n := s.b, len(s.b)
	if n == 2 {
		return isVowel(b[0]) && !isVowel(b[1])
	}
	return n >= 3 && !isVowel(b[n-3]) && isVowel(b[n-2]) && !isVowel(b[n-1]) && strings.IndexByte("wxY", b[n-1]) < 0
}

func (s *stemmer) ends(x string) bool { return strings.HasSuffix(string(s.b), x) }

// longest is the longest of suffixes the word ends with, "" for none.
func (s *stemmer) longest(suffixes ...string) string {
	best := ""
	for _, x := range suffixes {
		if len(x) > len(best) && s.ends(x) {
			best = x
		}
	}
	return best
}

func (s *stemmer) set(suffix, to string) { s.b = append(s.b[:len(s.b)-len(suffix)], to...) }

func (s *stemmer) in(r int, suffix string) bool { return len(s.b)-len(suffix) >= r }

func (s *stemmer) vowelBefore(n int) bool {
	for _, c := range s.b[:n] {
		if isVowel(c) {
			return true
		}
	}
	return false
}

func (s *stemmer) step0() {
	if x := s.longest("'", "'s", "'s'"); x != "" {
		s.set(x, "")
	}
}

func (s *stemmer) step1a() {
	switch x := s.longest("sses", "ied", "ies", "s", "us", "ss"); x {
	case "sses":
		s.set(x, "ss")
	case "ied", "ies":
		if len(s.b) > 4 {
			s.set(x, "i")
		} else {
			s.set(x, "ie")
		}
	case "s":
		if s.vowelBefore(len(s.b) - 2) {
			s.set(x, "")
		}
	}
}

func (s *stemmer) step1b() {
	x := s.longest("eed", "eedly", "ed", "edly", "ing", "ingly")
	switch x {
	case "":
		return
	case "eed", "eedly":
		if s.in(s.r1, x) {
			s.set(x, "ee")
		}
		return
	}
	if !s.vowelBefore(len(s.b) - len(x)) {
		return
	}
	s.set(x, "")
	switch {
	case s.ends("at") || s.ends("bl") || s.ends("iz"):
		s.b = append(s.b, 'e')
	case s.longest("bb", "dd", "ff", "gg", "mm", "nn", "pp", "rr", "tt") != "":
		s.b = s.b[:len(s.b)-1]
	case s.shortEnd() && s.r1 >= len(s.b):
		s.b = append(s.b, 'e')
	}
}

func (s *stemmer) step1c() {
	n := len(s.b)
	if n > 2 && (s.b[n-1] == 'y' || s.b[n-1] == 'Y') && !isVowel(s.b[n-2]) {
		s.b[n-1] = 'i'
	}
}

var step2Map = map[string]string{
	"tional": "tion", "enci": "ence", "anci": "ance", "abli": "able", "entli": "ent", "izer": "ize", "ization": "ize",
	"ational": "ate", "ation": "ate", "ator": "ate", "alism": "al", "aliti": "al", "alli": "al", "fulness": "ful",
	"ousli": "ous", "ousness": "ous", "iveness": "ive", "iviti": "ive", "biliti": "ble", "bli": "ble", "ogi": "og",
	"fulli": "ful", "lessli": "less", "li": "",
}

var step2Keys, step3Keys, step4Keys = keys(step2Map), keys(step3Map), []string{"al", "ance", "ence", "er", "ic", "able",
	"ible", "ant", "ement", "ment", "ent", "ism", "ate", "iti", "ous", "ive", "ize", "ion"}

func keys(m map[string]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func (s *stemmer) step2() {
	x := s.longest(step2Keys...)
	if x == "" || !s.in(s.r1, x) {
		return
	}
	before := byte(0)
	if n := len(s.b) - len(x); n > 0 {
		before = s.b[n-1]
	}
	switch {
	case x == "ogi" && before != 'l':
	case x == "li" && strings.IndexByte("cdeghkmnrt", before) < 0:
	default:
		s.set(x, step2Map[x])
	}
}

var step3Map = map[string]string{"tional": "tion", "ational": "ate", "alize": "al", "icate": "ic", "iciti": "ic",
	"ical": "ic", "ful": "", "ness": "", "ative": ""}

func (s *stemmer) step3() {
	x := s.longest(step3Keys...)
	if x == "" || !s.in(s.r1, x) || (x == "ative" && !s.in(s.r2, x)) {
		return
	}
	s.set(x, step3Map[x])
}

func (s *stemmer) step4() {
	x := s.longest(step4Keys...)
	if x == "" || !s.in(s.r2, x) {
		return
	}
	if x == "ion" {
		if n := len(s.b) - 3; n == 0 || (s.b[n-1] != 's' && s.b[n-1] != 't') {
			return
		}
	}
	s.set(x, "")
}

func (s *stemmer) step5() {
	n := len(s.b)
	switch s.b[n-1] {
	case 'e':
		if s.in(s.r2, "e") {
			s.set("e", "")
		} else if s.in(s.r1, "e") {
			s.b = s.b[:n-1]
			if s.shortEnd() {
				s.b = append(s.b, 'e')
			}
		}
	case 'l':
		if s.in(s.r2, "l") && n > 1 && s.b[n-2] == 'l' {
			s.set("l", "")
		}
	}
}
