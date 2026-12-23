param([Parameter(Mandatory=$true)][string]$Directory)
$ErrorActionPreference='Stop'
$root=(Resolve-Path -LiteralPath $Directory).Path
$q=Join-Path $root 'qemu-system-x86_64.exe'
$i=Join-Path $root 'qemu-img.exe'
foreach($p in @($q,$i)){
 if(-not (Test-Path -LiteralPath $p -PathType Leaf)){throw "Arquivo ausente: $p"}
 if((Get-Item -LiteralPath $p).Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Link nao permitido'}
}
Write-Host 'Execute somente com uma distribuicao QEMU de origem confiavel.'
if((Read-Host 'Confirme digitando TESTAR') -cne 'TESTAR'){exit}
& $q --version
if($LASTEXITCODE -ne 0){throw 'QEMU falhou'}
& $i --version
if($LASTEXITCODE -ne 0){throw 'qemu-img falhou'}
& $q -accel help
if($LASTEXITCODE -ne 0){throw 'Consulta de aceleradores falhou'}
Write-Host 'A lista de aceleradores indica suporte compilado, nao disponibilidade real.'
