# opencode-plugins

A home for OpenCode V2 plugins and tools: ports from other agent CLIs, and
original tools. Each plugin lives in its own repo. This repo is the map: what
exists, where it lives, and the conventions every plugin follows. Design specs
for the ports and sila-prime live under `docs/compose/spec/`; each plugin repo
carries the delivered copy with its report. The machine-readable index is
`plugins.json`. See `AGENTS.md` for how to keep this map current.

## OpenCode

These plugins run on OpenCode. New accounts through my referral link get $5 in
usage credits, and I get $5 too:

https://opencode.ai/go?ref=N9H3ZEP22A

## Models

- [model-switcher](https://github.com/jadmadi/opencode-model-switcher): slash
  commands that switch provider and model mid-session. The command set comes
  from a user JSON file, so anyone can add their own.
- [context-limit](https://github.com/jadmadi/opencode-context-limit): a working
  context budget and a max output-token budget per model. It lowers the model
  limits through a model transform, so compaction fires earlier and a reply
  stays capped. It can only lower a limit.
- [max-mode](https://github.com/jadmadi/opencode-max-mode): a `best_of_n` tool
  that runs 2 to 8 candidate answers in parallel and a judge picks the winner.

## Sessions and memory

- [memory](https://github.com/jadmadi/opencode-memory): project memory,
  checkpoints, and notes, stored per project and injected at the start of a
  session. Registers read, append, and search tools plus three commands.
- [sila-prime](https://github.com/jadmadi/opencode-sila-prime): runs
  `sila prime` on the first prompt and injects the cross-tool briefing, so the
  sila knowledge store primes OpenCode without the CLI. Registers a `/sila`
  command for sila subcommands.
- [task-tool](https://github.com/jadmadi/opencode-task-tool): a tree `task`
  tool (T1, T1.1) so multi-step work survives long turns and compaction.
- [herdr-native-bridge](https://github.com/jadmadi/opencode-herdr-native-bridge):
  bridges `opencode-native` TUI panes to Herdr TUI 0.9.5 over
  `HERDR_SOCKET_PATH`, recovering stripped `HERDR_*` env vars from the parent
  process and releasing on exit.

## Autonomy and workflow

- [goal](https://github.com/jadmadi/opencode-goal): a judged stopping condition
  per session. When a turn ends, a judge model decides if the goal is met, and
  the plugin nudges and continues until it is, or gives up at a cap.
- [workflows](https://github.com/jadmadi/opencode-workflows): deterministic
  multi-agent workflows. Ships deep-research: brief, plan, research, reflect,
  write, and review. Phases write artifacts and a run is resumable.
- [loop](https://github.com/jadmadi/opencode-loop): a prompt on a fixed cadence.
  A tick is skipped while the previous run is still active.
- [compose-next](https://github.com/jadmadi/opencode-compose-next): the
  spec to ship workflow as a skill (grill, spec, workspace, implement, verify,
  review, finalize, finish), with a read-only reviewer subagent.

## Safety

- [skip-permissions](https://github.com/jadmadi/opencode-skip-permissions):
  auto-approve permission prompts for one session. A permission hook upgrades an
  ask to an allow; a deny is final and never reaches the hook.
- [distill](https://github.com/jadmadi/opencode-distill): find repeated
  workflows in session history and propose skills, commands, or subagents.
  Nothing is written until an explicit apply, and nothing is overwritten.

## Analytics

- `data-analytics` (private): a skills-only pack, no plugin. Six analysis
  skills under a `da-` prefix load by intent or `@da-...` mention, such as
  `@da-analyze-data-quality`. They are not slash commands.

## Commands and tools

| Name              | Plugin          | Purpose                                             |
| ----------------- | --------------- | --------------------------------------------------- |
| `/model` | model-switcher | Show the current model, or switch by reference |
| `/free` `/cheap` `/think` `/vision` | model-switcher | Cycle models by cost or capability |
| `/long` `/newest` `/muse` `/glm` `/nvid` | model-switcher | Cycle models by window, age, or family |
| `/context-limit`  | context-limit   | Show or set a working context budget                |
| `/output-limit`   | context-limit   | Show or set a max output-token budget               |
| `/max`            | max-mode        | Set the default best-of-N count                     |
| `best_of_n`       | max-mode        | Run candidates and return the judged winner         |
| `/remember` `/memory` `/checkpoint` | memory | Write or read the memory files           |
| `memory_read` `memory_append` `memory_search` | memory | Tool access to memory     |
| `/sila`           | sila-prime      | Run a sila subcommand (default: prime)              |
| `task`            | task-tool       | Add, update, list, or clear tree tasks              |
| `/goal`           | goal            | Set, show, or clear the stopping condition          |
| `/workflow`       | workflows       | Run a workflow, or list them                        |
| `/loop`           | loop            | Register, list, or stop a recurring prompt          |
| `/compose-next`   | compose-next    | Start the spec to ship workflow                     |
| `/skip-permissions` | skip-permissions | Toggle auto-approve for this session             |
| `/distill`        | distill         | Propose, list, or apply reusable artifacts          |

## Limits and overrides

- Goal, max mode, distill, and memory call `ctx.experimental.generate.text`,
  the transient generation API (`ctx.generate.text` is deprecated). It can
  fail on OpenCode Go with `Request is missing x-opencode-session`. Point them
  at a working model with `GOAL_MODEL`, `MAX_MODE_MODEL`, and `DISTILL_MODEL`;
  memory falls back to a local checkpoint summary.
- The workflow runner uses child sessions and inherits the invoking session's
  model, so it needs no override.
- One loop per session, because the turn-end event names the session, not the
  run.
- `skip-permissions` never overrides a deny. `context-limit` never raises a
  limit. `distill` writes only on an explicit apply and never overwrites.
- `sila-prime` calls the `sila` CLI. `SILA_BIN` points at the binary,
  `SILA_PRIME=off` disables the first-prompt briefing, and `SILA_PRIME_BUDGET`
  caps it. The session is marked after one attempt, so `/sila` refreshes on
  demand.
- `herdr-native-bridge` requires Linux `/proc/<ppid>/environ` and `tail --pid`
  for `herdr` TUI 0.9.5 (`herdr-app` reads OSC 7501 directly). Classic `opencode`
  is left to `herdr-opencode`. Set `HERDR_AGENT` to override the sidebar label.
  Configure it by symlink discovery or under `plugins` in `cli.json`;
  `tui.jsonc` is legacy and ignored once `cli.json` exists.
- sila's MCP server is configured in `~/.config/opencode/opencode.json` under
  `mcp.servers.sila`, with a permission block that allows seven tools
  (`prime_context`, `search_knowledge`, `search_messages`, `omni_search`,
  `get_latest_handoff`, `save_handoff`, `save_memo`) and denies the rest, so 41
  tools do not load into every prompt.

## Conventions

- One repo per plugin, AGPL-3.0-only (MIT for `herdr-native-bridge`), with
  README, AGENTS.md, CONTRIBUTING.md, LICENSE, and a NOTICE when content is
  adapted from another project.
- Server plugins import `Plugin` from `@opencode/plugin` and export
  `Plugin.define({ id, setup })`. The host provides the module; keep server
  package dependencies at zero and use Bun globals. TUI plugins published as
  packages may pin compatible `@opencode/plugin`, OpenTUI, and Solid versions
  (`opencode-sila` does).
- Tests with `bun test`, plus a `*.tear.ts` Tear model test per executable
  plugin, run with `aube run test:tear`.
- Built through the compose-next workflow: spec, workspace, implement, verify,
  review with the `reviewer` subagent, finalize, then a pull request.
- Adding, renaming, or changing a plugin means updating this map. The checklist
  is in `AGENTS.md`.
- Version in `package.json` plus an exported `VERSION` constant, kept equal by
  a test. Releases use CalVer `YYYY.MM.MICRO` and are tagged `v<version>` on
  main after merge, with a GitHub release. See `AGENTS.md`.
- Runtime API baseline in `runtime-baseline.json`, checked by
  `go run script/check-runtime-api.go` from the repo root. Run it before
  changing any plugin's `ctx` usage.
- Catalog in `plugins.json`, checked by `go run script/check-catalog/main.go`
  from the repo root. Run it after any change to the catalog.

## Sources and license

Some plugins here are ports; each names its source and keeps the license notice
in its `NOTICE` file. The first program ported from MiMoCode
(https://github.com/XiaomiMiMo/MiMo-Code), MIT, Copyright (c) 2026 MiMo Code,
Xiaomi Corporation. MiMoCode also ships a `USE_RESTRICTIONS.md` and a trademark
policy. Check those before copying content. This note is a flag, not legal
advice.
