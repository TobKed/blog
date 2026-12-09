# SSH blog

Serves the blog over SSH as a terminal app: the About page (with the social links from
`hugo.toml`), the Links page (with its curated topic subpages), then every published post. Drafts are skipped.

## 3D programs

Both need 256 colors. Locally, add `-p 2222` and use `localhost`.

- `ssh -t ssh.blog.tobked.dev stars`: the blog as a star map, after a short flight through the
  stars. `1` home (about, contact), `2` years, `3` essays; `a`/`d` select, `w`/`s` year, `enter`
  opens, `j`/`l`/`i`/`k` or mouse drag turn, `+`/`-` zoom. A click on a tab, a year or a planet
  also works; a second click on a planet opens it.
- `ssh -t ssh.blog.tobked.dev game`: a first-person maze. Collect the gems, avoid the ghost,
  then find the portal.

Only 2 players at a time can run them (`maxScenes`), so each gets a high frame rate on the small
machine. Reading the blog is not affected.

## Run locally

```sh
make ssh_blog            # go run, needs Go
ssh -p 2222 localhost
```

## Run in Docker

```sh
make ssh_blog_docker     # build the image, start the container on 127.0.0.1:2222
ssh -p 2222 127.0.0.1
docker logs ssh-blog     # connections are logged here
docker rm -f ssh-blog    # stop
```

The image holds only the binary, `hugo.toml`, `content/post/` and `content/pages/`. The server's host key is generated
on first start and kept in the `ssh-blog-data` volume, so the fingerprint survives restarts.
Rebuild after editing posts.

## Host on Fly.io

About $2/month: the dedicated IPv4 (raw TCP does not work on Fly's shared one). The machine
stops when nobody is connected, so the first connection takes a few seconds to start it.

One-time setup:

```sh
brew install flyctl && fly auth login
fly apps create tobked-ssh-blog           # name must match fly.toml and the Makefile
ssh-keygen -t ed25519 -N "" -C ssh-blog -f ssh_blog_key
fly secrets set -a tobked-ssh-blog --stage SSH_HOST_KEY="$(cat ssh_blog_key)"
ssh-keygen -lf ssh_blog_key.pub           # fingerprint to give friends
rm ssh_blog_key ssh_blog_key.pub          # or keep a copy in a password manager
fly ips allocate-v4 -a tobked-ssh-blog    # dedicated, $2/month
fly ips allocate-v6 -a tobked-ssh-blog    # free
```

Deploy (and redeploy after new posts), from the repo root:

```sh
make ssh_blog_fly
ssh tobked-ssh-blog.fly.dev
```

CI (`.github/workflows/ssh_blog.yml`) runs the tests on PRs and `make ssh_blog_fly` on pushes to
`master` that touch posts, pages, `hugo.toml`, the `Makefile`, the workflow or this folder. It needs
a deploy token scoped to the app:
`fly tokens create deploy -a tobked-ssh-blog | gh secret set FLY_API_TOKEN`.

The image is built locally, so only the files in `Dockerfile.dockerignore` leave the machine.
For a custom name, point `A`/`AAAA` records (e.g. `ssh.blog.tobked.dev`) at the addresses
from `fly ips list -a tobked-ssh-blog`. Logs: `fly logs -a tobked-ssh-blog`. Take it down:
`fly apps destroy tobked-ssh-blog`.
