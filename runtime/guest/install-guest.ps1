# Run on Windows with a trusted QEMU distribution and verified official ISO.
param(
 [Parameter(Mandatory=$true)][ValidateSet('debian','alpine')][string]$Base,
 [Parameter(Mandatory=$true)][string]$Qemu,
 [Parameter(Mandatory=$true)][string]$Iso,
 [Parameter(Mandatory=$true)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$IsoSHA256,
 [Parameter(Mandatory=$true)][string]$Disk,
 [ValidateSet(512,1024,2048,4096)][int]$RAM=2048,
 [ValidateSet(1,2,4)][int]$CPU=2,
 [ValidateSet('whpx','tcg')][string]$Accel='tcg'
)
$ErrorActionPreference='Stop'
foreach($p in @($Qemu,$Iso,$Disk)){
 if(-not [IO.Path]::IsPathRooted($p) -or $p -match '[,\r\n]' -or -not (Test-Path -LiteralPath $p -PathType Leaf)){throw 'Caminho de arquivo invalido'}
 if((Get-Item -LiteralPath $p).Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Link nao permitido'}
}
if([IO.Path]::GetFileName($Qemu) -ne 'qemu-system-x86_64.exe'){throw 'QEMU x86_64 necessario'}
if([IO.Path]::GetExtension($Iso) -ne '.iso' -or [IO.Path]::GetFileName($Disk) -ne "renasce-$Base.qcow2"){throw 'Imagem incorreta'}
if((Get-FileHash -LiteralPath $Iso -Algorithm SHA256).Hash -ne $IsoSHA256){throw 'SHA256 da ISO incorreto'}
$img=Join-Path (Split-Path -Parent $Qemu) 'qemu-img.exe'
if(-not (Test-Path -LiteralPath $img -PathType Leaf)){throw 'qemu-img ausente'}
$info=& $img info -f qcow2 --output=json $Disk
if($LASTEXITCODE -ne 0){throw 'Disco invalido'}
$d=$info | ConvertFrom-Json
if($d.format -ne 'qcow2' -or $d.'backing-filename' -or $d.'format-specific'.data.'data-file'){throw 'Disco nao independente'}
$os=Get-CimInstance Win32_OperatingSystem
if(($os.FreePhysicalMemory / 1024) -lt ($RAM+512)){throw 'RAM disponivel insuficiente'}
Write-Host "Instalacao $Base no disco virtual $Disk; RAM $RAM MiB; CPU $CPU; acelerador $Accel"
if((Read-Host 'Confirme digitando INSTALAR') -cne 'INSTALAR'){exit}
& $Qemu -machine pc -accel $Accel -m $RAM -smp $CPU -drive "file=$Disk,format=qcow2,if=virtio" -cdrom $Iso -boot once=d -nic none -monitor none -serial none -no-reboot
if($LASTEXITCODE -ne 0){throw "QEMU terminou com erro $LASTEXITCODE"}
