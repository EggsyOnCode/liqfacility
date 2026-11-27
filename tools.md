# Pinned tools

Go tools are installed with `go install <module>@<exact version>` into `.tools/bin`
(gitignored) by `make tools`. They are not in `go.mod`. Go itself is 1.24.6 (gvm).

| Tool | Module | Version | Notes |
|---|---|---|---|
| golangci-lint | `github.com/golangci/golangci-lint/cmd/golangci-lint` | v1.64.8 | v1 config format (`.golangci.yml`) |
| staticcheck | `honnef.co/go/tools/cmd/staticcheck` | 2025.1.1 (v0.6.1) | |
| gremlins | `github.com/go-gremlins/gremlins/cmd/gremlins` | v0.5.0 | v0.6.0 requires Go 1.25 and cannot be built with the pinned 1.24.6 toolchain |
| abigen | `github.com/ethereum/go-ethereum/cmd/abigen` | v1.15.11 | for the Stage 3 evm bindings |

Go module dependencies (in `go.mod`, from the allowlist in `CLAUDE.md`):

| Module | Version |
|---|---|
| `gopkg.in/yaml.v3` | v3.0.1 |
| `golang.org/x/tools` (go/packages only) | v0.35.0 |

Solidity and Foundry:

| Component | Version | Notes |
|---|---|---|
| Foundry (`forge`, `anvil`, `cast`) | 1.2.3-stable | `~/.foundry/bin` |
| solc | 0.8.19 | `contracts/foundry.toml` `solc_version`; the Makefile sets `FOUNDRY_SOLC` to the local `~/.local/bin/solc` |
| forge-std | v1.9.7 | vendored copy in `contracts/lib/forge-std` (installed with `forge install --no-git`) |
