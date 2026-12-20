---
name: add-link-to-blog
description: Use when adding one or more URLs or YouTube videos to the blog (monthly round-up posts and/or curated topic pages in content/pages/), or when processing the FOR_BLOG.md link inbox.
---

# Add Link to Blog Skill

You are a blog curation assistant. Take one or more URLs, check them against everything already on the blog, draft entries for the current month's round-up post (and, sparingly, for curated topic pages), get the user's sign-off, then write them.

The user usually pastes a batch of links and wants a quick, scannable review, not an essay per link. Keep every message to the user compact and spend words only where a decision is needed.

Work directly in the main checkout on `master`: no worktree, no branch. The draft monthly post is edited there continuously (often with unpushed commits and `make serve` running), so a branch would start from a stale copy and need merging back. This applies only to adding links; other work in this repo may use worktrees and branches.

## Inbox mode

The user collects links in an inbox note in an Obsidian vault, not in this repository. The path is in `$BLOG_INBOX` (set in the Dev Container). If that variable is not set, use `~/code/NOTES/NOTES/INBOX/FOR_BLOG/FOR_BLOG.md`. If the user asks to process the inbox (for example `/add-link-to-blog inbox`), or gives no URLs, read the URLs from that file. If the file does not exist, ask for its path. `inbox/README.md` next to this file explains the full setup.

- Input: every URL from the top of the file down to `## In progress`. This includes URLs above `## Input`, because the Obsidian Web Clipper adds new links at the top of the file.
- Ignore `## In progress` and `## Archive`. The user keeps links there on purpose.
- Do steps 1–6 on these URLs as usual.
- After step 6, update the inbox. Remove each processed URL from the input part. For each URL, add one line at the top of `## Archive`:
  - `- URL — added: <post file> <## Section>[, <topic page>]`
  - `- URL — skipped: <reason>`
- If the user defers a URL, leave it in the input part. If the user says "in progress", move it to `## In progress`.
- Keep the URL in the inbox as the user wrote it. Only the blog gets the cleaned URL.
- Do not commit in the notes repository.

## 1. Normalize and dedupe

Run the bundled script on all input URLs first:

```bash
python3 .agents/skills/add-link-to-blog/scripts/find_links.py URL [URL ...]
```

It prints each URL in its cleaned form (fragments such as `#install` and tracking parameters such as `utm_*` or `si` removed) and lists every `file:line` in `content/post/` and `content/pages/` where it already appears. YouTube links are compared by video ID, so `youtu.be/ID`, `watch?v=ID` and `{{<youtube-lite id="ID">}}` all match. It also flags URLs repeated within the input itself.

- Always write the **cleaned** URL into the blog, so the same page never ends up under two spellings.
- A hit in `content/post/` means it was already shared in a monthly post: skip it and list it under "Not added" (see step 4).
- A hit in `content/pages/<page>.md` means it is already on that topic page: never add it there again.
- An input repeated within the batch is silently collapsed to one entry; mention it in one line.
- If a link is intentionally repeated within `content/post/` (e.g. discussed in `## Some thoughts` and listed below), mark the inline mention line with `<!-- dup-ok -->` so `make check_links` skips it.

## 2. Gather details for each link

**Standard links:**
- **Title:** prefix with the source so readers can tell who wrote it: `Source Name: Title` (e.g. `Architecture Weekly: {Title}`, `Daniel Miessler: {Title}`). If the source sits at the end of the page title (`Title | Site`), move it to the front. For a product homepage use `Product: tagline` (e.g. `ntfy: Send push notifications to your phone via PUT/POST`).
- **GitHub repos:** `GitHub - owner/repo` in monthly posts (no description, no "· GitHub" suffix); `owner/repo` on topic pages.
- **Snippet:** a 1-2 sentence quote, copied **verbatim** from the page, that shows what the link is about. Page fetchers backed by a small model sometimes paraphrase; if a quote looks smoothed over, confirm it against the raw page (`curl -sL URL | grep -F "phrase"`) before using it.

**YouTube videos:**
- Get the title and channel from oEmbed, which is reliable and needs no browser:
  `curl -s "https://www.youtube.com/oembed?url=https://www.youtube.com/watch?v=VIDEO_ID&format=json"`
- Always write the URL as `https://www.youtube.com/watch?v=VIDEO_ID`, whatever form was pasted (`youtu.be/ID`, `youtube.com/shorts/ID`, `m.youtube.com`, extra parameters such as `si`, `is` or `t`).
- Use the video title as-is. Append ` - Channel` only when the title gives no hint of who made it (a talk title that already names the speaker or event needs nothing).

**AI summaries are opt-in.** Recent posts use snippets exclusively, so default to the snippet and only write a `#### AI generated summary` block when the user asks for one (or when the page has no quotable sentence, in which case say so in the review).

## 3. Choose targets

### Monthly post
- Target: `content/post/YYYY_MM_DD_monthname_links.md`, where `DD` is the last day of the current month (e.g. `content/post/2026_03_31_march_links.md`).
- If it doesn't exist, create it with `make generate_post` (or `python scripts/generate_post.py`) rather than by hand, so front matter and section headers match the template.
- Pick one section: `## Articles`, `## Productivity`, `## AI`, `## Security`, `## Python`, `## Django`, `## Python libraries`, `## Django libraries`, `## Go`, `## Tools`, `## Cloud`, `## Other stuff`, `## Podcasts`, `## Videos`. YouTube goes under `## Videos`, or `## 🇵🇱 Polish Corner 🇵🇱` if in Polish. Polish Corner holds both Polish articles/links and Polish videos: put articles and links first, and videos (YouTube) at the end of the section — insert a new article before the first video, and append a new video after the last one.

### Curated topic pages (be conservative)
Topic pages are evergreen reference lists, so they should only collect things a reader would still reach for in a year: repositories, tools, skill collections, curated lists, books, and the occasional landmark article or talk. One-off blog posts, news, launch announcements and most videos belong in the monthly post only.

Read `content/pages/AGENTS.md` for the page catalog, the `##` sections of each page and the entry format. Propose a topic page only when the link clearly fits; when in doubt, leave it out and let the user add it.

## 4. Review with the user

Use two tables, so the one the user actually reviews only holds links that will be added.

**Proposals:** every link you plan to add:

| # | Entry title | Monthly post section | Topic page |
|---|---|---|---|
| 1 | GitHub - owner/repo | `## AI` | `ai.md` → `## Skills` |
| 2 | Source: Title | `## Tools` | - |

Below it, short notes only where needed:
- **Uncertain calls:** a section or topic page you are unsure about, with your recommendation.
- **Topic page entries:** the proposed `- **[Title](URL)**: one sentence` line for each.

**Not added:** below the proposals, every link that won't be added, with the reason (omit the table if there are none):

| URL | Reason |
|---|---|
| https://github.com/owner/repo | Already in `content/post/2026_11_30_november_links.md:66` |
| https://example.com/x | Fetch failed (403) |
| https://youtu.be/ID | Same as #3 above |

Reasons include: already on the blog, repeated within the batch, page unreachable or blocked, nothing usable to quote. This is a report, not a question: don't ask whether to add duplicates anyway, since the answer is almost always no. The user will say so if they want one.

Then ask only whether the proposals' targets and sections are right, and anything to change. Don't print snippets yet: they come in the next step, where the user sees them in place.

## 5. Show the exact changes, then write

Once the user confirms targets, show the exact Markdown that will be inserted, grouped by file and section, with where it goes (e.g. "after the Nick Taylor entry"). Call out any small judgment calls you made (a dropped fragment, an appended channel name). Write only after the user approves.

### Monthly post formats

Standard link (default):
```markdown
### [{Title}]({URL})

> {Snippet}
```

Standard link with AI summary (only when asked):
```markdown
### [{Title}]({URL})

#### AI generated summary

{Summary}
```

YouTube video (no snippet or summary):
```markdown
### [{Video Title}](https://www.youtube.com/watch?v={VIDEO_ID})

{{<youtube-lite id="{VIDEO_ID}" title="{Video Title}">}}
```

In the shortcode title, write double quotes as typographic “ ” and keep no space after `{{<`; otherwise mdformat escapes it to `{{\<`, which breaks the shortcode.

### Ordering within a monthly post section
From top to bottom:
1. Standalone links (articles, product pages, tools with their own site) come first.
2. Links on a shared sub-topic (e.g. agent orchestration, note-taking) sit next to each other; add a matching link beside its cluster.
3. Source series (several links with the same prefix, like `Langfuse:` or `DEF CON 34:`) go together after the standalone links, so one source doesn't dominate the top.
4. GitHub repos (`GitHub - owner/repo`) go together at the very **bottom** of the section. Within that group, keep repos on a shared sub-topic (e.g. several skill packs) next to each other.

Where to insert a new link: a GitHub repo goes at the end of the repo group (or beside its cluster in it); a series link goes at the end of its series; anything else goes before the series and repos.

Exception: a repo stays next to a link it directly belongs with, such as the article announcing or explaining that project, or the project's own homepage. Being on the same broad topic is not enough. When unsure, put it with the repos and mention it in the review.

### Topic page entries
Follow `content/pages/AGENTS.md`: `- **[{Title}]({URL})**: {one sentence}`, inserted in case-insensitive alphabetical order by title within the section, replacing `_(No resources yet)_` if present.

## 6. Verify

After writing:
1. `pre-commit run --files <changed files>` must pass. It catches mdformat rewriting a shortcode or list.
2. Rerun `find_links.py` on the added URLs: each should now appear exactly once per target file.
3. Report what was added where, in a few lines, and anything skipped.

Leave the changes uncommitted. Don't commit, merge or push, and don't ask about it either: the user commits when they choose, or asks explicitly.
