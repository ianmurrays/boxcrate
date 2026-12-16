package lobby

import "testing"

func TestEveryGeneratedNameIsValid(t *testing.T) {
	for _, a := range adjectives {
		for _, n := range nouns {
			if name := a + "-" + n; !validName.MatchString(name) {
				t.Errorf("%q is not a valid VM name", name)
			}
		}
	}
}
