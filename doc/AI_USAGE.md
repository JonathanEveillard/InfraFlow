# AI Usage

I write the code for InfraFlow myself. AI is a learning and reasoning tool in this project,
not a code generator. There's no AI integrated into my editor. I use a chat assistant when
I want something explained or need to think a problem through.

## How I use it
- **Explanations.** Understanding Proxmox API concepts and quirks, such as UPID-based async
  tasks, inconsistently typed JSON fields, and comma-delimited config strings like
  `net0=virtio,bridge=vmbr0`.
- **Walkthroughs.** Talking through a task before I implement it: what the endpoints do,
  what can go wrong, and what to test.
- **Design discussion.** Weighing trade-offs, such as whether to build a custom Proxmox client
  or use a third-party library.
- **Planning.** Helping turn my decisions into the roadmap in [TASK.md](./tasks/TASK.md).

## What I don't use it for
- Writing code that gets committed without me understanding it line by line.
- Making architecture or security decisions on my behalf.

## Decisions that are mine
- Building a small custom Go client instead of depending on a third-party library, after
  studying the Proxmox VE REST API directly. This keeps scope narrow and the code fully understood.
- The architecture: PocketBase backend, `auth -> routes -> server` layering, and task-driven
  execution for the canvas.
- Scope, priorities and build order.

## How I keep it honest
- Anything AI explains is verified against the
  [Proxmox VE API docs](https://pve.proxmox.com/pve-docs/api-viewer/) and the PocketBase
  `v0.40.6` docs before I rely on it.
- Code is tested (unit tests against mock servers, integration tests against a lab cluster)
  before it touches real infrastructure.
- Security-sensitive parts (token permissions, secret encryption, TLS, API rules) get extra
  manual review.
- I don't commit code I can't explain.

If something here is wrong, the responsibility is mine, not the tool's.
