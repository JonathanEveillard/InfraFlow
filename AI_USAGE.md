> [!NOTE]
> **AI usage in this project**
>
> I use AI as an engineering assistant, not as a replacement for understanding the system.
> This file shows how: the AI helps with planning and implementation, and I own
> the decisions, the review and the result.
>
> **What I did**
> - Studied the Proxmox VE REST API directly and chose to build a small custom Go client
>   instead of depending on a third-party library, to keep scope narrow and the code fully understood.
> - Designed the architecture (PocketBase backend, `auth -> routes -> server` layering,
>   task-driven execution for the canvas).
> - Defined the scope, phases and acceptance criteria in this file.
>
> **What AI helped with**
> - Drafting this task breakdown and scaffolding code from it.
> - Surfacing Proxmox API quirks (UPID tasks, loose JSON types, config string formats)
>   to research and verify.
>
> **How AI output is controlled**
> - Work happens **one task at a time** under the rules in Section 0. No out-of-scope changes,
>   no new dependencies, no architecture changes without my approval.
> - Every task has acceptance criteria and must pass build, vet and tests before it's checked off.
> - Endpoints, parameters and permissions are verified against the
>   [Proxmox VE API docs](https://pve.proxmox.com/pve-docs/api-viewer/) and the PocketBase
>   `v0.40.6` docs, not taken on trust.
> - All code is reviewed, tested and understood by me before it's committed. Security-sensitive
>   parts (token permissions, secret encryption, TLS, API rules) get extra manual review.
> - Anything that creates, modifies or deletes infrastructure is tested against a lab cluster first.
>
> If something here is wrong, the responsibility is mine, not the tool's.

---
