param([Parameter(Mandatory)][string]$Library,[Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$ApprovedSHA256)
$ErrorActionPreference='Stop'
$p=(Get-Item -LiteralPath $Library).FullName
$roots=@("${env:ProgramFiles(x86)}\Gemalto\IDGo 800 PKCS#11\IDPrimePKCS11.dll","${env:ProgramFiles(x86)}\SafeNet\Authentication\SAC\x32\eTPKCS11.dll")
if($p -notin $roots){throw 'Not an approved candidate path'}
for($d=Get-Item -LiteralPath $p;$d;$d=if($d -is [IO.FileInfo]){$d.Directory}else{$d.Parent}){
 if($d.Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Reparse points are not accepted'}
}
if((Get-FileHash -LiteralPath $p).Hash -ne $ApprovedSHA256){throw 'Approved package hash mismatch'}
$s=Get-AuthenticodeSignature -LiteralPath $p
if($s.Status -ne 'Valid' -or $s.SignerCertificate.Subject -notmatch 'Gemalto|SafeNet|Thales'){throw 'Vendor signature not verified'}
$f=[IO.File]::OpenRead($p)
try{$b=[IO.BinaryReader]::new($f);if($b.ReadUInt16()-ne 0x5a4d){throw 'Not PE'};$f.Position=60;$f.Position=$b.ReadUInt32();if($b.ReadUInt32()-ne 0x4550 -or $b.ReadUInt16()-ne 0x14c){throw 'Not an x86 PE'}}finally{$f.Dispose()}
$x=Start-Process -FilePath (Join-Path $PSScriptRoot 'MKSign-PKCS11-x86.exe') -ArgumentList ('"'+$p+'"') -PassThru -NoNewWindow
if(!$x.WaitForExit(10000)){$x.Kill();$x.WaitForExit();throw 'Middleware timed out'}
exit $x.ExitCode
