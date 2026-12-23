# Requires trusted QEMU binaries and an installed standalone QCOW2 guest.
param(
 [Parameter(Mandatory=$true)][ValidateSet('debian','alpine')][string]$Base,
 [Parameter(Mandatory=$true)][string]$Qemu,
 [Parameter(Mandatory=$true)][string]$Disk,
 [ValidateSet(256,512,1024,2048,4096)][int]$RAM=1024,
 [ValidateSet(1,2,4)][int]$CPU=1,
 [ValidateSet('whpx','tcg')][string]$Accel='tcg'
)
$ErrorActionPreference='Stop'
foreach($p in @($Qemu,$Disk)){
 if($p -notmatch '^[A-Za-z]:[\\/]' -or $p -match '[,\r\n]' -or -not (Test-Path -LiteralPath $p -PathType Leaf)){throw 'Caminho local absoluto necessario'}
 if((Get-Item -LiteralPath $p).Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Link nao permitido'}
}
if([IO.Path]::GetFileName($Qemu) -ne 'qemu-system-x86_64.exe' -or [IO.Path]::GetFileName($Disk) -ne "renasce-$Base.qcow2"){throw 'Arquivos incorretos'}
$img=Join-Path (Split-Path -Parent $Qemu) 'qemu-img.exe'
$info=& $img info -f qcow2 --output=json $Disk
if($LASTEXITCODE -ne 0){throw 'Disco invalido'}
$d=$info | ConvertFrom-Json
if($d.format -ne 'qcow2' -or $d.'backing-filename' -or $d.'format-specific'.data.'data-file'){throw 'Disco nao independente'}
$os=Get-CimInstance Win32_OperatingSystem
if(($os.FreePhysicalMemory / 1024) -lt ($RAM+512)){throw 'RAM disponivel insuficiente'}
if($CPU -gt [Environment]::ProcessorCount){throw 'CPU insuficiente'}
Write-Host "RENASCE $Base | RAM $RAM MiB | CPU $CPU | $Accel | rede desativada"
if((Read-Host 'Confirme digitando INICIAR') -cne 'INICIAR'){exit}
& $Qemu -machine pc -accel $Accel -m $RAM -smp $CPU -drive "file=$Disk,format=qcow2,if=virtio" -boot order=c -nic none -monitor none -serial none -no-reboot
if($LASTEXITCODE -ne 0){throw "QEMU terminou com erro $LASTEXITCODE. Confira o disco instalado e o acelerador; tente TCG se WHPX estiver indisponivel."}
