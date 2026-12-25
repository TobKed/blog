# Link inbox

The link inbox is a note where you save links for the blog. Later, the `add-link-to-blog` skill
reads the note, adds the links to the blog and archives them in the note.

```
Brave + Obsidian Web Clipper           Obsidian vault (host)                       Blog repository
──────────────────────────  prepend  ──────────────────────────────  skill  ──────────────────────────
one key on a page          ───────▶  ~/code/NOTES/NOTES/INBOX/       ──────▶ content/post/*_links.md
                                       FOR_BLOG/FOR_BLOG.md                  content/pages/*.md
                                     (Dev Container: /workspaces/inbox/)
```

## Parts

| Part                      | Where                                                     | What it does                                                         |
| ------------------------- | --------------------------------------------------------- | -------------------------------------------------------------------- |
| Inbox note                | `~/code/NOTES/NOTES/INBOX/FOR_BLOG/FOR_BLOG.md`           | Holds the saved URLs.                                                |
| Web Clipper template      | `web-clipper-template.json` (this folder)                 | Adds the URL of the page at the top of the inbox note.               |
| Skill                     | `.agents/skills/add-link-to-blog/SKILL.md`, "Inbox mode"  | Reads the inbox, adds the links to the blog, archives them.          |
| Dev Container mount       | `.devcontainer/devcontainer.json`, `Makefile`             | Mounts the inbox folder at `/workspaces/inbox` and sets `BLOG_INBOX`. |
| Security check            | `.devcontainer/verify.sh`                                 | Fails if the inbox folder holds other files than `FOR_BLOG.md`.      |

## Inbox note format

```markdown
https://new-link-from-web-clipper.example
## Input

https://link-you-pasted.example

## In progress

https://link-you-keep-for-later.example

## Archive

- https://done.example — added: 2026_12_31_december_links.md ## AI
- https://old.example — skipped: already in content/post/2026_11_30_november_links.md:66
```

- **Input:** all URLs from the top of the file to `## In progress`. Web Clipper adds URLs above
  `## Input`, because it can only add text at the start or at the end of a note. You can also paste
  URLs under `## Input`.
- **In progress:** URLs that you keep for later. The skill does not touch them.
- **Archive:** the skill adds one line for each processed URL, with the result.

## Setup (one time)

1. In Brave, install Obsidian Web Clipper.
2. Open the Web Clipper settings. Go to **Templates**, click **Import** and select
   `web-clipper-template.json`. If you have more than one vault, select the `NOTES` vault in the
   template.
3. To save with one key, set a key for the Web Clipper command in `brave://extensions/shortcuts`.
4. Save one page and look at the inbox note. If two URLs are on one line, add a newline after
   `{{url}}` in the template.
5. If a Dev Container already exists, create it again, because Docker adds mounts only when it
   creates a container: `make dc-clean && make dc-up`. Then run `make dc-verify`.

## Daily use

1. On a page that you want to share, press the Web Clipper key and save with the "For blog" template.
2. When you have time, run `/add-link-to-blog inbox` on the host or in `make dc-claude`.
3. Approve the proposals. The skill writes to the monthly post and the topic pages, and then
   archives the URLs in the inbox note.
4. Commit the blog from the host. The skill does not commit, and it never commits in the notes
   vault.

## Configuration

- **Other inbox folder:** run `make dc-up DC_INBOX_DIR=/path/to/folder`. On the host, set
  `BLOG_INBOX=/path/to/folder/FOR_BLOG.md` for the agent.
- **No vault on this computer:** `make dc-up` creates an empty inbox folder, so the container
  starts. The skill then asks for URLs.

## Security

In `make dc-claude`, `make dc-agy` and `make dc-pi`, the agent runs without permission prompts and
without an outbound traffic filter. A web page that the agent reads can contain a prompt injection.
Thus the container mounts only the inbox folder, not the vault and not `INBOX/`:

- Keep only `FOR_BLOG.md` in `INBOX/FOR_BLOG/`. Do not put private notes there.
- The agent can change `FOR_BLOG.md`. The vault is in git (obsidian-git), so you can restore it.
