# Dev Container

A hardened container with everything the blog needs (Hugo extended, Python + uv, Go, Node,
Pagefind, headless Chromium, Neovim) and the `claude`, `gemini` and `agy` CLIs. It keeps toolchains and
coding agents off the host: an agent inside sees only this repository and the link inbox folder,
not your `$HOME`.

Needs Docker. The Makefile uses a global `devcontainer` CLI if present, otherwise
`npx @devcontainers/cli`. Start it through the `make` targets: `devcontainer.json` takes the git
directory to mount from the Makefile.

## Usage

| Command                  | What it does                                                   |
| ------------------------ | -------------------------------------------------------------- |
| `make dc-up`             | build and start the container                                  |
| `make dc-claude`         | Claude Code inside, permission prompts skipped                 |
| `make dc-agy`            | Antigravity CLI inside, permission prompts skipped             |
| `make dc-shell`          | interactive shell                                              |
| `make dc-exec CMD="..."` | run one command (pipes and redirects run inside the container) |
| `make dc-verify`         | check the security invariants, toolchains, build and tests     |
| `make dc-statusline`     | copy your `~/.claude/statusline.sh` into the container config  |
| `make dc-stop`           | stop the container                                             |
| `make dc-rebuild`        | rebuild the image without cache and recreate the container     |
| `make dc-clean`          | remove the containers and images of all worktrees              |
| `make dc-purge`          | `dc-clean`, then delete the volumes (asks first)               |

`make serve`, `make preview` and `make ssh_blog` inside the container are reachable on the host at
`localhost:1313`, `:1314` and `:2222`. Those host ports are claimed at start, so stop the host
`make serve` first, and only one container (git worktrees included) runs at a time.

The agent CLIs can't update themselves; `make dc-rebuild` installs their latest. Agent logins and
caches persist in named volumes (`blog-dc-*`) and survive it and `make dc-clean`; `make dc-purge`
deletes them. Neither removes the Docker build cache, which all projects share: run
`docker builder prune` for it.
`dc-claude` and `dc-agy` run `docker` through a symlink named after the agent
(`.devcontainer/.bin/`), so terminal multiplexers that detect agents by process name, such as
herdr, recognise them.

Claude Code in the container and in a codespace uses the status line in
`.devcontainer/claude/statusline.sh`; `post-create.sh` sets it in the Claude settings. After you
change `~/.claude/statusline.sh`, run `make dc-statusline` while the container runs, and commit the
copy. The container writes the copy, because a host write into the repository can follow a symlink
that the container plants. For the same reason, do not link the host file to the repository copy:
the host runs the status line.

## Neovim

`nvim` is the editor (`$EDITOR`) in the container and in a codespace, with the config in
`.devcontainer/nvim/init.lua`. It renders markdown. It reloads a file that an agent changes when you switch
buffers, go back to the window, or stop typing for 4 seconds.
`make edit` / `make edit_prev` open the current / previous month's links post in it.

Keys of this setup:

| Key                      | What it does                                                    |
| ------------------------ | --------------------------------------------------------------- |
| `-`                      | file browser (oil) in the folder of the file; `-` again goes up |
| `Space f` / `Space /`    | find a file by name / search the text of all files              |
| `gO`                     | list the headings of the markdown file                          |
| `Ctrl-^`                 | go back to the previous file                                    |
| `:RenderMarkdown toggle` | show the raw markdown                                           |

In oil, `Enter` opens and `g?` lists its keys; edit the lines to create, rename or delete files,
then `:w` applies the changes. In the finder, `Ctrl-n` / `Ctrl-p` move, `Enter` opens, `Ctrl-v`
opens in a split, `Esc` closes.

Other useful keys, built into Neovim:

| Key                     | What it does                                           |
| ----------------------- | ------------------------------------------------------ |
| `]]` / `[[`             | next / previous markdown heading                       |
| `Ctrl-o` / `Ctrl-i`     | back / forward through the cursor positions            |
| `*`                     | search for the word below the cursor                   |
| `gg` / `G`              | start / end of the file                                |
| `u` / `Ctrl-r`          | undo / redo                                            |
| `.`                     | do the last change again                               |
| `ciw` / `ci"` / `ci(`   | change a word / the text in quotes / in parentheses    |
| `Ctrl-w v` / `Ctrl-w s` | split the window vertically / horizontally             |
| `Ctrl-w w` / `Ctrl-w q` | next window / close the window                         |
| `:w` / `:q` / `:e!`     | save / quit / discard the changes and reload from disk |

## GitHub Codespaces

1. Create the codespace with "New with options".
2. Select the `blog-codespaces` configuration (`.devcontainer/codespaces/devcontainer.json`).

The default configuration operates only on your computer, through `make`. The `blog-codespaces`
configuration uses the same image. In the codespace, run `make serve`, `claude` and the other
commands directly. The `make dc-*` targets and `.devcontainer/verify.sh` are only for the local
container.
A codespace runs in UTC, so the status line shows the reset times in UTC.

The security model below does not apply to a codespace:

- A codespace has a GitHub token that can push to this repository.
- `.git` is writable. Thus an agent in a codespace can commit and push.
- The container keeps its Linux capabilities. With the capabilities removed, the creation of the
  codespace failed.
- An agent in a codespace cannot access your computer.

## Updating versions

| What                   | Bump it in                    | Then, for the container                                  |
| ---------------------- | ----------------------------- | -------------------------------------------------------- |
| Hugo                   | `mise.toml`                   | update the two sha256 sums (below), `make dc-rebuild`    |
| Python                 | `.python-version`             | `make dc-rebuild`                                        |
| Python packages        | `requirements.txt`            | `make dc-rebuild`                                        |
| Pagefind               | `Makefile`                    | nothing                                                  |
| Go                     | `scripts/ssh_blog/go.mod`     | nothing (Go fetches the toolchain `go.mod` asks for)     |
| `claude`, `gemini`     | not pinned                    | `make dc-rebuild` installs the latest                    |
| Node, uv, Go bootstrap | `.devcontainer/Dockerfile`    | `make dc-rebuild`                                        |
| Neovim                 | `.devcontainer/Dockerfile`    | update the two sha256 sums (below), `make dc-rebuild`    |
| Neovim plugins         | `.devcontainer/nvim/init.lua` | set the commit of the new tag (below), `make dc-rebuild` |

To print the new Neovim sums (replace `X.Y.Z`), then put them in step 5b of the `Dockerfile`:

```sh
curl -fsSL https://api.github.com/repos/neovim/neovim/releases/tags/vX.Y.Z \
  | grep -E '"(name|digest)"' | grep -A1 -E 'linux-(x86_64|arm64)\.tar\.gz"'
```

To print the commit of a new plugin tag (replace `REPO` and `vX.Y.Z`):

```sh
git ls-remote https://github.com/REPO 'refs/tags/vX.Y.Z' 'refs/tags/vX.Y.Z^{}' | tail -1
```

CI reads Hugo and Python from the same files. `make dc-verify` fails on a Hugo or Python mismatch,
which means the image is older than the pin: run `make dc-rebuild`.

Hugo's download is checked against sha256 sums pinned in step 3 of the `Dockerfile`, one for
`amd64` and one for `arm64`. After changing the version in `mise.toml`:

1. Print the new sums (replace `X.Y.Z` with the new version):

   ```sh
   curl -fsSL https://github.com/gohugoio/hugo/releases/download/vX.Y.Z/hugo_X.Y.Z_checksums.txt \
     | grep -E 'extended_X.Y.Z_linux-(amd64|arm64).tar.gz'
   ```

2. In step 3 of `.devcontainer/Dockerfile`, replace the `amd64)` and `arm64)` sums with them.

3. Run `make dc-rebuild`.

If you skip this, `make dc-rebuild` stops at step 3 and prints the same instructions with the
version filled in.

## Security model

- Runs as `vscode` with all capabilities dropped, `no-new-privileges` and no `sudo`.
- No SSH agent, SSH keys, git push credentials or host env secrets are passed in.
- `.git` is mounted read-only: `git status`, `diff` and `log` work inside, but nothing there can
  stage or commit, or plant a hook or config your host `git` would execute. Commit and push from
  the host.
- The working tree itself is shared read-write, so an agent can edit anything you later run on the
  host: the `Makefile`, scripts, `.pre-commit-config.yaml`, `.claude/` settings. Read `git status`
  and `git diff` before committing or running repo code on the host.
- The only host folder outside the repository is the link inbox (`DC_INBOX_DIR`, mounted
  read-write at `/workspaces/inbox`). It must hold only `FOR_BLOG.md`, a list of public URLs:
  never put other notes in it. `make dc-verify` checks this. See
  `.agents/skills/add-link-to-blog/inbox/README.md`.
- No outbound traffic filtering, on purpose: agents fetch arbitrary sites to add links, and any
  rule that allows that also allows exfiltration. What's inside is a public repo and the agents'
  own OAuth tokens, which you can revoke by logging out.
- Prompts are skipped only via `make dc-claude` / `make dc-agy`; plain `claude` and `agy` inside
  the container ask as usual.

Not run inside: `scripts/test_links` (its Selenium Chrome sandbox can't start without
capabilities), Docker-based targets and deploys.
