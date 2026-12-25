// Package app contains the product modules.
package app

import "github.com/imranbru99/hermes-agent-alternative-source-code/internal/platform"

// Brand is the product description used on every page.
var Brand = platform.Brand{
	Name: "Talaria", Tagline: "An agent that remembers, learns and shows up on time",
	Description: "Talaria is a self-hosted AI agent platform. Agents keep long-term memory, turn finished work into reusable skills, run on schedules and answer over webhooks and Telegram.",
	Repo:        "https://github.com/imranbru99/hermes-agent-alternative-source-code",
	Features: []platform.Feature{
		{Icon: "bolt", Title: "Agents with real tools", Text: "Each agent has its own instructions, tool list and step limit. It can read web pages, search Wikipedia, calculate and write files."},
		{Icon: "brain", Title: "Long-term memory", Text: "Facts are stored per workspace, searched before each run and editable by people. Nothing is remembered that you cannot see."},
		{Icon: "book", Title: "Skills from finished work", Text: "Save a good run as a skill. The next matching request starts from the steps that already worked."},
		{Icon: "clock", Title: "Schedules", Text: "Five-field cron expressions with time zones. Results land in the run list and in your notifications."},
		{Icon: "plug", Title: "Channels", Text: "Accept work from signed webhooks or a Telegram bot, and send each answer back to where it came from."},
		{Icon: "list", Title: "Every step on record", Text: "Watch a run live. Inputs, outputs, timing and token counts stay attached to it."},
	},
	FAQ: []platform.QA{
		{Q: "Do I need an AI provider?", A: "Not to start. A built-in rule-based planner handles links, sums, lookups, dates and saved facts. Open-ended reasoning needs a language model. Any OpenAI-compatible endpoint works."},
		{Q: "Where is my data stored?", A: "In one SQLite file on your own server. Nothing is sent elsewhere unless you connect a model or a channel."},
		{Q: "Is Talaria the same as Hermes Agent?", A: "No. Talaria is an independent project with its own code. It covers similar needs and has no connection to Nous Research."},
		{Q: "Can several clients share one installation?", A: "Yes. Every workspace has separate members, agents, memory, keys and billing."},
		{Q: "How do paid plans work?", A: "The administrator confirms manual payments, or connects Stripe for card checkout."},
	},
	Plans: []platform.Plan{
		{Key: "free", Name: "Solo", Blurb: "For trying it out.", Limits: map[string]int64{"runs": 50, "seats": 2, "agents": 2, "schedules": 1}, Perks: []string{"50 runs a month", "2 agents", "1 schedule", "2 seats"}},
		{Key: "team", Name: "Team", Blurb: "For a team with regular work.", Price: 2900, Limits: map[string]int64{"runs": 2000, "seats": 10, "agents": 20, "schedules": 25}, Perks: []string{"2,000 runs a month", "20 agents", "25 schedules", "10 seats"}},
		{Key: "studio", Name: "Studio", Blurb: "For agencies running client work.", Price: 9900, Limits: map[string]int64{"runs": -1, "seats": -1, "agents": -1, "schedules": -1}, Perks: []string{"Unlimited runs", "Unlimited agents", "Unlimited schedules", "Unlimited seats"}},
	},
	Nav: []platform.NavItem{
		{Href: "/app/chats", Label: "Chat", Icon: "chat", Min: "viewer"}, {Href: "/app/runs", Label: "Runs", Icon: "play", Min: "viewer"},
		{Href: "/app/agents", Label: "Agents", Icon: "bolt", Min: "viewer"}, {Href: "/app/memories", Label: "Memory", Icon: "brain", Min: "viewer"},
		{Href: "/app/skills", Label: "Skills", Icon: "book", Min: "viewer"}, {Href: "/app/schedules", Label: "Schedules", Icon: "clock", Min: "viewer"},
		{Href: "/app/channels", Label: "Channels", Icon: "plug", Min: "manager"},
	},
	Metrics: map[string]string{"runs": "runs"},
	Post: platform.Post{Title: "What an assistant should remember", Summary: "A short memory that is right beats a long one that is vague.",
		Body: "It is tempting to let an assistant remember everything. After a month it knows three addresses for the same customer and trusts all of them.\n\nKeep facts that stay true for a while and that you would tell a new colleague on the first day: who approves invoices, which report goes out on Friday, what the customer never wants to hear. Leave out moods, guesses and anything with a date that has passed.\n\nRead the list once a month and delete without mercy. In Talaria you can see every fact, correct it or remove it."},
	About:     []string{"Most assistants forget the conversation as soon as it ends. Talaria keeps what matters: the facts you confirm, the steps that worked and the jobs that repeat.", "It is one Go binary with an embedded database, so a small server is enough to run it for a whole team."},
	DocsIntro: "Use the REST API to manage agents, memory, skills and schedules, and to start runs from your own software.",
}
