param([Parameter(Mandatory)][string]$Jar,[Parameter(Mandatory)][uri]$Source,[string]$MainClass,[uri]$Codebase)
$ErrorActionPreference='Stop'
function PublicUrl([uri]$u){
 if(!$u){return $null}
 if(!$u.IsAbsoluteUri -or $u.Scheme -ne 'https' -or $u.UserInfo -or $u.Host -notin 'etax-fl.ujp.gov.mk','e-ujp.ujp.gov.mk'){throw 'Expected an approved HTTPS URI without credentials'}
 return $u.GetLeftPart([UriPartial]::Path)
}
if($MainClass -and $MainClass -notmatch '^[A-Za-z_$][A-Za-z0-9_$.]{0,199}$'){throw 'Invalid class name'}
$f=Get-Item -LiteralPath $Jar
if($f.Extension -ne '.jar' -or $f.Length -gt 100MB){throw 'Select one bounded JAR file'}
Add-Type -AssemblyName System.IO.Compression.FileSystem
$z=[IO.Compression.ZipFile]::OpenRead($f.FullName)
try {
 $s=@($z.Entries|Where-Object FullName -match '^META-INF/[A-Za-z0-9_-]{1,40}\.(SF|RSA|DSA|EC)$'|Select-Object -ExpandProperty FullName -First 32)
 [ordered]@{source=(PublicUrl $Source);codebase=(PublicUrl $Codebase);mainClass=$MainClass;size=$f.Length;sha256=(Get-FileHash -LiteralPath $f.FullName).Hash;signatureFiles=$s;trusted=$false}|ConvertTo-Json
} finally {$z.Dispose()}
