param([Parameter(Mandatory=$true)][string]$Directory)
$ErrorActionPreference='Stop'
$root=(Resolve-Path -LiteralPath $Directory).Path
$q=Join-Path $root 'qemu-system-x86_64.exe'
if(-not (Test-Path -LiteralPath $q -PathType Leaf)){throw 'QEMU ausente'}
if((Get-Item -LiteralPath $q).Attributes -band [IO.FileAttributes]::ReparsePoint){throw 'Link nao permitido'}
Write-Host 'Teste apenas QEMU de origem confiavel em computador autorizado. Nenhum disco sera conectado.'
if((Read-Host 'Confirme digitando TESTAR') -cne 'TESTAR'){return}
foreach($accel in @('whpx','tcg')){
 $p=New-Object System.Diagnostics.Process
 $p.StartInfo.FileName=$q
 $p.StartInfo.Arguments="-machine pc -accel $accel -m 128 -smp 1 -nodefaults -display none -serial none -nic none -S -monitor stdio"
 $p.StartInfo.UseShellExecute=$false
 $p.StartInfo.CreateNoWindow=$true
 $p.StartInfo.RedirectStandardInput=$true
 $p.StartInfo.RedirectStandardOutput=$true
 $p.StartInfo.RedirectStandardError=$true
 try{
  [void]$p.Start()
  $out=$p.StandardOutput.ReadToEndAsync()
  $err=$p.StandardError.ReadToEndAsync()
  $p.StandardInput.WriteLine('info status')
  $p.StandardInput.WriteLine('quit')
  $p.StandardInput.Close()
  if(-not $p.WaitForExit(10000)){ $p.Kill(); $p.WaitForExit(); Write-Host "$accel : tempo excedido"; continue }
  if($p.ExitCode -eq 0 -and $out.Result -match 'VM status:\s*paused'){Write-Host "$accel : inicializacao minima aprovada"}
  else{Write-Host "$accel : nao confirmado"; Write-Host $err.Result}
 }catch{Write-Host "$accel : falha - $($_.Exception.Message)"}
 finally{if($p.Id -and -not $p.HasExited){$p.Kill()};$p.Dispose()}
}
Write-Host 'Este teste nao mede desempenho nem confirma a inicializacao de Debian ou Alpine.'
