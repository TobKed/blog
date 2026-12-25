PY?=python3
HUGO?=hugo
FLY?=fly
DEVCONTAINER?=$(shell command -v devcontainer 2>/dev/null || echo "npx -y @devcontainers/cli")
HUGO_BIND?=127.0.0.1
# devcontainer.json mounts it at the same path, so git also works when the checkout is a worktree
export DC_GIT_COMMON_DIR := $(shell git rev-parse --path-format=absolute --git-common-dir 2>/dev/null)
# the link inbox folder, mounted read-write into the Dev Container (.agents/skills/add-link-to-blog/inbox/README.md)
export DC_INBOX_DIR ?= $(HOME)/code/NOTES/NOTES/INBOX/FOR_BLOG
# host time zone, so times inside the container (status line reset times) match the host
ifndef DC_TZ
export DC_TZ := $(shell readlink /etc/localtime 2>/dev/null | sed 's|.*/zoneinfo/||')
endif
SSH_BLOG_ADDR?=localhost:2222

BASEDIR=$(CURDIR)
OUTPUTDIR=$(BASEDIR)/public

.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo 'Makefile for a Hugo Web site                                              '
	@echo ''
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
	@echo ''

.PHONY: build
build: ## build the web site
	$(HUGO) --gc

.PHONY: clean
clean: ## remove the generated files
	[ ! -d $(OUTPUTDIR) ] || rm -rf $(OUTPUTDIR)

.PHONY: serve
serve: ## serve site locally at http://localhost:1313 (with drafts)
	# -M renders to memory: without it the server serves public/ from disk, so a
	# concurrent `make build` overwrites it with production (blog.tobked.dev) URLs.
	$(HUGO) server -D -M --bind $(HUGO_BIND)

.PHONY: publish
publish: ## generate using production settings (deploys happen in CI)
	$(HUGO) --gc --minify
	npx -y pagefind@1.6.0 --site $(OUTPUTDIR) --output-subdir _pagefind

.PHONY: preview
preview: publish ## build like production (incl. search index) and serve public/ at :1314
	# `make serve` renders to memory, so /_pagefind/ does not exist there and the
	# search page is an empty box. Use this to exercise search locally.
	cd $(OUTPUTDIR) && $(PY) -m http.server 1314

.PHONY: resize_images
resize_images: ## resize images in scripts/resize_photos/input
	$(PY) scripts/resize_photos/main.py

.PHONY: generate_post
generate_post: ## generate a new post
	$(PY) scripts/generate_post.py

.PHONY: edit
edit: ## open the current month's links post in nvim
	nvim content/post/$$(date +%Y_%m)_*_links.md

.PHONY: edit_prev
edit_prev: ## open the previous month's links post in nvim
	nvim content/post/$$(date -v1d -v-1m +%Y_%m 2>/dev/null || date -d "$$(date +%Y-%m-01) -1 month" +%Y_%m)_*_links.md

.PHONY: check_links
check_links: ## report duplicated links across posts
	$(PY) scripts/check_duplicate_links.py $(FILES)

.PHONY: check_theme
check_theme: ## theme regression checks against a running `make preview`
	node scripts/check_mobile.mjs $(URL)

.PHONY: ssh_blog
ssh_blog: ## serve the blog over SSH at localhost:2222
	cd scripts/ssh_blog && go run . -addr $(SSH_BLOG_ADDR)

.PHONY: check_docker
check_docker:
	@docker version >/dev/null 2>&1 || { echo "Error: Docker is not running."; exit 1; }

.PHONY: check_dc_ports
check_dc_ports: check_docker
	@other=$$(docker ps --filter label=dev.tobked.blog.devcontainer --format '{{.ID}} {{.Label "devcontainer.local_folder"}}' | grep -v " $(BASEDIR)$$"); \
	[ -z "$$other" ] || { echo "Error: the Dev Container of another checkout holds ports 1313/1314/2222. Stop it first: docker stop <id>"; echo "$$other"; exit 1; }

.PHONY: dc-up
dc-up: check_dc_ports ## build and start the hardened Dev Container
	@mkdir -p "$(DC_INBOX_DIR)"
	$(DEVCONTAINER) up --workspace-folder .

.PHONY: dc-stop
dc-stop: check_docker ## stop the running Dev Container
	@cid=$$(docker ps -q --filter "label=devcontainer.local_folder=$(BASEDIR)"); \
	if [ -n "$$cid" ]; then docker stop $$cid; else echo "Dev Container is not running."; fi

.PHONY: dc-rebuild
dc-rebuild: check_dc_ports ## rebuild the image without cache (updates the agent CLIs) and recreate the Dev Container
	@mkdir -p "$(DC_INBOX_DIR)"
	$(DEVCONTAINER) up --workspace-folder . --remove-existing-container --build-no-cache
	# each no-cache rebuild orphans the previous image and its build cache; they filled Docker's disk
	docker image prune -f --filter label=dev.tobked.blog.devcontainer
	docker builder prune -f

.PHONY: dc-clean
dc-clean: check_docker ## remove the Dev Container containers and images of all worktrees (keeps the volumes)
	docker ps -aq --filter label=dev.tobked.blog.devcontainer | xargs -r docker rm -f
	docker images -q --filter label=dev.tobked.blog.devcontainer | sort -u | xargs -r docker rmi -f
	rm -rf .devcontainer/.bin

.PHONY: dc-purge
# exact volume names, so other blog-dc-* volumes (e.g. backups) survive
dc-purge: check_docker ## dc-clean, then delete the blog-dc-* volumes (agent logins, venv, caches)
	@read -r -p "Delete the blog-dc-* volumes? You must log in to Claude and Gemini again. [y/N] " ans; \
	case "$$ans" in y|Y) ;; *) echo "Aborted."; exit 1 ;; esac
	$(MAKE) dc-clean
	docker volume ls -q --filter 'name=^blog-dc-(venv|claude|gemini|cache)$$' | xargs -r docker volume rm

.PHONY: dc-shell
dc-shell: check_docker ## open an interactive shell inside the Dev Container
	$(DEVCONTAINER) exec --workspace-folder . bash

# herdr recognises agents by process name, so docker runs via a symlink named after the agent
define dc_agent
	@mkdir -p .devcontainer/.bin && ln -sf "$$(command -v docker)" .devcontainer/.bin/$(1)
	$(DEVCONTAINER) exec --docker-path $(CURDIR)/.devcontainer/.bin/$(1) --workspace-folder . $(1) --dangerously-skip-permissions
endef

.PHONY: dc-claude
dc-claude: check_docker ## launch Claude Code (YOLO mode) inside the Dev Container
	$(call dc_agent,claude)

.PHONY: dc-agy
dc-agy: check_docker ## launch Antigravity CLI (YOLO mode) inside the Dev Container
	$(call dc_agent,agy)

.PHONY: dc-exec
dc-exec: export DC_CMD := $(value CMD)
dc-exec: check_docker ## run a command inside the Dev Container (e.g. make dc-exec CMD="make publish")
	$(DEVCONTAINER) exec --workspace-folder . bash -c "$$DC_CMD"

.PHONY: dc-statusline
# the container writes the copy: a host write into the working tree can follow a symlink that the container plants
dc-statusline: check_docker ## copy the host Claude Code status line (~/.claude/statusline.sh) into the running Dev Container config
	@cid=$$(docker ps -q --filter "label=devcontainer.local_folder=$(BASEDIR)"); \
	[ -n "$$cid" ] || { echo "Error: the Dev Container is not running. Start it with make dc-up."; exit 1; }; \
	docker exec -i -u vscode -w /workspaces/blog $$cid sh -c 'cat > .devcontainer/claude/statusline.sh' < "$(HOME)/.claude/statusline.sh"

.PHONY: dc-verify
dc-verify: check_docker ## verify security invariants, toolchains, and tests inside the Dev Container
	$(DEVCONTAINER) exec --workspace-folder . bash .devcontainer/verify.sh

.PHONY: ssh_blog_docker
ssh_blog_docker: check_docker ## run the SSH blog in Docker at 127.0.0.1:2222
	docker build -f scripts/ssh_blog/Dockerfile -t ssh-blog .
	docker rm -f ssh-blog 2>/dev/null || true
	docker run -d --name ssh-blog --read-only --cap-drop ALL --security-opt no-new-privileges \
		-p 127.0.0.1:2222:2222 -v ssh-blog-data:/data ssh-blog

.PHONY: ssh_blog_fly
ssh_blog_fly: check_docker ## deploy the SSH blog to Fly.io (see scripts/ssh_blog/README.md)
	img=registry.fly.io/tobked-ssh-blog:$$(date +%Y%m%d%H%M%S) && \
	docker build --platform linux/amd64 -f scripts/ssh_blog/Dockerfile -t $$img . && \
	$(FLY) auth docker && docker push $$img && \
	$(FLY) deploy -c scripts/ssh_blog/fly.toml --image $$img --ha=false
