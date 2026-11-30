param([ValidateSet('readiness','desktop','live-page','fixture')][string]$Mode='readiness')
$ErrorActionPreference='Stop'
$exe=Join-Path $PSScriptRoot 'MKSign-v1.0.0-rc1.exe'
$sum=Join-Path $PSScriptRoot 'MKSign-v1.0.0-rc1-SHA256SUMS.txt'
foreach($line in Get-Content -LiteralPath $sum){
 if($line -notmatch '^([a-f0-9]{64})  ([A-Za-z0-9._-]+)$'){throw 'Invalid checksum manifest'}
 if((Get-FileHash -LiteralPath (Join-Path $PSScriptRoot $Matches[2])).Hash -ne $Matches[1]){throw "Checksum mismatch: $($Matches[2])"}
}
if($Mode -ne 'readiness'){& $exe -mode $Mode;exit $LASTEXITCODE}
$g=[ordered]@{RUNTIME_INTEGRITY='NOT_TESTED';PACKAGE_INTEGRITY='PASS';NATIVE_BROWSER_READY='OWNER_ACTION_REQUIRED';PORTAL_TLS_READY='OWNER_ACTION_REQUIRED';PRIVATE_JAVA_TRUST_READY='NOT_TESTED';PLUGIN_JVM_READY='OWNER_ACTION_REQUIRED';DEPLOYMENT_ISOLATION_READY='NOT_TESTED';NETWORK_CONTAINMENT_READY='NOT_TESTED';APPLET_IDENTITY_READY='OWNER_ACTION_REQUIRED';APPLET_SIGNATURE_READY='NOT_TESTED';MIDDLEWARE_READY='OWNER_ACTION_REQUIRED';TOKEN_READY='OWNER_ACTION_REQUIRED';LIVE_JAVA_APPROVED=$false}
$g|ConvertTo-Json
