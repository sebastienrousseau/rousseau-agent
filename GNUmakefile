# SPDX-FileCopyrightText: 2026 Sebastien Rousseau
# SPDX-License-Identifier: Apache-2.0 OR MIT
#
# Unix FHS install contract (REPO-STANDARD.md C3). GNU make reads this
# file first; developer tasks come from Makefile.
#
#   make install                      to /usr/local
#   make PREFIX=$HOME/.local install  per user
#   make DESTDIR=/tmp/stage install   staged, for packagers

include Makefile

PREFIX  ?= /usr/local
DESTDIR ?=
BINDIR  := $(DESTDIR)$(PREFIX)/bin
MANDIR  := $(DESTDIR)$(PREFIX)/share/man/man1
BASHDIR := $(DESTDIR)$(PREFIX)/share/bash-completion/completions
ZSHDIR  := $(DESTDIR)$(PREFIX)/share/zsh/site-functions
FISHDIR := $(DESTDIR)$(PREFIX)/share/fish/vendor_completions.d

.PHONY: all install uninstall

all: build

install: build ## Install rousseau, generated manpage and completions under DESTDIR/PREFIX
	@install -d "$(BINDIR)" "$(BASHDIR)" "$(ZSHDIR)" "$(FISHDIR)" "$(MANDIR)"
	@install -m 0755 "$(BIN)" "$(BINDIR)/rousseau"
	@"$(BIN)" completion bash > "$(BASHDIR)/rousseau"
	@"$(BIN)" completion zsh  > "$(ZSHDIR)/_rousseau"
	@"$(BIN)" completion fish > "$(FISHDIR)/rousseau.fish"
	@bash scripts/gen-manpages.sh "$(BIN)" "$(MANDIR)"

uninstall: ## Remove installed binary, manpage and completions under DESTDIR/PREFIX
	@rm -f "$(BINDIR)/rousseau" \
		"$(BASHDIR)/rousseau" \
		"$(ZSHDIR)/_rousseau" \
		"$(FISHDIR)/rousseau.fish" \
		"$(MANDIR)/rousseau.1"
