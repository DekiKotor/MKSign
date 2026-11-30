param(
    [Parameter(Mandatory = $true)][ValidateSet('W1','W2','W3')][string]$Row,
    [Parameter(Mandatory = $true)][string]$Java,
    [Parameter(Mandatory = $true)][string]$Browser
)
$ErrorActionPreference = 'Stop'
python (Join-Path $PSScriptRoot 'runtime_probe.py') --row $Row --java $Java --browser $Browser
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
[Console]::Error.WriteLine('BLOCKED: Windows restricted execution is not implemented. No launch attempted.')
exit 13
