package lobby

import "math/rand/v2"

// Word lists for generated VM names, such as "brave-otter". Every pair is a valid name.
var (
	adjectives = []string{
		"amber", "bold", "brave", "brisk", "calm", "clever", "cosmic", "crisp", "dusty", "eager",
		"fancy", "fuzzy", "gentle", "golden", "happy", "hidden", "jolly", "keen", "lucky", "mellow",
		"misty", "nimble", "proud", "quiet", "rapid", "rusty", "shiny", "silent", "sunny", "swift",
		"tidy", "witty",
	}
	nouns = []string{
		"badger", "beacon", "comet", "crane", "falcon", "fern", "fox", "gecko", "harbor", "heron",
		"koala", "lark", "lemur", "maple", "meadow", "moose", "orca", "otter", "panda", "pebble",
		"puffin", "quokka", "raven", "river", "robin", "spruce", "tiger", "toucan", "walrus", "willow",
		"wombat", "yak",
	}
)

func generateName() string {
	return adjectives[rand.IntN(len(adjectives))] + "-" + nouns[rand.IntN(len(nouns))]
}
