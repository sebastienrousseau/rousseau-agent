# syntax=docker/dockerfile:1.7
#
# Multi-stage build for the rousseau-agent WhatsApp daemon.
#
#  builder    Go toolchain, compiles a static rousseau binary.
#  runtime    node:alpine base (needed for the claude CLI), non-root
#             rousseau user, static Go binary + npm-installed claude.
#
# The final image ships bash + the tooling Claude Code's Bash tool
# typically invokes (git, openssh-client, curl, jq, ripgrep, less).
# Kept intentionally minimal — enough to let the agent operate on the
# mounted /workspace, no build toolchains beyond that.

########################  BUILDER  ########################
# Base images are pinned by digest: a re-pushed tag cannot change what
# we build on. To update, pull the new tag and bump the digest
# Pin the multi-arch INDEX digest, not a per-platform manifest: the
# arm64 release build runs natively on an arm64 runner, and an amd64
# manifest digest there resolves to an image it cannot execute. Get it
# from the registry's Docker-Content-Digest header for the tag, or
# `podman manifest inspect <image>@<digest>` must list several
# platforms. The same digest is pinned in Dockerfile.distroless and
# Dockerfile.lite; keep the three in step.
# golang:1.26.12-alpine3.24 (index) as of 2026-12-04
FROM golang:1.26.12-alpine3.24@sha256:331a6c8bb44067c328e5bf9b1dece056b1583432ece8f14fd160166c12fc98ef AS builder

WORKDIR /src

# Cache modules independently of source.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

# Static binary. CGO_ENABLED=0 makes modernc/sqlite the sqlite driver
# and avoids libc coupling to the runtime image.
ARG VERSION=container
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux \
    go build \
        -trimpath \
        -ldflags="-s -w \
          -X 'github.com/sebastienrousseau/rousseau-agent/internal/cli.version=${VERSION}' \
          -X 'github.com/sebastienrousseau/rousseau-agent/internal/cli.commit=${COMMIT}' \
          -X 'github.com/sebastienrousseau/rousseau-agent/internal/cli.buildDate=${BUILD_DATE}'" \
        -o /out/rousseau ./cmd/rousseau

########################  RUNTIME  ########################
# node:22-alpine (22.23.5) as of 2026-11-12
FROM node:22-alpine@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400 AS runtime

# Runtime shell + tools that Claude Code's Bash tool commonly invokes.
# bash is the shell contract the CLI expects; git + openssh-client
# cover source ops (including the SSH-based flows the mounted
# workspace uses); curl / jq / ripgrep / less are the usual
# JSON / HTTP / search / pager set for agent workflows.
#
# build-base + pkgconf + linux-headers + *-dev packages give us the
# compilers and headers needed to build native extensions (pip wheels,
# cargo builds, cgo, node-gyp). Python comes from mise (python@3.12
# below), not apk. Every other language runtime (Go, Rust, Node
# versions, Ruby, PHP, Lua, …) is installed on-demand via mise per
# repo, keyed off a `.mise.toml` / `.tool-versions` file.
# `apk upgrade` first: the base image carries whatever CVEs Alpine had
# on its publication date, and this image is scanned on every build.
#
# fish was removed. bash is the shell contract Claude Code's Bash tool
# expects, so a second interactive shell added attack surface and a
# High-severity finding while serving nothing the daemon does.
#
# python3, py3-pip, pipx and sqlite-dev were removed for the same
# reason: Alpine's python3 and sqlite packages carried High findings
# with no fixed release, and nothing here needs them. The daemon's
# SQLite is modernc.org/sqlite compiled into the static binary, and
# the agent's Python is the mise-managed python@3.12, which has its
# own pip. That interpreter is now built without the sqlite3 module.
#
# No gnupg: Alpine's gpg links libsqlite3, whose 3.24 build carried
# High findings with no fixed release, and nothing here needs gpg. The
# baked git config signs and verifies with SSH (gpg.format=ssh), so
# `git commit -S` and merge.verifySignatures work without it.
#
# APK_REFRESH changes once a day (CI passes the UTC date). Referencing
# it in this RUN makes BuildKit re-run the upgrade instead of serving
# the layer from the build cache, which otherwise froze the base
# packages, and their CVE fixes, until an earlier layer changed.
ARG APK_REFRESH=unset
RUN echo "apk refresh: ${APK_REFRESH}" \
 && apk upgrade --no-cache \
 && apk add --no-cache \
      bash \
      git \
      openssh-client \
      curl \
      jq \
      ripgrep \
      less \
      ca-certificates \
      build-base \
      pkgconf \
      linux-headers \
      openssl-dev \
      zlib-dev \
      libffi-dev \
      libpq-dev \
      libxml2-dev \
      libxslt-dev \
      bzip2-dev \
      ncurses-dev \
      readline-dev \
 && ! apk info -e sqlite-libs \
 && rm -rf /var/cache/apk/*

# NOTE: Go and Rust are installed via mise later (see `mise use -g` step).
# Do NOT `apk add go rust cargo` here — that installs system-wide Rust
# in /usr/bin which rustup then refuses to overwrite ("cannot install
# while Rust is installed"), so mise's `rust@latest` fails and leaves
# the container with musl-linked Alpine Rust that has surprising
# compat issues for most crates. Owning language toolchains through
# mise keeps the versions consistent with what a developer would get
# via `mise install` on the host.

# Global npm additions the agent's flow relies on. pnpm covers repos
# with pnpm-lock.yaml; yarn already ships with the node base image.
# npm itself is upgraded first: the copy bundled with the node base
# image carries vulnerable dependencies (brace-expansion, pacote,
# sigstore, ip-address, picomatch) that fail the image's CVE gate.
# Both tarballs are fetched from registry.npmjs.org and verified against
# recorded SHA-256 sums instead of running unpinned `npm install -g`.
ARG NPM_VERSION=12.2.3
ARG NPM_SHA256=fa0711dd513fa1386bbad3962a292cb813461cb57dedf07d6eb7efe76dffe897
ARG PNPM_VERSION=12.15.0
ARG PNPM_SHA256=f5173f6127cc505cdb36ec17719fe54a8511c6fd8560c7ceb4bf7c73e3b4458b
RUN set -eu; \
    root="$(npm root -g)"; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/npm.tgz" \
      "https://registry.npmjs.org/npm/-/npm-${NPM_VERSION}.tgz"; \
    echo "${NPM_SHA256}  $tmp/npm.tgz" | sha256sum -c -; \
    rm -rf "$root/npm"; mkdir -p "$root/npm"; \
    tar -xzf "$tmp/npm.tgz" -C "$root/npm" --strip-components=1; \
    chmod 0755 "$root/npm/bin/npm-cli.js" "$root/npm/bin/npx-cli.js"; \
    ln -sfn ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm; \
    ln -sfn ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx; \
    curl -fsSL -o "$tmp/pnpm.tgz" \
      "https://registry.npmjs.org/pnpm/-/pnpm-${PNPM_VERSION}.tgz"; \
    echo "${PNPM_SHA256}  $tmp/pnpm.tgz" | sha256sum -c -; \
    rm -rf "$root/pnpm"; mkdir -p "$root/pnpm"; \
    tar -xzf "$tmp/pnpm.tgz" -C "$root/pnpm" --strip-components=1; \
    for b in pnpm pn pnpx pnx; do \
      chmod 0755 "$root/pnpm/$b"; \
      ln -sfn "../lib/node_modules/pnpm/$b" "/usr/local/bin/$b"; \
    done; \
    rm -rf "$tmp"; \
    npm --version; pnpm --version
# npm 12.2.3 and pnpm 12.15.0 each bundle tar 7.5.22. Both ask for a
# range that accepts 7.5.24 (npm ^7.5.22, pnpm's bundled node-gyp
# ^7.5.4), the patch release fixing
# GHSA-ph3c-p786-j4rp, and both bundle the dependency versions 7.5.24
# needs, so it replaces each bundled copy in place, from the registry
# tarball checked against the SHA-256 recorded here. The advisories
# fixed only in tar 8.x are in .grype.yaml. Drop this step once both
# managers bundle tar >= 7.5.24 (pnpm 12.26.0 does).
ARG BUNDLED_TAR_VERSION=7.5.24
ARG BUNDLED_TAR_SHA256=c6720e7bb10839d1bc01261741b12ec0e5f46d16f15f5e5691ce6bae561d85f6
RUN set -eu; \
    root="$(npm root -g)"; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/tar.tgz" \
      "https://registry.npmjs.org/tar/-/tar-${BUNDLED_TAR_VERSION}.tgz"; \
    echo "${BUNDLED_TAR_SHA256}  $tmp/tar.tgz" | sha256sum -c -; \
    for dest in "$root/npm/node_modules/tar" "$root/pnpm/dist/node_modules/tar"; do \
      test -f "$dest/package.json"; \
      rm -rf "$dest"; mkdir -p "$dest"; \
      tar -xzf "$tmp/tar.tgz" -C "$dest" --strip-components=1; \
      grep -q "\"version\": \"${BUNDLED_TAR_VERSION}\"" "$dest/package.json"; \
    done; \
    rm -rf "$tmp"; \
    npm --version; pnpm --version; \
    npm pack --dry-run --json npm@${NPM_VERSION} >/dev/null

# gh (GitHub CLI) is a pinned release archive checked against SHA-256
# sums recorded here. Alpine's package lags upstream and was built with
# Go modules (x/crypto, x/net, grpc, go-git) that have published
# high-severity fixes. Bump GH_VERSION together with both of its sums
# (from the release's checksums file, cross-checked against the
# downloaded archive).
#
# chezmoi is deliberately absent: this image carries no dotfiles (see
# "Shell and git defaults" below). The pinned dotfiles live only in the
# agent-builder dev image (docker/Dockerfile.builder).
ARG GH_VERSION=2.102.0
ARG GH_SHA256_AMD64=bb766f710eef8ede859c18578c72c327597cd4c8a85b06001b1f3843c6019386
ARG GH_SHA256_ARM64=7862c86c72f43df3a2d93ddde6f473285b4e2af61b494849846827e513ef6484
RUN set -eu; \
    case "$(uname -m)" in \
      x86_64)  arch=amd64; ghs="$GH_SHA256_AMD64" ;; \
      aarch64) arch=arm64; ghs="$GH_SHA256_ARM64" ;; \
      *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; \
    esac; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/gh.tgz" \
      "https://github.com/cli/cli/releases/download/v${GH_VERSION}/gh_${GH_VERSION}_linux_${arch}.tar.gz"; \
    echo "${ghs}  $tmp/gh.tgz" | sha256sum -c -; \
    tar -xzf "$tmp/gh.tgz" -C "$tmp" "gh_${GH_VERSION}_linux_${arch}/bin/gh"; \
    install -m 0755 "$tmp/gh_${GH_VERSION}_linux_${arch}/bin/gh" /usr/local/bin/gh; \
    rm -rf "$tmp"; \
    gh --version

# mise (version manager) is a pinned release binary checked against a
# SHA-256 recorded here, not `curl https://mise.run | sh`. Alpine's
# package is too old to resolve the global python@3.12 below
# correctly. Bump MISE_VERSION with both sums (from the
# release's SHASUMS256.txt, cross-checked against the downloaded file).
# Runtimes installed via `mise install <lang>@<ver>` end up under
# /home/rousseau/.local/share/mise/, which is a bind-mounted volume
# in the Quadlet unit so cached toolchains survive image rebuilds.
ARG MISE_VERSION=2026.9.18
ARG MISE_SHA256_X64=2fd6b7eb9889f13e07dc3fdb6271c05815b81e03da86ff9f875de0b5c473afb8
ARG MISE_SHA256_ARM64=c415e01150d53746334e38d96d284f4c86953644b83d648855568f8fb9cc1e0a
RUN set -eu; \
    case "$(uname -m)" in \
      x86_64)  arch=x64;   sum="$MISE_SHA256_X64" ;; \
      aarch64) arch=arm64; sum="$MISE_SHA256_ARM64" ;; \
      *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; \
    esac; \
    curl -fsSL -o /usr/local/bin/mise \
      "https://github.com/jdx/mise/releases/download/v${MISE_VERSION}/mise-v${MISE_VERSION}-linux-${arch}-musl"; \
    echo "${sum}  /usr/local/bin/mise" | sha256sum -c -; \
    chmod 0755 /usr/local/bin/mise; \
    mise --version

# Install the claude CLI, pinned to the version the policy bridge
# (PreToolUse hook via --settings) was verified against. Bump only
# after re-checking that a denied tool call is blocked.
# Fetched directly from the platform musl tarball on registry.npmjs.org
# and verified against its recorded SHA-256 sum, avoiding both unpinned
# `npm install -g` and postinstall script execution.
ARG CLAUDE_VERSION=2.1.285
ARG CLAUDE_SHA256_X64=7cabccb1f5bb95092fc1ef335292076a077318ae9b4a89f66740e8909ad73f27
ARG CLAUDE_SHA256_ARM64=5c0017d0e0b9518417dfbf419d04d20c7637ee885600a63ea041e0ff57e4b0eb
RUN set -eu; \
    case "$(uname -m)" in \
      x86_64)  arch=x64;   sum="$CLAUDE_SHA256_X64" ;; \
      aarch64) arch=arm64; sum="$CLAUDE_SHA256_ARM64" ;; \
      *) echo "unsupported arch $(uname -m)" >&2; exit 1 ;; \
    esac; \
    tmp=$(mktemp -d); \
    curl -fsSL -o "$tmp/claude.tgz" \
      "https://registry.npmjs.org/@anthropic-ai/claude-code-linux-${arch}-musl/-/claude-code-linux-${arch}-musl-${CLAUDE_VERSION}.tgz"; \
    echo "${sum}  $tmp/claude.tgz" | sha256sum -c -; \
    tar -xzf "$tmp/claude.tgz" -C "$tmp" package/claude; \
    install -m 0755 "$tmp/package/claude" /usr/local/bin/claude; \
    rm -rf "$tmp"; \
    node --version && claude --version

# Non-root user. UID/GID 1000 lines up with the typical single-user
# host so bind-mounts inherit ownership without extra chowning in
# rootless podman. The node:alpine base already ships a user at UID
# 1000; drop it first, then create rousseau at the same id.
RUN deluser --remove-home node 2>/dev/null || true \
 && delgroup node        2>/dev/null || true \
 && addgroup -g 1000 rousseau \
 && adduser  -u 1000 -G rousseau -h /home/rousseau -s /bin/bash -D rousseau

# Copy the static Go binary from the builder.
COPY --from=builder /out/rousseau /usr/local/bin/rousseau

# Bind-mount targets: state (RW) and claude auth (RW so the CLI can
# refresh cached tokens). Workspace mounts under /workspace.
RUN mkdir -p /home/rousseau/.local/share/rousseau \
              /home/rousseau/.claude \
              /workspace \
 && chown -R rousseau:rousseau /home/rousseau /workspace
# ~/.ssh / ~/.gnupg symlinks are created in the final RUN step, after
# every layer that writes under $HOME.

# Shell and git defaults. These replace what the maintainer's dotfiles
# used to provide here (H-4): the image no longer runs `chezmoi init
# --apply` against a mutable branch of a second repository, so nothing
# outside this repo's review and signing can change what lands in a
# release image. bash is the login shell (adduser -s above); the git
# defaults are a plain, reviewed file:
#   gpg.format=ssh, user.signingkey=~/.ssh/id_ed25519,
#   commit.gpgsign=true, tag.gpgSign=true, merge.verifySignatures=true,
#   fetch/transfer/receive.fsckObjects=true, init.defaultBranch=main.
# No identity is set (see "Git identity" in docker/README.md).
COPY --chown=rousseau:rousseau --chmod=0644 docker/rootfs/home/rousseau/.gitconfig /home/rousseau/.gitconfig

# Ship the curated skills bundle at /etc/rousseau/skills/ — the
# skills loader treats this as a system-wide fallback when the user
# hasn't dropped their own skills into ~/.local/share/rousseau/skills/.
# Kept RO (root-owned, 0644) so the daemon can read but not overwrite.
COPY skills/*.md /etc/rousseau/skills/
RUN chmod 0644 /etc/rousseau/skills/*.md

USER rousseau
WORKDIR /workspace
ENV HOME=/home/rousseau
# mise shims come first so the tool-managed language versions win over
# any system-installed defaults.
ENV PATH=/home/rousseau/.local/share/mise/shims:/usr/local/bin:/usr/bin:/bin

# Pre-warm mise with the toolchains the workspace uses most. Any
# per-repo `.mise.toml` can still override these on a folder basis.
#
# MISE_YES (accept license prompts, e.g. rust) applies to this build
# step only. Neither it nor MISE_TRUSTED_CONFIG_PATHS is set at
# runtime: either would auto-trust any repo's .mise.toml, and a
# trusted mise config can run arbitrary commands (hooks, tasks, env
# templates). Trust a repo explicitly with `mise trust <path>`, or set
# MISE_TRUSTED_CONFIG_PATHS in the Quadlet for paths you control.
# Node is already provided by the base image (node:22-alpine) — no
# need to have mise compile it from source (Alpine musl has no
# precompiled node@22 for mise, so `mise install node@22` would
# invoke a full V8 C++ compile that takes 30+ minutes). Per-repo
# `.mise.toml` can still ask mise for a different node if needed;
# it'll fetch on first use in the container's writable layer.
#
# Exact versions, and no `|| true` on the install (L-28): the old
# `mise use … || true && … || true` chain could never fail, so a broken
# toolchain install still produced a "successful" image, and
# `rust@latest` changed under every rebuild. Only the /tmp cleanup
# tolerates failure (an unmatched glob).
ARG MISE_PYTHON=3.12.16
ARG MISE_GO=1.26.12
ARG MISE_RUST=1.99.0
RUN MISE_YES=1 mise use -g python@${MISE_PYTHON} go@${MISE_GO} rust@${MISE_RUST} \
 && mise ls \
 && { rm -rf /tmp/* /tmp/.[!.]* 2>/dev/null || true; }
# Clean /tmp so the runtime Tmpfs size=64m overlay doesn't fail with
# ENOSPC on container create. mise/python dumped build logs and
# compile caches here (~500 MB).

# No dotfiles are applied to this image (H-4). It used to run
# `chezmoi init --apply --branch main sebastienrousseau`: whatever was
# on that branch at build time ran inside every signed release image,
# and a failure was swallowed. The defaults it provided now come from
# docker/rootfs (COPY above).
#
# No git identity is baked in: this image is published, and a baked-in
# name/email would make every deployment commit as the maintainer.
# Operators set theirs at runtime (git's GIT_CONFIG_COUNT/KEY/VALUE env
# vars; see docker/README.md "Git identity"). Until then git refuses to
# commit rather than committing as a placeholder.

# Final cleanup — same reason as the earlier /tmp wipe: keep the image
# lean and avoid tripping the runtime tmpfs size limit at container
# create.
RUN rm -rf /tmp/* /tmp/.[!.]* 2>/dev/null || true

# Point ~/.ssh and ~/.gnupg at the state-volume subtree the copy
# script populates on the host. Runs last so no earlier layer can
# replace the symlink with a real directory.
#
# The state volume is bind-mounted at container start, so whatever is
# baked into the image at ~/.local/share/rousseau/keys/ssh/ gets hidden
# by the host's copy anyway. The operator's real ssh config comes
# from the host via the copy script (see host-keys.list.example).
RUN rm -rf /home/rousseau/.ssh /home/rousseau/.gnupg \
 && ln -sfn /home/rousseau/.local/share/rousseau/keys/ssh   /home/rousseau/.ssh \
 && ln -sfn /home/rousseau/.local/share/rousseau/keys/gnupg /home/rousseau/.gnupg

# rousseau has no HTTP surface by default — no ports to expose. The
# health check reads the heartbeat the whatsapp daemon writes every
# 15s and fails when it is stale or reports the bridge disconnected,
# so an orchestrator sees a dead bridge, not just a live process.
# Override HEALTH_TRANSPORT at build time when CMD runs another bridge.
#
# The image ships without a hardcoded allowlist. Supply your JID via
# the ROUSSEAU_WHATSAPP_ALLOW env var, e.g.
#   docker run -e ROUSSEAU_WHATSAPP_ALLOW=15551234567@s.whatsapp.net rousseau
# or explicitly with `--allow` at container invocation.
ARG HEALTH_TRANSPORT=whatsapp
ENV ROUSSEAU_HEALTH_TRANSPORT=${HEALTH_TRANSPORT}
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --retries=3 \
  CMD ["/bin/sh", "-c", "exec /usr/local/bin/rousseau health \"$ROUSSEAU_HEALTH_TRANSPORT\""]
ENTRYPOINT ["/usr/local/bin/rousseau"]
CMD ["whatsapp"]
