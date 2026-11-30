# Task 01 — Minimal Proxmox Client

Roadmap for InfraFlow's custom Proxmox client (`src/internal/proxmox`) and its
PocketBase integration. Work top to bottom; each phase builds on the previous one.

← Back to [task index](./TASK.md)

---

## Project context

- **Product:** InfraFlow, a visual control plane for Proxmox. Design, configure and provision infrastructure on an n8n-style canvas.
- **Backend:** Go + PocketBase `v0.40.6` (embedded SQLite, `users` auth collection).
- **Layout:**
  ```
  src/
    cmd/api/            # entrypoint
    internal/auth/      # auth helpers
    internal/routes/    # HTTP routes (/api/auth/*, /api/v1/*)
    internal/server/    # PocketBase app wiring
    internal/proxmox/   # custom Proxmox client
  ```
- **Existing routes:** `/infraflow/api/health`, `/api/auth/login`, `/api/auth/me`, and protected `/api/v1/*`.
- **Proxmox auth:** API tokens only (`Authorization: PVEAPIToken=user@realm!tokenid=secret`).

### Ground rules
- `internal/proxmox` uses only the Go standard library and doesn't import `auth`, `routes` or `server`.
- Async Proxmox operations return a **UPID**; waiting is the caller's job (`WaitTask`).
- Use `FlexInt` / `FlexBool` for numeric or bool fields from the API.
- No credentials or real hostnames in the repo.

### Done means
- Builds, `go vet` clean, tests pass (`httptest.Server`, no real Proxmox needed)
- All network calls take a `context.Context`
- Errors wrapped with context (`fmt.Errorf("proxmox: ...: %w", err)`)

---

## Phase 1 — Core plumbing

- [ ] **1.1 Config + constructor** (`client.go`)
  - `Config{BaseURL, TokenID, TokenSecret, InsecureSkipVerify, CACertPEM, Timeout}`
  - `New(cfg)` validates input, builds TLS config, default timeout 30s
- [ ] **1.2 Request core** (`client.go`)
  - `do(ctx, method, path, params, out)`: query params for GET/DELETE, form body for POST/PUT
  - Unwrap the `{"data": ...}` envelope
- [ ] **1.3 Typed errors** (`errors.go`)
  - `APIError{StatusCode, Message, Fields}`
  - `IsNotFound`, `IsPermissionDenied`, `IsValidation`, `IsLocked`
- [ ] **1.4 Flexible types** (`types.go`)
  - `FlexInt`: `1`, `"1"`, `""`, `null`
  - `FlexBool`: `0/1`, `"0"/"1"`, `true/false`
- [ ] **1.5 Connection test** (`cluster.go`): `GET /version` → `Version(ctx)`

---

## Phase 2 — Discovery (feeds the canvas)

- [ ] **2.1** `GET /cluster/status` → `ClusterStatus(ctx)`: cluster vs standalone, quorum, members
- [ ] **2.2** `GET /cluster/resources?type=` → `ClusterResources(ctx, typ)`
- [ ] **2.3** `GET /nodes`, `GET /nodes/{node}/status` → `Nodes(ctx)`, `NodeStatus(ctx, node)`
- [ ] **2.4** `GET /nodes/{node}/storage`, `GET /nodes/{node}/storage/{storage}/content?content=` → ISOs, templates, images
- [ ] **2.5** `GET /nodes/{node}/network?type=bridge` → `Bridges(ctx, node)`
- [ ] **2.6** `GET /cluster/nextid` → `NextID(ctx)`
  - `nextid` isn't reserved; add a `VMIDAllocator` (mutex + retry on conflict)

---

## Phase 3 — Tasks (canvas execution engine)

- [ ] **3.1** `ParseUPID(s)`: node, pid, starttime, type, id, user
- [ ] **3.2** `GET /nodes/{node}/tasks/{upid}/status` → `TaskStatus(ctx, upid)`
- [ ] **3.3** `GET /nodes/{node}/tasks/{upid}/log?start=&limit=` → `TaskLog(...)` for incremental logs
- [ ] **3.4** `WaitTask(ctx, upid, opts)`: poll interval, timeout, optional `onLog` callback; error if `exitstatus != "OK"`
- [ ] **3.5** `DELETE /nodes/{node}/tasks/{upid}` → `StopTask(ctx, upid)`

---

## Phase 4 — Guest power + state

- [ ] **4.1** `GuestKind` (`QEMU`, `LXC`), one shared implementation
- [ ] **4.2** `GET .../{kind}/{vmid}/status/current` → `GuestStatus(...)`
- [ ] **4.3** `POST .../status/{action}` → `Power(...)` returns UPID
  - Allow only start, stop, shutdown, reboot, suspend, resume

---

## Phase 5 — Config strings

- [ ] **5.1** `ParseConfigString` / `String()` round-trip for values like `virtio=AA:BB,bridge=vmbr0,firewall=1` and `local-lvm:32,ssd=1`
- [ ] **5.2** Typed helpers: `NetDevice`, `Disk`, `IPConfig` with `ToConfig()` / `FromConfig()`

---

## Phase 6 — Provisioning (first end-to-end flow)

- [ ] **6.1** `GET .../config` → `GuestConfig(...)` with `Digest`
- [ ] **6.2** `PUT .../config` (sync), `POST .../config` (async → UPID), optional `digest`
- [ ] **6.3** `POST /nodes/{node}/qemu/{vmid}/clone` → `CloneVM(...)`
- [ ] **6.4** `POST /nodes/{node}/qemu/{vmid}/template`
- [ ] **6.5** `SetCloudInit(...)`: user, password, sshkeys, ipconfig, nameserver
  - `sshkeys` must be URL-encoded *before* form encoding
- [ ] **6.6** `PUT .../resize` → `ResizeDisk(...)`
- [ ] **6.7** `GET /nodes/{node}/qemu/{vmid}/agent/network-get-interfaces` → `GuestIPs(...)`, retry while the agent boots
- [ ] **6.8** `ProvisionFromTemplate(ctx, spec)`: allocate VMID → clone → wait → cloud-init → resize → start → wait → get IPs
  - Integration test (build tag `integration`) against a lab PVE

---

## Phase 7 — Create / destroy

- [ ] **7.1** `POST /nodes/{node}/qemu` → `CreateVM(...)`
- [ ] **7.2** `POST /nodes/{node}/lxc` → `CreateLXC(...)`
- [ ] **7.3** `DELETE .../{kind}/{vmid}?purge=1&destroy-unreferenced-disks=1`; refuse if running unless `force`

---

## Phase 8 — PocketBase integration

- [ ] **8.1** `proxmox_clusters` collection: `name`, `base_url`, `token_id`, `token_secret` (hidden), `insecure_tls`, `ca_cert`, `owner`; owner-only rules
- [ ] **8.2** Encrypt `token_secret` at rest (AES-GCM, key from `INFRAFLOW_SECRET_KEY`)
- [ ] **8.3** Client registry: cached `*Client` per cluster record, invalidated on update/delete
- [ ] **8.4** `POST /api/v1/clusters/{id}/test` → calls `Version`
- [ ] **8.5** `task_runs` collection: `cluster`, `upid`, `node`, `type`, `status`, `exitstatus`, `log`, `canvas_run_id`, `started`, `finished`
- [ ] **8.6** Task tracker worker: polls running UPIDs, updates `task_runs` (frontend subscribes via realtime)
- [ ] **8.7** Routes:
  - `GET /api/v1/clusters/{id}/resources`
  - `POST /api/v1/clusters/{id}/guests/{kind}/{node}/{vmid}/power/{action}`

---

## Phase 9 — Hardening

- [ ] **9.1** Per-node concurrency limit (default 3 tasks)
- [ ] **9.2** Retry idempotent GETs with backoff; never auto-retry POST/PUT/DELETE
- [ ] **9.3** Map `IsLocked` to `ErrGuestBusy` for the canvas
- [ ] **9.4** Debug request logging; never log the auth header

---

## Later
- Snapshots, migration, backups (vzdump)
- Firewall, SDN, pools, HA, ACLs

---

## Proxmox setup (one-time)
1. Create user `infraflow@pve`.
2. Create API token `infraflow@pve!api` with **privilege separation enabled**.
3. Grant roles:
   - `/` → `PVEAuditor`
   - `/vms` → `PVEVMAdmin`
   - `/storage` → `PVEDatastoreUser`
   - `/sdn/zones` → `PVESDNUser` (PVE 8+)

---

## Notes / discovered
<!-- Things found along the way. -->
