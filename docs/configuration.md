# Configure whatchamacallit

You don’t need this file to run whatchamacallit. The tool ships with defaults for a typical machine, and it works without any configuration. This page is for the times when those defaults are wrong for your hardware or your habits. Maybe you want a different temperature unit or a tab the TUI opens on. Maybe the firmware reports the bus clock badly, or a data source misbehaves. The file is optional; the environment variables cover one-off changes.

A shared startup check reads the file for every command to decide `daemon_autostart`. A malformed file is ignored for that check, so `system info` still runs. The `cpu`, `caches`, `memory`, `motherboard`, `graphics`, `bench`, `report`, and `tui` commands use the file for their own settings. The rest of this page covers the file path, the keys, the environment variables, and which source wins. Two helper-related variables, `WHA_HELPER_SOCKET` and `PKEXEC_UID`, are covered under [Environment variables](#environment-variables).

On this page:
- [Create the configuration file](#create-the-configuration-file)
- [Terms](#terms)
- [Configuration file location](#configuration-file-location)
- [File format](#file-format)
- [File fields](#file-fields)
- [Environment variables](#environment-variables)
- [Bus clock sources](#bus-clock-sources)
- [Configuration precedence](#configuration-precedence)
- [Configuration examples](#configuration-examples)
- [Configuration errors](#configuration-errors)
- [Not yet active](#not-yet-active)

## Create the configuration file

You don’t need to create anything to use the tool. When you do want to change a default, make the directory and a file with only the key you want. The tool never creates the directory or the file, and it never writes to them. Write to a temporary file and rename it, so a half-written file never stops the tool.

### Linux

```bash
if [ -n "${XDG_CONFIG_HOME:-}" ]; then
  config_home="$XDG_CONFIG_HOME"
else
  : "${HOME:?HOME is not set}"
  config_home="$HOME/.config"
fi
case "$config_home" in
  /*) ;;
  *) echo "config directory must be absolute" >&2; exit 1 ;;
esac
config="$config_home/whatchamacallit/config.json"
mkdir -p "$(dirname "$config")"
printf '%s\n' '{"refresh_seconds": 2}' > "$config.tmp"
mv "$config.tmp" "$config"
```

### Windows PowerShell

```powershell
if (-not $env:APPDATA) { throw '$env:APPDATA is not set' }
$config = "$env:APPDATA\whatchamacallit\config.json"
New-Item -ItemType Directory -Force (Split-Path $config) | Out-Null
$json = '{"refresh_seconds": 2}'
Set-Content -Path "$config.tmp" -Value $json -Encoding ascii
Move-Item -Force "$config.tmp" $config
```

To change one setting later, open the existing file and add the key inside the braces: `nano "$config"` (or `notepad $config` on Windows). The commands above replace the whole file, so they wipe every key you set before. Keep the temp-file-and-rename trick for scripts.

## Terms

The page uses a few terms that often get mixed up. This table is the short version; the sections below explain each in context.

| Term | Meaning |
| --- | --- |
| **BCLK (bus clock)** | The base clock, usually 100 MHz (megahertz), that the CPU multiplier multiplies. |
| **CPU type frame** | One selectable CPU group in the CPU tab; index 0 is the first group. |
| **CPUID** | The CPU instruction that reports the family, model, and ARM identity fields. |
| **DMI/SMBIOS** | The firmware tables that describe the motherboard and the memory modules. |
| **Frame** | One titled group of readings inside a tab, such as `Clocks` or `Processor`. |
| **hwmon** | The Linux hardware-monitoring sensor tree; on Windows the same switch covers the WMI thermal zones. |
| **JSON** | JavaScript Object Notation, the file format used here. |
| **MSR** | Model-specific registers, read on Linux through the separate `wha-helper` process. |
| **PCI** | The bus used to enumerate add-in cards. |
| **RAM** | System memory. |
| **SMBus** | The system management bus used for low-speed sensors. |
| **Stick** | One installed memory module. |
| **TUI** | The full-screen text interface opened by `whatchamacallit tui`. |
| **Unavailable marker** | An em dash (`—`) in table, HTML, and `--dump` output; JSON reports `"state": "unavailable"` with an empty value. In `--dump`, the repeated `>` and `*` characters around a tab or frame name are decoration; skip them and read the name. |
| **wha-helper** | The separate process that performs privileged reads on Linux. |
| **`WHA_`** | The prefix for all Whatchamacallit environment variables. |
| **XDG_CONFIG_HOME** | The XDG base directory for user configuration; must be absolute. |

## Configuration file location

The tool looks for the file in the per-user configuration directory, then `whatchamacallit`, then `config.json`. The table has the exact paths for Linux and Windows.

| OS | Path |
| --- | --- |
| Linux | `$XDG_CONFIG_HOME/whatchamacallit/config.json` (must be absolute), or `$HOME/.config/whatchamacallit/config.json` when `XDG_CONFIG_HOME` is unset or empty |
| Windows | `%AppData%\whatchamacallit\config.json`, which is `$env:APPDATA\whatchamacallit\config.json` in PowerShell |

If the file is missing, the defaults apply. On Linux, the tool stops before it reads anything if `XDG_CONFIG_HOME` is relative, or if `HOME` is unset while `XDG_CONFIG_HOME` is empty. On Windows, an unset `%AppData%` does the same.

`sudo` can point `HOME` at another user’s home directory, and a Windows scheduled task or `runas` under another account reads that account’s `%AppData%`. Run the tool as yourself. Don’t run it with `sudo`. The CLI needs no privileges; on Linux, the only privileged read goes through `wha-helper`. Windows has no helper or MSR path.

## File format

The file has to contain one JSON object. Keys you leave out keep their defaults, and `{}` keeps every default. A zero-byte file fails with an `EOF` error. An unknown key is an error. JSON doesn’t allow comments or a comma after the last item; a stray comma is the most common mistake. The loader reads only the first JSON value, so text after the closing brace is ignored. Keep the file to a single object.

Save the file as UTF-8 without a byte-order mark, or plain ASCII. Windows PowerShell 5.1 `Out-File` and `>` write UTF-16LE, and `-Encoding utf8` writes a BOM; the loader rejects both. `Set-Content -Encoding ascii` works in 5.1 and 7; PowerShell 7 also accepts `-Encoding utf8NoBOM`.

The tool reads the file once when a command starts. Restart it after you edit.

Here is every key the loader accepts, at its default:

```json
{
  "temperature_unit": "celsius",
  "refresh_seconds": 1,
  "default_tab": "CPU",
  "selection": {
    "type": -1,
    "core": -1,
    "stick": -1,
    "gpu": -1
  },
  "cpuid_decimal": false,
  "daemon_autostart": true,
  "bus_clock": 0,
  "cache_test": 0,
  "bench_mode": "fast",
  "bench_threads": 1,
  "bench_duration": 1,
  "hide_empty_graphics": true
}
```

`bench_threads` defaults to the logical CPU count; the sample shows one worker.

## File fields

The table is the reference for the file keys. Start with `temperature_unit` and `refresh_seconds`; the selection keys have their own section.

| JSON key | Type | Default | What it changes |
| --- | --- | --- | --- |
| `temperature_unit` | string | `"celsius"` | Unit for the CPU temperature; accepts `celsius`, `fahrenheit`, `kelvin`, and `rankine`, case-insensitively |
| `refresh_seconds` | integer | `1` | TUI refresh interval in seconds; minimum 1 |
| `default_tab` | string | `"CPU"` | Starting tab of the TUI; exact, case-sensitive match. See [Accepted tabs](#accepted-tabs) |
| `selection` | object | `-1` for every field | Frame and core selection; see [Selection fields](#selection-fields) |
| `cpuid_decimal` | boolean | `false` | Prints CPUID family and model fields, plus the ARM implementer, variant, and part fields, in decimal instead of hex |
| `daemon_autostart` | boolean | `true` | Starts the privileged helper at launch for every command on Linux, through a pkexec prompt, when it is not already running. Set `false` to leave the helper to an external start |
| `bus_clock` | number | `0` | Overrides the reported bus clock in MHz; must be 0 or greater. `0` disables the override. See [Bus clock sources](#bus-clock-sources) |
| `cache_test` | integer | `0` | Cache bandwidth test index for the Caches tab; 0 to 29; an out-of-range value resets to 0 |
| `bench_mode` | string | `"fast"` | Benchmark mode for the `bench` command and the TUI Bench tab; accepts `fast` or `slow`. The TUI cycles it with `m` |
| `bench_threads` | integer | logical CPU count | Worker threads for the prime benchmark; 1 through the logical CPU count; an out-of-range value resets to 1. Overridden by `--bench-threads` |
| `bench_duration` | integer | `1` | Benchmark duration in minutes; 1 through 1439; an out-of-range value resets to 1. Overridden by `--bench-duration` |
| `hide_empty_graphics` | boolean | `true` | Hides the Graphics tab when no display adapter is found; set `false` to keep an empty tab visible |

### Accepted tabs

The TUI accepts `CPU`, `Caches`, `Motherboard`, `Memory`, `System`, `Graphics`, `Bench`, `About`, and `User`. An empty string is an error. An unknown or differently cased name is ignored, and the TUI starts on CPU. `Graphics` is hidden when `hide_empty_graphics` is on and no adapter is found. `Bench` starts `Inactive` until you press `b` on its tab.

### TUI keys

The TUI uses one keymap. `left` and `right` switch tabs; `up` and `down` move through table rows; `pgup` and `pgdown` page; `home` and `end` jump to the first or last row. `enter` toggles the detail pane on wide terminals and opens or closes the detail overlay on narrow ones. `b` starts or stops the benchmark, `m` cycles its mode, and `t` cycles the cache test. `?` opens help, `esc` closes help or the detail overlay, and `q` or `ctrl+c` quits.

The footer lists only the keys the current tab accepts. `b` and `m` appear on Bench, `t` appears on Caches, and the row, detail, help, and quit hints appear everywhere.

### Selection fields

The `selection` object is a filter. `-1` draws every frame of that kind, which is the default. When you pick stick 1, the report draws only stick 1; the other sticks disappear. `0` is the first item. Leave the block out to draw everything.

| Selection key | Default | What it selects |
| --- | --- | --- |
| `selection.type` | `-1` | CPU type frames; -1 draws every type |
| `selection.core` | `-1` | CPU core for the temperature and clock readings; -1 uses the first core of the selected type |
| `selection.stick` | `-1` | Memory stick frames; -1 draws every stick |
| `selection.gpu` | `-1` | Graphics card frames; -1 draws every card |

An out-of-range `type`, `core`, `stick`, or `gpu` resets to `-1`, so the tab falls back to showing everything. Only a flag you changed prints a warning. The file rejects values below `-1`; flags don’t. All four flags are global; every subcommand accepts them. `report`, `tui`, `memory`, and `graphics` use the whole selection. `cpu` uses `--core`. A changed `--type`, `--core`, `--stick`, or `--gpu` can print a range warning.

## Environment variables

Environment variables are for one-off changes. They override the file for the command you run and don’t need a config file. An empty variable is ignored. Use the names exactly as shown; the tool matches them case-sensitively, even on Windows.

| Environment variable | Accepted values | What it changes |
| --- | --- | --- |
| `WHA_BCLK` | number | Overrides `bus_clock` for the command it is set on; a finite number, 0 or greater; `0` clears a positive file value |
| `WHA_REFRESH` | integer | TUI refresh interval in seconds; minimum 1 |
| `WHA_TEMP_UNIT` | string | One of `celsius`, `fahrenheit`, `kelvin`, and `rankine`, case-insensitively |
| `WHA_DISABLE` | comma list | Skips or disables the listed subsystems; see [Disabled subsystems](#disabled-subsystems) |
| `WHA_FORCE_FALLBACK` | comma list | `volt` forces the hwmon voltage source; `temp`, `freq`, and `mult` are parsed but inert. See [Not yet active](#not-yet-active) |

`WHA_BCLK=100.0 whatchamacallit cpu` applies to that one command. To keep a value for the rest of the shell session, use `export WHA_BCLK=100.0`; `unset WHA_BCLK` removes it. In PowerShell, `$env:WHA_BCLK = "100.0"` lasts until you close the window; `Remove-Item Env:WHA_BCLK` removes it.

The CLI also reads `WHA_HELPER_SOCKET` on Linux to choose the Unix socket for privileged reads. The default is `/run/whatchamacallit/helper.sock`. The helper reads `PKEXEC_UID`, which `pkexec` sets. Neither is part of the configuration file.

### Disabled subsystems

`WHA_DISABLE` takes a comma-separated list. Only the environment sets it; there is no file key. Each run replaces the list. An unknown name is an error, and empty entries are ignored.

The accepted names are `dmi`, `hwmon`, `msr`, `pci`, and `smbus`; the list grows as subsystems gain switches.

| Subsystem | What happens |
| --- | --- |
| `dmi` | See the list below |
| `hwmon` | CPU temperature becomes unavailable |
| `msr` | Linux only: Bus Speed skips the MSR estimate. That read needs `wha-helper` |
| `pci` | Motherboard chipset rows become unavailable; graphics keeps its own adapter enumeration |
| `smbus` | Accepted; no effect yet |

When you disable `dmi`:
- Motherboard and BIOS fields become unavailable.
- The Memory tab collapses to one frame named `Memory`, with unavailable fields.
- The System tab memory rows stay readable.
- CPU Package uses the socket table instead of SMBIOS.
- Bus Speed skips SMBIOS and falls through to the MSR estimate on Linux.

On Linux, four names do something: `dmi`, `hwmon`, `msr`, and `pci`. On Windows, `dmi`, `hwmon`, and `pci` matter.

## Bus clock sources

Firmware often reports the nominal 100 MHz even when the board runs a different BCLK. The tool has three sources. It uses the first one that gives a value:
1. the override (`bus_clock` or `WHA_BCLK`) when greater than 0;
2. the External Clock field in the SMBIOS Type 4 (Processor Information) structure;
3. on Linux, when `wha-helper` is running, an estimate from the base frequency divided by the maximum non-turbo ratio in MSR `0xCE` (206), bits 8 through 15. The register is Intel-specific; AMD and other vendors skip this source.

Windows has only the override and SMBIOS. The helper isn’t started automatically yet, so the MSR source is unavailable on a fresh Linux install. No source measures the actual BCLK; if your board is overclocked, set the override.

## Configuration precedence

When a setting appears in more than one place, the strongest source wins. The sources are listed from weakest to strongest: file, environment, flag.

| Setting | File key (weakest) | Environment | Flag (strongest) |
| --- | --- | --- | --- |
| Refresh interval | `refresh_seconds` | `WHA_REFRESH` | `--refresh` (TUI only) |
| Temperature unit | `temperature_unit` | `WHA_TEMP_UNIT` | No flag |
| Starting tab (TUI only) | `default_tab` | No environment variable | No flag |
| Selection | `selection` (`type`, `core`, `stick`, `gpu`) | No environment variable | `--type`, `--core`, `--stick`, `--gpu` (global; `report`, `tui`, `memory`, and `graphics` use all, `cpu` uses `--core`) |
| CPUID display | `cpuid_decimal` | No environment variable | No flag |
| Bus clock | `bus_clock` | `WHA_BCLK` | No flag |

For each setting, a flag overrides the environment, and the environment overrides the file. `No file key` and `No flag` mean that source can’t set the setting.

Two settings have only an environment source. `WHA_DISABLE` selects the disabled subsystems. `WHA_FORCE_FALLBACK` forces the hwmon voltage source for `volt` and is inert for the other names. Neither has a file key or flag.

## Configuration examples

Each block changes one setting. Add file keys to the file you already have. Don’t replace the whole file, or every other key returns to its default.

### Set Fahrenheit

Add this to `config.json`:

```json
{
  "temperature_unit": "fahrenheit"
}
```

Run `whatchamacallit cpu`; the `Temp.` row uses Fahrenheit.

### Refresh every 2 seconds

Add this to `config.json`:

```json
{
  "refresh_seconds": 2
}
```

Run `whatchamacallit tui`; the TUI refreshes every 2 seconds.

### Start on Caches

Add this to `config.json`:

```json
{
  "default_tab": "Caches"
}
```

Run `whatchamacallit tui`; the TUI starts on Caches.

### Pin the bus clock

#### File form

Add this to `config.json`:

```json
{
  "bus_clock": 100.0
}
```

Every run uses the override.

#### Linux

For one command:

```bash
WHA_BCLK=100.0 whatchamacallit cpu
```

#### Windows PowerShell

This sets the variable for the rest of the PowerShell session; remove it as shown:

```powershell
$env:WHA_BCLK = "100.0"
whatchamacallit cpu
Remove-Item Env:WHA_BCLK
```

The `Clocks` frame shows `Bus Speed 100.00 MHz` and the multiplier computed from it. Nothing is written to hardware.

### Disable DMI

#### Linux

```bash
WHA_DISABLE=dmi whatchamacallit report --dump
```

#### Windows PowerShell

This sets the variable for the rest of the PowerShell session; remove it as shown:

```powershell
$env:WHA_DISABLE = "dmi"
whatchamacallit report --dump --no-color
Remove-Item Env:WHA_DISABLE
```

The dump marks the motherboard and memory fields unavailable, and the CPU fields stay readable.

On Windows PowerShell 5.1, set `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()` before running the tool, or use `whatchamacallit report --json`. The table and `--dump` output use UTF-8; `report --dump` also uses ANSI color unless you pass `--no-color`. The TUI needs a real console (conhost or Windows Terminal), not the PowerShell ISE.

## Configuration errors

If the tool stops, the message tells you whether the file or an environment variable is at fault. The table has the cases.

| Source | Trigger | Result |
| --- | --- | --- |
| File | Unreadable file | Stops; the message includes the resolved path |
| File | Unknown key | Stops; the message includes the resolved path |
| File | Invalid value | Stops; the message includes the resolved path |
| File | Zero-byte file | Stops; the message includes the resolved path and `EOF` |
| File | Unknown tab name | Ignored; the TUI starts on CPU |
| Environment | Invalid `WHA_BCLK`, `WHA_REFRESH`, `WHA_DISABLE`, or `WHA_FORCE_FALLBACK` | Stops; the message names the variable |
| Environment | Invalid `WHA_TEMP_UNIT` | Stops; the message names only the unknown unit |

An invalid value is `refresh_seconds` below 1, a negative `bus_clock` or selection index, or an empty `default_tab`. An unknown temperature unit, subsystem, or fallback name is also an error. The `cpu`, `caches`, `memory`, `motherboard`, `graphics`, `bench`, `report`, and `tui` commands load the file. `system info` doesn’t, so it ignores the settings and any file error.

A malformed file doesn’t fall back to defaults, so a typo stays visible.

## Not yet active

Some values of these switches are accepted before the feature lands. They do nothing today, so don’t rely on them for those values. The list shrinks as the features land.

| Setting | Inert values |
| --- | --- |
| `WHA_FORCE_FALLBACK` | `temp`, `freq`, and `mult` are parsed; no change; `volt` selects the hwmon voltage source |
| `WHA_DISABLE` | `smbus` is accepted; no effect |
