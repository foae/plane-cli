# Authoritative development tool pins; runtime dependencies belong in go.mod.
# Keep assignments literal: scripts/install-tools.sh parses data, never sources it.
GO_VERSION := 1.27.5
GOLANGCI_LINT_VERSION := 2.16.0
GOVULNCHECK_VERSION := v1.11.0

# Reviewed upstream release checksum data:
# https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-checksums.txt
GOLANGCI_LINT_SHA256_linux_amd64 := 9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758
GOLANGCI_LINT_SHA256_linux_arm64 := 528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066
GOLANGCI_LINT_SHA256_darwin_amd64 := 7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073
GOLANGCI_LINT_SHA256_darwin_arm64 := 8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf
