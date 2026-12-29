# proj

Go CLI that groups repos into projects. `internal/project` reads and edits project files, `internal/view` builds the project folders, and `cmd/proj` is the CLI.

## Build and check

- `just check` runs gofmt, vet, and the race tests. Run it before claiming a change works.
- Commit messages are conventional commits (`type(scope): description`); `just hooks` enables the local check.
- A command or JSON change also needs `README.md` and `skills/proj/SKILL.md`.

## Invariants

- Only remove links recorded in the state file that still point where they did. Never replace a file or a foreign link.
- Check every project before changing anything; one unreadable project file stops a sync.
- Edits to project files keep the user's comments.
- Outside its marked block, `AGENTS.md` in a project folder belongs to the user.
- Tests use generic names (`demo`, `demo-app`) and a temporary home.
