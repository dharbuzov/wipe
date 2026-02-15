package client

import (
	"math/rand"
	"strconv"
	"time"
)

var nicknameAdjectives = []string{
	"amber",
	"brisk",
	"calm",
	"cobalt",
	"ember",
	"lunar",
	"neon",
	"quiet",
	"swift",
	"vivid",
}

var nicknameNouns = []string{
	"fox",
	"owl",
	"dog",
	"cat",
	"otter",
	"koala",
	"panda",
	"wolf",
	"yak",
	"finch",
}

func generateNickname() string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	adj := nicknameAdjectives[rng.Intn(len(nicknameAdjectives))]
	noun := nicknameNouns[rng.Intn(len(nicknameNouns))]
	num := rng.Intn(90) + 10
	return adj + "-" + noun + strconv.Itoa(num)
}
