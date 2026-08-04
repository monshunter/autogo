param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Target,
    [switch]$DryRun,
    [switch]$Force,
    [switch]$NoMigrateLegacy
)

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
python -c "import sys; raise SystemExit(0 if sys.version_info >= (3, 10) else 1)"
if ($LASTEXITCODE -ne 0) {
    Write-Error "Python 3.10+ is required."
    exit 2
}
$ArgsList = @("$Root/installer.py", "install", $Target)
if ($DryRun) { $ArgsList += "--dry-run" }
if ($Force) { $ArgsList += "--force" }
if ($NoMigrateLegacy) { $ArgsList += "--no-migrate-legacy" }
python @ArgsList
exit $LASTEXITCODE
