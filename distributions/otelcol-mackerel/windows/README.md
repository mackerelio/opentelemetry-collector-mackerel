# Windows packaging for otelcol-mackerel

This directory builds the Windows x64 artifacts for the Mackerel OpenTelemetry
Collector:

- `otelcol-mackerel.exe` — the collector binary
- `otelcol-mackerel_<version>_windows_amd64.zip` — the standalone binary, named
  to match the Linux/Darwin archives produced by GoReleaser
- `otelcol-mackerel-x64-<version>.msi` — an MSI installer that registers the
  collector as an auto-start Windows service and prompts for the Mackerel API key

## How the Windows service works

The `otelcol-mackerel` binary already speaks the Windows Service Control Manager
(SCM) protocol on its own. The OCB-generated `_build/main_windows.go` calls
`svc.Run("", otelcol.NewSvcHandler(params))`: when the process is launched by the
SCM it runs as a service, and when launched from a console it falls back to
running interactively. **No wrapper executable is needed** — the installer
registers `otelcol-mackerel.exe` directly as the service.

The service is registered to run:

```bat
otelcol-mackerel.exe --config "mackerel:default"
```

`mackerel:default` is the bundled zero-config provider. Its generated config
depends on the `MACKEREL_APIKEY` environment variable, which the installer
delivers to the service process through the per-service environment value:

```
HKLM\SYSTEM\CurrentControlSet\Services\otelcol-mackerel\Environment
  (REG_MULTI_SZ)  MACKEREL_APIKEY=<your key>
```

The SCM reads this value and injects it into the service process each time the
service starts. The API key is also persisted to
`HKLM\SOFTWARE\Mackerel\otelcol-mackerel\ApiKey` so that reinstalls and upgrades
can pre-fill the key without asking again.

## Files

| File | Purpose |
|------|---------|
| `otelcol-mackerel.wxs` | WiX v5 installer source (service install + API key dialog) |
| `build.bat` | Builds the binary, the standalone zip, and the MSI |
| `banner.bmp` | Installer banner (493x58) with the Mackerel logo |
| `mackerel.ico` | Product icon (Add/Remove Programs, installer) |

## Build tooling

This uses the WiX Toolset **v5** via the cross-platform `wix` .NET CLI — **not**
the archived WiX v3 (`candle.exe` / `light.exe`). Install it once with:

```bat
dotnet tool install --global wix --version 5.0.2
```

(If another `wix` version is already installed globally, switch with
`dotnet tool update --global wix --version 5.0.2`.)

`build.bat` adds the matching `WixToolset.UI.wixext/5.0.2` extension
automatically. No `WIX` environment variable is required.

## Building locally

On a Windows machine with **Go** and the **`wix` CLI** (v5.0.2) on `PATH`:

```bat
cd distributions\otelcol-mackerel\windows
build.bat 0.18.1
```

This runs `go generate` (OCB), builds the x64 binary natively, packages the
standalone zip, and produces `build\otelcol-mackerel-x64-0.18.1.msi`.

> The binary is built **natively on Windows** rather than cross-compiled by
> GoReleaser: `go generate` (OCB) resolves the module graph for the host
> platform, so cross-compiling Windows from the Linux release build would need
> `go.mod` mutations and would race with the other GoReleaser builds.

## Installing / uninstalling (for testing)

```bat
rem Interactive install (shows the API key dialog)
msiexec /i build\otelcol-mackerel-x64-0.18.1.msi

rem Silent install with the API key supplied on the command line
msiexec /i build\otelcol-mackerel-x64-0.18.1.msi /qn APIKEY=<your_api_key>

rem Uninstall
msiexec /x build\otelcol-mackerel-x64-0.18.1.msi
```

After installation, confirm the service:

```powershell
Get-Service otelcol-mackerel
# or
sc.exe query otelcol-mackerel
```

To change the API key later, edit the `MACKEREL_APIKEY` entry under
`HKLM\SYSTEM\CurrentControlSet\Services\otelcol-mackerel\Environment` and restart
the service, or simply re-run the installer.

## Changing the service config / arguments

The service runs `otelcol-mackerel.exe --config "mackerel:default"` by default.
Those arguments are stored together with the executable path in the service's
`ImagePath` (`HKLM\SYSTEM\CurrentControlSet\Services\otelcol-mackerel\ImagePath`).

> The **Start parameters** field in `services.msc` does **not** work for this:
> Windows does not persist that field — anything typed there is passed only to a
> single manual start and then discarded. Use one of the methods below instead.

**A. Re-run the installer with an override** (the `COLLECTOR_SVC_ARGS` property):

```bat
msiexec /i otelcol-mackerel-x64-0.18.1.msi COLLECTOR_SVC_ARGS="--config \"C:\path\to\config.yaml\""
```

**B. Reconfigure the existing service with `sc.exe`, then restart.** The quoting
differs by shell; note the required space after `binPath=`:

```powershell
# PowerShell — wrap the whole value in single quotes so the inner \" survive
sc.exe config otelcol-mackerel binPath= '\"C:\Program Files\Mackerel\otelcol-mackerel\otelcol-mackerel.exe\" --config \"C:\path\to\config.yaml\"'
sc.exe stop otelcol-mackerel; sc.exe start otelcol-mackerel
```

```bat
rem cmd.exe — wrap the whole value in double quotes
sc.exe config otelcol-mackerel binPath= "\"C:\Program Files\Mackerel\otelcol-mackerel\otelcol-mackerel.exe\" --config \"C:\path\to\config.yaml\""
sc.exe stop otelcol-mackerel & sc.exe start otelcol-mackerel
```

**C. Edit the `ImagePath` registry value directly**, then restart the service.

## Security note: API key handling

The Mackerel API key is stored in plaintext in two machine registry locations:

- `HKLM\SOFTWARE\Mackerel\otelcol-mackerel\ApiKey` — a persisted copy used only to
  pre-fill the installer dialog on reinstall/upgrade.
- `HKLM\SYSTEM\CurrentControlSet\Services\otelcol-mackerel\Environment` — the
  `MACKEREL_APIKEY` value the Service Control Manager injects into the service at
  start. This is required for the zero-config (`mackerel:default`) runtime.

Plaintext at rest is accepted here, consistent with how `mackerel-agent` (config
file under Program Files) and upstream `opentelemetry-collector-releases`
(bundled `config.yaml`) store their configuration. The target machine is assumed
to be administrator-only.

Mitigations that **are** in place:

- The installer's API key field is masked (`Password="yes"`).
- The `APIKEY` property is marked `Hidden="yes"`, so its value is scrubbed
  (`**********`) from MSI logs (`msiexec /l*v`).
- The key is passed to the service via its environment, not the command line, so
  it does not appear in process listings.

Locking the registry ACLs down to Administrators + SYSTEM was evaluated
(`util:PermissionEx`) but not adopted: it did not reliably apply under WiX v5, and
restricting the SCM-managed service key is fragile. If stronger at-rest
protection is ever required, the robust path is to move the key into a config
file whose ACL is restricted (file ACLs apply reliably) and point the service at
it, rather than the zero-config provider.

## Standalone binary (no installer)

`build.bat` also produces `otelcol-mackerel_<version>_windows_amd64.zip` (named
to match the Linux/Darwin archives). Run the binary from a console as:

```bat
set MACKEREL_APIKEY=<your_api_key>
otelcol-mackerel.exe --config "mackerel:default"
```

## CI

The `build-windows` job in `.github/workflows/on-push-beta-version-tag.yml` runs
on each `v0.*` tag: it installs the `wix` CLI, runs `build.bat`, and attaches the
MSI and zip to the same GitHub Release that GoReleaser publishes the Linux/Darwin
artifacts to.

Remaining: MSI code signing. An **Azure Trusted Signing** step is present in the
workflow but commented out; enable it and provide the `AZURE_*` secrets to sign
the MSI.
