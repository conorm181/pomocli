# pomocli

A terminal Pomodoro timer with animated rockets.

```
╭────────────────────────────────────────╮
│           P O M O D O R O              │
│              session 1                 │
│                                        │
│     ████  █████        ███   ███       │
│         █ █       ●   █   █ █   █      │
│      ███  ████        █   █ █   █      │
│     █         █   ●   █   █ █   █      │
│     █████ ████         ███   ███       │
│                                        │
│     ██████████████████████             │
│                                        │
│              ▶  FOCUS                 │
│    space: pause/resume  •  q: quit     │
╰────────────────────────────────────────╯
```

## Usage

```bash
pomocli              # 25-minute session (default)
pomocli 45           # custom duration
pomocli -s           # simple mode — no rockets
pomocli -s 15        # both flags, any order
```

## How it works

- Work session ends → 5-minute break starts automatically
- Sessions ≥ 60 minutes → 15-minute break instead
- Break ends → next work session starts automatically
- Session counter increments each cycle

## Controls

| Key | Action |
|-----|--------|
| `space` / `p` | Pause / resume |
| `enter` | Skip break (during break only) |
| `q` / `ctrl+c` | Quit |

## Agenda

Place an `agenda.txt` file in the directory where you run `pomocli`. Lines starting with `- ` are displayed as a bulleted list below the timer.

```
- Review pull requests
- Write tests for auth module
- Update deployment docs
```

## Build

Requires [Go](https://go.dev) and a Windows terminal.

```bash
go build -o pomocli.exe .
```
