---
draft: false
title: Month summary - November 2026
date: "2026-11-30"
tags:
  - python
  - blog
  - podcast
  - series
  - aggregate
  - summary
  - month
  - "2026"
slug: 2026-november-links
summary: "Blog over SSH, sandboxed agents in Dev Containers, Simplified Technical English, yazi, and grayscale evenings on macOS"
image: /images/posts/2026/2026_11_xx.jpg
image_alt: "Silhouette of a Dutch windmill and church spire against a sunlit golden sky"
image_caption: "" # optional: line under the cover, e.g. where it was taken or "Photo by …"
categories:
  - summary
---

# November 2026

Time for another monthly post sharing some of the IT discoveries that crossed my path lately.
Below you'll find a mix of articles, links, and resources, some of which tie into my current activities and areas of interest.

## Some thoughts

### SSH this

I enjoy living in the terminal, and recently I noticed a neat trend: job offers where you apply over SSH.
If I recall correctly, it was [herdr](https://herdr.dev) (which I use daily, and like a lot) that hired this way after getting funding.
So I set myself a small goal: make my blog reachable over SSH.
I found this repo ([gh:sharadregoti/sshire](https://github.com/sharadregoti/sshire)) for building these kinds of "hire" sites, and after some tinkering with Claude Code you can now browse the blog with:

`ssh ssh.blog.tobked.dev`

Bonus: try `ssh -t ssh.blog.tobked.dev stars` for a 3D star map, or `ssh -t ssh.blog.tobked.dev game` for an ASCII maze.

### Sandboxed agents in Dev Containers

I use my `add-link-to-blog` skill in Claude Code and Antigravity (`agy`) to fetch info about links and propose where they should go on the blog.
It would be nice to run them in _bypass-permissions_ mode to avoid all confirmation prompts, but that's not something I want on my main machine.
After all, these are random websites, and any of them could prompt-inject my agent into doing something malicious.
I played with [Dev Containers](https://containers.dev/) and built a setup that runs `claude` or `agy` in _bypass-permissions_ mode inside a hardened container.
The risk to my machine isn't zero, but it's low enough that I can let them run without stressing out.
I also added [ULVim](https://github.com/danielmiessler/ULVim) and some `make` commands, so I can edit the whole blog inside the container. <!-- dup-ok -->
On top of that, I made a slightly less restrictive version that runs on [GitHub Codespaces](https://github.com/features/codespaces).
We already build apps reproducibly, so a reproducible dev environment is the natural next step.

### AI tooling

**Claude Code commands.**
After watching [Gui Ferreira's NDC Oslo talk on Claude Code](https://www.youtube.com/watch?v=P3TCZ2xrvbo), I learned (or re-learned) about some cool Claude Code commands. <!-- dup-ok -->
My favourites are: `/focus`, `/simplify`, `/goal`, and the crème de la crème: `/insights`.

**Simplified Technical English.**
From [Karpathy's tweet](https://x.com/karpathy/status/2105819303471976479), I learned about Simplified Technical English ([ASD-STE100](https://en.wikipedia.org/wiki/Simplified_Technical_English)).
Now I often ask the agent to rewrite long, elaborate replies in ASD-STE100, and oh my gosh, my life is so much easier.
It saves me from context overflow (my own, not the model's), so I can focus on brainstorming solutions instead of decoding overcomplicated replies.
Thanks, Karpathy!
Also thanks to Karpathy for [hackertube.org](https://hackertube.org) (videos recommended on Hacker News), which helps me escape my personal YouTube bubble and find cool stuff to watch. <!-- dup-ok -->

**Grilling with skills.**
I watched [Watch me ship a 21,000-line feature with mattpocock/skills](https://www.youtube.com/watch?v=jVBlkOF8sHk) and started making better use of [Matt Pocock's skills](https://github.com/mattpocock/skills/tree/main). <!-- dup-ok -->
While building some tooling, I spent half the time in `/grill-me`, figuring out how the MVP should work.
It worked surprisingly well, and I'll keep exploring it.

**A browser for agents.**
[terminal-browser](https://github.com/zenbu-labs/terminal-browser) is a terminal browser (hah, who could guess) built mainly for coding agents.
Since I use `herdr`, I can tell agents to spin up a pane with it, which has been pretty useful.
It also has an annotation helper, so the agent can easily tell which part of the page I mean.

![Claude Code on the left opens this blog in a terminal-browser pane on the right](/images/posts/2026/2026_11/terminal_browser.png "Claude Code opens this blog in a terminal-browser pane")

### Terminal tooling

I usually review git diffs with [delta](https://github.com/dandavison/delta), but I wanted to try something fancier and more AI-friendly. <!-- dup-ok -->
First I tested [hunk](https://github.com/modem-dev/hunk), but it felt a bit clunky, and the missing option to ignore untracked files was a deal-breaker. <!-- dup-ok -->
So I switched to [diffnav](https://github.com/dlvhdr/diffnav), and now I watch my diffs with `diffnav -w`.
Let's see how it goes. I'm trying to keep my setup slim, so I might drop it too.

My awesome workmate Tomas showed me the terminal file manager [yazi](https://github.com/sxyazi/yazi), and I immediately dropped [lf](https://github.com/gokcehan/lf). <!-- dup-ok -->
(Back in [September 2025](/2025-september-links/) I was eyeing superfile as a replacement, but yazi won.)
I could never get image previews working in `lf` (Ghostty + zsh); in `yazi`, everything works like a charm.

![yazi in Ghostty with an image preview of this month's cover photo](/images/posts/2026/2026_11/yazi.png "yazi with image preview in Ghostty")

### Grayscale evenings on macOS

I think (or at least hope) everyone uses their phone in grayscale in the evenings (_Bedtime Mode_ on Android; on iOS, Settings → Accessibility → Display & Text Size → Color Filters).
Since I spend long evenings and nights staring at a screen, I was happy to find it's easy to set up the same grayscale trick on macOS.

**Set up once**

1. System Settings → Accessibility → Color Filters: turn it on, pick Grayscale as the filter type, then turn it off again (this saves Grayscale as the filter).
2. Scroll to the bottom of Accessibility and click Shortcut. Tick Color Filters.

**Daily use**

- Press ⌥⌘F5 to toggle grayscale on or off.
- Triple-pressing Touch ID does the same.
- If more than one item is ticked in Shortcut, ⌥⌘F5 opens a small menu. Pick Color Filters there. To get a direct toggle, tick only Color Filters.

______________________________________________________________________

## Articles

### [Julian Shapiro: Writing Well Handbook](https://www.julian.com/guide/write/intro)

> After two million words, I've honed these writing tactics. This handbook helps you write nonfiction books and blogs

### [Lenny's Newsletter: State of the tech job market: late 2026](https://www.lennysnewsletter.com/p/state-of-the-tech-job-market-late)

> PMs are winning, engineers are plateauing, designers are hurting, and the biggest AI hiring boom isn’t in software

### [Nathan Chadwick: The homelab guide: smart home, media, Tesla, and going off-grid](https://chadd.ie/blog/homelab-guide-smart-home-media-tesla-off-grid)

> Start with the problem, not the rack. A homelab is just a small always-on server plus good habits.

### [Safeguard Blog: How to Build a Tiny Data Center at Home: A Secure Homelab Guide](https://safeguard.sh/resources/blog/how-to-build-a-tiny-data-center-at-home-homelab)

> start with one quiet, low power machine (a mini PC or a small used server)

### [Bosscher: What I run on my $10 USD OpenStick homelab](https://blog.bosscher.ch/posts/openstick/)

> For 10 USD you basically get a home server with minimal power usage and zero noise!

### [Amazon News: An insider look at Amazon's culture and processes](https://www.aboutamazon.com/news/workplace/an-insider-look-at-amazons-culture-and-processes)

> Working Backwards is a systematic way to vet ideas and create new products. Its key tenet is to start by defining the customer experience, then iteratively work backwards from that point until the team achieves clarity of thought around what to build.

## Productivity

### [Nick Taylor: How I Used Claude Code to Speed Up My Shell Startup by 95%](https://www.nickyt.co/blog/how-i-used-claude-code-to-speed-up-my-shell-startup-by-95percent)

> Dev tooling adds up fast and it's easy to not notice the death by a thousand paper cuts.

### [Daniel Miessler: Your Energy Level Changes How You See the World](https://danielmiessler.com/blog/your-energy-changes-how-you-see-the-world)

> My problems don't change when my energy does; I just see them completely differently

## AI

### [Pi: A terminal-based coding agent](https://pi.dev/)

> Pi is a minimal agent harness. Adapt Pi to your workflows, not the other way around. Customize Pi with extensions, skills, prompt templates, and themes.

### [OpenCode: The open source AI coding agent](https://opencode.ai/)

> OpenCode is an open source agent that helps you write and run code with any AI model. It's available as a terminal-based interface, desktop app, or IDE extension.

### [HumanLayer Blog: show-me: a coding agent skill for compact visual representations](https://www.humanlayer.com/blog/show-me-skill)

> /show-me prompts the agent to use concise visuals to explain what's happening, instead of walls of prose. This is really good for program design - the phase many folks skip these days, but that I think is essential.

### [DPE Summit 2024: This Year in Uber's AI-Driven Developer Productivity Revolution](https://dpe.org/sessions/ty-smith-adam-huda/this-year-in-ubers-ai-driven-developer-productivity-revolution/)

> Uber has formed a dedicated Developer Platform AI effort that spans many teams to deliver on that mantra.

### [FiguringOutWithAI: Spotify's 90% Token Cut: Sell AI Coding Cost Audits](https://www.figuringoutwithai.com/playbooks/spotify-claude-code-token-cost-audit-playbook-2026)

> Mean bulk-read savings were around a whopping 90%.

### [Deeds: a new way to measure work done with AI](https://workdeeds.ai/)

> Pull requests show that code changed. Deeds tries to show what got better.

### [Claude Cookbook: Prompting for frontend aesthetics](https://platform.claude.com/cookbook/coding-prompting-for-frontend-aesthetics#the-prompt)

> Claude can generate high-quality frontends, but without guidance it tends toward generic, conservative designs. This guide shows you how to prompt Claude to produce more distinctive, polished output.

### [Claude Blog: How the Claude Code team does code review](https://claude.dev/blog/solving-code-review-at-anthropic/)

> We didn't remove review. But we did move most of the reading to machines, optimized for human time and attention, and invested heavily in making it fast and easy to undo mistakes.

### [Claude Blog: How the Claude Code team thinks about verification](https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/)

> Verification loops are the building block that lets you delegate more work to Claude. Without them, you can really only run one or two Claudes at a time, because you have to check everything yourself.

### [Orestis Ioannou: My AI Engineering Setup, 15 Months Later](https://oioannou.com/blog/ai-engineering-setup-15-months-later/)

> Fifteen months later, all my engineering work flows through agents. I can delegate all of the implementation without delegating responsibility for what ships.

### [Orestis Ioannou: Building an Internal Company Agent: 5 Things We Got Right and 5 I Would Do Differently](https://oioannou.com/blog/internal-company-agent-lessons/)

> This is not a universal guide to building agents. It is a practical retrospective from building one inside a real company: five things we got right and five I would approach differently today.

### [Moshi: SSH & MOSH Terminal for Claude Code & AI Agents](https://getmoshi.app/)

> Moshi 🐱 is the baby monitor for your AI agents — a terminal built for phones, not shrunken from desktops.

### [terminal-browser: A browser that runs inside your terminal](https://terminal-browser.com/)

> A real browser that runs directly inside your terminal. Your agent can view and control any open browser via the terminal-browser cli

### [OpenTelemetry: Inside the LLM Call: GenAI Observability with OpenTelemetry](https://opentelemetry.io/blog/2026/genai-observability/)

> Your AI agent just took 45 seconds to answer a simple question. Was it the model? A slow tool call? A retry loop?

### [Strands Agents: Amazon saves millions by replacing Sonnet 4.6 with Strands Decider](https://strandsagents.com/blog/amazon-saves-millions-replacing-sonnet-with-strands-decider/)

> Two Amazon engineers swapped Claude Sonnet 4.6 for a decision model in one of the world's biggest internal ticketing systems.

### [Claude Artifact: Interactive presentation on the future of AI](https://claude.ai/artifact/Cy2d8Vn63CnzCtonA1LSah)

#### AI generated summary

A viral one-shot Claude Artifact presentation on the future of AI and the intelligence explosion, rendering real-time 3D graphics, visual transitions, and animated scenes entirely in code inside the browser.

### [Langfuse: Open Source LLMOps Stack](https://oss-llmops-stack.com/)

> You can deploy this stack in a matter of minutes via the templates (HELM or docker compose) in your own environment.

### [Langfuse: Launching the Langfuse AI Gateway](https://langfuse.com/changelog/2026-11-04-ai-gateway-public-beta)

> Your application or coding agent sends its OpenAI or Anthropic requests to Langfuse instead of the provider.

### [Ron Forbes: Build Your Personal AI Assistant with Claude Code](https://www.ronforbes.com/blog/build-your-personal-ai-assistant-with-claude-code)

> Build your own AI assistant in 15 minutes. No coding. I'll show you exactly how I went from zero to 2,000+ organized notes.

### [Ron Forbes: Claude Code as Life Coach: How I Use AI + Obsidian for Personal Growth](https://www.ronforbes.com/blog/claude-code-as-life-coach)

> I pointed Claude Code at my Obsidian vault of years of personal notes, and it became an AI life coach—synthesizing patterns I’d missed and helping me realize a childhood dream had run its course.

### [GitHub - backnotprop/plannotator](https://github.com/backnotprop/plannotator)

> Plannotator is a local, browser-based review surface for AI coding agents: Claude Code, Codex, Copilot CLI, Gemini CLI, OpenCode, Kiro, Droid, Amp, DeepSeek Harness, and Pi.

### [GitHub - goodnight000/api-anything](https://github.com/goodnight000/api-anything)

> Turn any website into an API your agent can call. Learns from the site's own frontend, heals itself when the site changes.

### [GitHub - kepano/obsidian-skills](https://github.com/kepano/obsidian-skills)

> Agent skills for Obsidian. Teach your agent to use Obsidian CLI and open formats including Markdown, Bases, JSON Canvas.

### [GitHub - apache/magpie](https://github.com/apache/magpie)

> Magpie is a curated set of skills for the AI agent you already use

### [GitHub - danyuchn/asd-ste100-skill](https://github.com/danyuchn/asd-ste100-skill)

> ASD-STE100 Simplified Technical English rules, repurposed as a Claude Code skill for rewriting ambiguous agent-facing English.

### [GitHub - xingkongliang/skills-manager](https://github.com/xingkongliang/skills-manager)

> A lightweight desktop app to manage, sync, and organize AI agent skills across 50+ coding tools — Claude Code, Codex, Cursor, Copilot, Gemini CLI, and more.

### [GitHub - andyrewlee/awesome-agent-orchestrators](https://github.com/andyrewlee/awesome-agent-orchestrators)

> A curated list of open source and source available tools for orchestrating agents.

### [GitHub - mvschwarz/openrig](https://github.com/mvschwarz/openrig)

> OpenRig is open-source software for building and running your own network of agents. It turns AI coding agents from a pile of terminal sessions into a persistent, organized team.

### [GitHub - odysseus-dev/odysseus](https://github.com/odysseus-dev/odysseus)

> A self-hosted AI workspace for chat, agents, research, documents, email, notes, calendar, and local model workflows.

### [GitHub - vercel/eve](https://github.com/vercel/eve)

> eve is a filesystem-first framework for durable AI agents. Core agent capabilities live in conventional locations, so projects are easier to inspect, extend, and operate.

## Security

## Python

## Django

## Python libraries

## Django libraries

## Go

## Tools

### [ntfy: Send push notifications to your phone via PUT/POST](https://ntfy.sh/)

> ntfy (pronounced notify) is a simple HTTP-based pub-sub notification service. It allows you to send notifications to your phone or desktop via scripts from any computer, and/or using a REST API.

### [GitHub - sxyazi/yazi](https://github.com/sxyazi/yazi)

> Yazi (means "duck") is a terminal file manager written in Rust, based on non-blocking async I/O. It aims to provide an efficient, user-friendly, and customizable file management experience.

### [GitHub - Canop/broot](https://github.com/Canop/broot)

> Broot is a better way to navigate directories, find files, and launch commands.

### [GitHub - modem-dev/hunk](https://github.com/modem-dev/hunk)

> Hunk is an interactive terminal diff viewer for reviewing code changes, built on OpenTUI and Pierre diffs.

### [GitHub - danielmiessler/ULVim](https://github.com/danielmiessler/ULVim)

> ULVim is a stripped-down, super basic, ultra-fast version of Vim. It is not designed to be constantly modified: it is a dependable workhorse you install once and then just use.

### [GitHub - localsend/localsend](https://github.com/localsend/localsend)

> LocalSend is a free, open-source app that allows you to securely share files and messages with nearby devices over your local network without needing an internet connection.

### [GitHub - makeplane/plane](https://github.com/makeplane/plane)

> Open-source Jira, Linear, Monday, and ClickUp alternative.

### [GitHub - nilbuild/tinyhand](https://github.com/nilbuild/tinyhand)

> A tiny hand on a stick that points at things on your Mac screen.

### [GitHub - f/textream](https://github.com/f/textream)

> A free teleprompter for Mac, iPhone, and iPad. Built for streamers, interviewers, presenters, and podcasters.

## Cloud

## Other stuff

### [HackerTube: The YouTube videos that Hacker News keeps telling each other to watch](https://hackertube.org/)

> The YouTube videos that Hacker News keeps telling each other to watch.

### [Mansi Mittal: Engineer, Speaker & Mentor](https://mansimittal.com/)

> I mentor as a practice, not a product. Sessions are free. I keep a small number of slots so the conversations stay useful.

## Podcasts

## Videos

### [What Claude Code Can Do That You Haven't Tried - Gui Ferreira - NDC Oslo 2026](https://www.youtube.com/watch?v=P3TCZ2xrvbo)

{{<youtube-lite id="P3TCZ2xrvbo" title="What Claude Code Can Do That You Haven't Tried - Gui Ferreira - NDC Oslo 2026">}}

### [Build your own self evolving dev tools an make yourself unique - Steve Sanderson - NDC Oslo 2026](https://www.youtube.com/watch?v=yDLnn9OAHbE)

{{<youtube-lite id="yDLnn9OAHbE" title="Build your own self evolving dev tools an make yourself unique - Steve Sanderson - NDC Oslo 2026">}}

### [AI-Friendly Code: The Missing Link for Speed with Quality • Adam Tornhill • GOTO Copenhagen 2026](https://www.youtube.com/watch?v=ciRTdOIhNCc)

{{<youtube-lite id="ciRTdOIhNCc" title="AI-Friendly Code: The Missing Link for Speed with Quality • Adam Tornhill • GOTO Copenhagen 2026">}}

### [you need to use Herdr RIGHT NOW!! - NetworkChuck](https://www.youtube.com/watch?v=9_FzA-J9S2E)

{{<youtube-lite id="9_FzA-J9S2E" title="you need to use Herdr RIGHT NOW!! - NetworkChuck">}}

### [Your Old Prompts Are Making Claude Worse - Lance Martin, Anthropic](https://www.youtube.com/watch?v=ys6YQ2yfBpM)

{{<youtube-lite id="ys6YQ2yfBpM" title="Your Old Prompts Are Making Claude Worse - Lance Martin, Anthropic">}}

### [How The #1 AI Engineer in The World Actually Uses AI - Nick Saraev](https://www.youtube.com/watch?v=3wCkFtIz88g)

{{<youtube-lite id="3wCkFtIz88g" title="How The #1 AI Engineer in The World Actually Uses AI - Nick Saraev">}}

### [Pocock vs Pstack vs Osmani: Which Skill Pack Wins? - Rob Shocks](https://www.youtube.com/watch?v=sU9MW8Ycq2M)

{{<youtube-lite id="sU9MW8Ycq2M" title="Pocock vs Pstack vs Osmani: Which Skill Pack Wins? - Rob Shocks">}}

### [The Pragmatic Engineer: Software engineering at Google & CS education with Titus Winters](https://www.youtube.com/watch?v=mQu0zN4IvSI)

{{<youtube-lite id="mQu0zN4IvSI" title="The Pragmatic Engineer: Software engineering at Google & CS education with Titus Winters">}}

### [AI Engineer: Rethinking Claude Code Best Practices — Lydia Hallie, Anthropic](https://www.youtube.com/watch?v=vlfCjWuv4es)

{{<youtube-lite id="vlfCjWuv4es" title="AI Engineer: Rethinking Claude Code Best Practices — Lydia Hallie, Anthropic">}}

### [Build the Workshop Before the Software Factory — Armin Ronacher, Earendil](https://www.youtube.com/watch?v=JNexz3Tbiu8)

{{<youtube-lite id="JNexz3Tbiu8" title="Build the Workshop Before the Software Factory — Armin Ronacher, Earendil">}}

### ["I'm more productive, but I've never felt so tired." — Scott Tolinski, @syntaxfm](https://www.youtube.com/watch?v=6zJIyE-Wy_8)

{{<youtube-lite id="6zJIyE-Wy_8" title="“I'm more productive, but I've never felt so tired.” — Scott Tolinski, @syntaxfm">}}

### [The Home Repo: The effortless multi-repo agent setup - Matt Pocock](https://www.youtube.com/watch?v=hWe-j78vNpc)

{{<youtube-lite id="hWe-j78vNpc" title="The Home Repo: The effortless multi-repo agent setup - Matt Pocock">}}

### [mattpocock/skills: A complete AI Coding workflow, end-to-end](https://www.youtube.com/watch?v=M6mYodf0dJM)

{{<youtube-lite id="M6mYodf0dJM" title="mattpocock/skills: A complete AI Coding workflow, end-to-end">}}

### [Watch me ship a 21,000-line feature with mattpocock/skills](https://www.youtube.com/watch?v=jVBlkOF8sHk)

{{<youtube-lite id="jVBlkOF8sHk" title="Watch me ship a 21,000-line feature with mattpocock/skills">}}

### [Why Software Fundamentals Still Matter | Matt Pocock | Total TypeScript & AI Hero Author](https://www.youtube.com/watch?v=n_5EDfJ6-uA)

{{<youtube-lite id="n_5EDfJ6-uA" title="Why Software Fundamentals Still Matter | Matt Pocock | Total TypeScript & AI Hero Author">}}

### [How to Actually Code with AI (ft. Matt Pocock) - NetworkChuck](https://www.youtube.com/watch?v=mU8WKII1gpk)

{{<youtube-lite id="mU8WKII1gpk" title="How to Actually Code with AI (ft. Matt Pocock) - NetworkChuck">}}

### [Jonathan Blow — If AI Solved Coding, Why Is My Software Still the Same?](https://www.youtube.com/watch?v=IRK8h67ol7Q)

{{<youtube-lite id="IRK8h67ol7Q" title="Jonathan Blow — If AI Solved Coding, Why Is My Software Still the Same?">}}

### [TinyHand: a tiny hand pointer for your Mac - Kamran Ahmed](https://www.youtube.com/watch?v=5Z7rl13t7V4)

{{<youtube-lite id="5Z7rl13t7V4" title="TinyHand: a tiny hand pointer for your Mac - Kamran Ahmed">}}

## 🇵🇱 Polish Corner 🇵🇱

### [devszczepaniak.pl: Czy blogowanie w 2026 roku ma jeszcze sens?](https://devszczepaniak.pl/czy-blogowanie-w-2026-roku-ma-jeszcze-sens/)

> Od momentu upowszechnienia się LLM-ów zasięgi bloga, którego czytasz, spadły o około połowę względem lat sprzed pojawienia się LLM-ów.

### [Twój AI Second Brain: jak sensownie zacząć? - Mikołaj Abramczuk](https://www.youtube.com/watch?v=VqYS4ChwLRQ)

{{<youtube-lite id="VqYS4ChwLRQ" title="Twój AI Second Brain: jak sensownie zacząć? - Mikołaj Abramczuk">}}

### [Buduje HOMELAB od ZERA - Co bym kupił? - Michu IT](https://www.youtube.com/watch?v=wKczvgwwFRA)

{{<youtube-lite id="wKczvgwwFRA" title="Buduje HOMELAB od ZERA - Co bym kupił? - Michu IT">}}
