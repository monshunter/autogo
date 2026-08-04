param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Target,
    [switch]$DryRun
)

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
python -c "import sys; raise SystemExit(0 if sys.version_info >= (3, 10) else 1)"
if ($LASTEXITCODE -ne 0) {
    Write-Error "Python 3.10+ is required."
    exit 2
}
$ArgsList = @("$Root/installer.py", "uninstall", $Target)
if ($DryRun) { $ArgsList += "--dry-run" }
python @ArgsList
exit $LASTEXITCODE
