package main

const (
	siteURL   = "https://g0ofycat.github.io/me"
	githubURL = "https://github.com/g0ofycat"
)

const bio = `I do some programming for fun, but I mainly do work in biotechnology; usually consisting of research about how biological systems can be (roughly) translated into computer algorithms. Current project I'm working on consists of mapping multiple systems of (usually) the primate brain to custom reinforcement learning techniques to eventually create an LLM architecture similar to the Transformer. Research paper still in the works :-)`

const homeabout = `machine learning research engineer @ private company.`

const note = `Find all of my work on my github profile.`

var fields = []string{
	"system architecture & design",
	"machine learning",
	"systems programming",
	"mathematics",
}

var languages = []string{"python", "luau", "ts", "c", "c++", "x86-64"}

type project struct {
	Name    string
	Summary string
	URL     string
	Tags    []string
}

var projects = []project{
	{
		Name:    "Okin",
		Summary: "A programming language designed for LLM's.",
		URL:     "https://g0ofycat.github.io/okin/",
		Tags:    []string{"language design", "LLMs"},
	},
	{
		Name:    "x64-mlp",
		Summary: "Full multilayered-perceptron made entirely in x64 assembly.",
		URL:     "https://github.com/g0ofycat/x64-mlp/",
		Tags:    []string{"assembly", "machine learning"},
	},
	{
		Name:    "Locus",
		Summary: "Small chatroom that features encryption, compression, and much more.",
		URL:     "https://github.com/g0ofycat/locus/",
		Tags:    []string{"networking", "cryptography"},
	},
	{
		Name:    "sencd",
		Summary: "Server encryption daemon that reroutes all of your internet traffic towards a secondary server.",
		URL:     "https://github.com/g0ofycat/sencd/",
		Tags:    []string{"daemon", "networking"},
	},
	{
		Name:    "PlayerDatastore",
		Summary: "Scalable player datastore system for Roblox.",
		URL:     "https://github.com/g0ofycat/PlayerDatastore",
		Tags:    []string{"databases", "Roblox"},
	},
	{
		Name:    "rl_framework",
		Summary: "Full reinforcement learning framework for small models in Roblox.",
		URL:     "https://github.com/g0ofycat/rl_framework",
		Tags:    []string{"reinforcement learning", "Roblox"},
	},
	{
		Name:    "Match",
		Summary: "Large scale ELO-Based matchmaking system in Roblox.",
		URL:     "https://github.com/g0ofycat/Match",
		Tags:    []string{"matchmaking", "Roblox"},
	},
}
