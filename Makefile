PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin

# Install the script onto your PATH
install:
	install -d $(BINDIR)
	install -m 0755 wfar $(BINDIR)/wfar

# Remove the installed script
uninstall:
	rm -f $(BINDIR)/wfar

# Run the tests (requires python3, for a fake ntfy server)
test:
	sh test/run.sh

# Check syntax and lint (requires shellcheck)
lint:
	sh -n wfar test/run.sh
	shellcheck wfar test/run.sh

.PHONY: install uninstall test lint
