# Read-only check using the actual pinned private Java 8u291 x86 runtime.
param([Parameter(Mandatory)][string]$Library,
      [Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$ApprovedSHA256,
      [Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$JavaSHA256,
      [Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$ClassSHA256)
$ErrorActionPreference='Stop'
$identity=[Security.Principal.WindowsIdentity]::GetCurrent()
if(([Security.Principal.WindowsPrincipal]::new($identity)).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)){throw 'Run the token diagnostic without elevation'}
$p=(Get-Item -LiteralPath $Library).FullName
$roots=@("${env:ProgramFiles(x86)}\Gemalto\IDGo 800 PKCS#11\IDPrimePKCS11.dll","${env:ProgramFiles(x86)}\SafeNet\Authentication\SAC\x32\eTPKCS11.dll")
if($p -notin $roots){throw 'Not an approved installed provider path; do not load an arbitrary DLL'}
function Check-PE([string]$File){
 for($d=Get-Item -LiteralPath $File;$d;$d=if($d -is [IO.FileInfo]){$d.Directory}else{$d.Parent}){
  if($d.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Reparse points are not accepted'}
 }
 $f=[IO.File]::OpenRead($File)
 try{$b=[IO.BinaryReader]::new($f);if($b.ReadUInt16()-ne 0x5a4d){throw 'Not PE'};$f.Position=60;$f.Position=$b.ReadUInt32();if($b.ReadUInt32()-ne 0x4550 -or $b.ReadUInt16()-ne 0x14c){throw 'Not an x86 PE'}}finally{$f.Dispose()}
}
Check-PE $p
if((Get-FileHash -LiteralPath $p).Hash -ne $ApprovedSHA256){throw 'Approved library digest mismatch'}
$s=Get-AuthenticodeSignature -LiteralPath $p
if($s.Status -ne 'Valid' -or $s.SignerCertificate.Subject -notmatch 'Gemalto|SafeNet|Thales'){throw 'Vendor signature not verified'}
$jre=Join-Path $env:LOCALAPPDATA 'MKSign-NPAPI-P1\f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37\payload\java'
$java=Join-Path $jre 'bin\java.exe'
Check-PE $java
if((Get-FileHash -LiteralPath $java).Hash -ne $JavaSHA256){throw 'Pinned private Java executable digest mismatch'}
$class=Join-Path $PSScriptRoot 'JavaTokenProbe.class'
if((Get-FileHash -LiteralPath $class).Hash -ne $ClassSHA256){throw 'Probe class digest mismatch'}
# Pass arguments without a shell, strip inherited JVM options, limit lifetime.
$start=[Diagnostics.ProcessStartInfo]::new()
$start.FileName=$java
$start.Arguments='-cp "'+$PSScriptRoot+'" JavaTokenProbe "'+$p+'" '+$ApprovedSHA256
$start.WorkingDirectory=Join-Path $jre 'bin'
$start.UseShellExecute=$false
foreach($k in @('JAVA_TOOL_OPTIONS','_JAVA_OPTIONS','JDK_JAVA_OPTIONS','CLASSPATH')){$start.EnvironmentVariables.Remove($k)}
$start.EnvironmentVariables['PATH']=(Join-Path $jre 'bin')+';'+(Split-Path $p)+';'+(Join-Path $env:SystemRoot 'System32')
$x=[Diagnostics.Process]::Start($start)
try{if(!$x.WaitForExit(15000)){$x.Kill();$x.WaitForExit();throw 'Java PKCS#11 probe timed out'};exit $x.ExitCode}finally{$x.Dispose()}
