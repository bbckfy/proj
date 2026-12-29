# List available commands.
default:
    @just --list

# Build ./bin/proj.
build:
    go build -o bin/proj ./cmd/proj

# Build and install proj onto PATH (GOPATH/bin).
install: build
    go install ./cmd/proj

# Run the test suite.
test:
    go test ./...

# Install proj onto PATH and link the skill into ~/.agents/skills and ~/.claude/skills.
link:
    go install ./cmd/proj
    mkdir -p ~/.agents/skills ~/.claude/skills
    ln -sfn "{{justfile_directory()}}/skills/proj" ~/.agents/skills/proj
    ln -sfn "{{justfile_directory()}}/skills/proj" ~/.claude/skills/proj
    @echo "installed $(go env GOPATH)/bin/proj; linked ~/.agents/skills/proj, ~/.claude/skills/proj"

# Format check, vet, and race tests (what CI runs).
check:
    test -z "$(gofmt -l .)" || (gofmt -l . && false)
    go vet ./...
    go test -race ./...

# Enable the repo's git hooks (conventional commit message check).
hooks:
    git config core.hooksPath .githooks
