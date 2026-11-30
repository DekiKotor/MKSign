param([Parameter(Mandatory)][string]$Jar,[Parameter(Mandatory)][string]$ModernJdk,[string]$LegacyJdk,[Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$ExpectedSHA256)
$ErrorActionPreference='Stop'
$p=(Get-Item -LiteralPath $Jar).FullName
if((Get-FileHash -LiteralPath $p).Hash -ne $ExpectedSHA256){throw 'Artifact hash mismatch'}
$strict=1
foreach($jdk in @($ModernJdk,$LegacyJdk)){
 if(!$jdk){continue}
 & (Join-Path $jdk 'bin\java.exe') -version
 & (Join-Path $jdk 'bin\jarsigner.exe') -verify -strict -verbose -certs $p
 $v=$LASTEXITCODE
 if($jdk -eq $ModernJdk){$strict=$v}
 Write-Output "jarsigner exit=$v"
 & (Join-Path $jdk 'bin\keytool.exe') -printcert -jarfile $p
}
Write-Warning 'No live permission granted: verify provenance and applicable revocation independently.'
exit $strict
