package main

import (
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "context"
 "strings"
)

// PrepareQEMU constructs a command for a trusted bundled QEMU and a dedicated
// writable guest image. It never starts the process or accesses host disks.
func PrepareQEMU(ctx context.Context,binary,image,machine,accel string,p SetupPlan)(*exec.Cmd,error){
 for _,path:=range []string{binary,image}{
  if !filepath.IsAbs(path)||strings.ContainsAny(path,",\r\n"){return nil,fmt.Errorf("caminho inválido")}
  s,e:=os.Lstat(path);if e!=nil{return nil,e};if !s.Mode().IsRegular(){return nil,fmt.Errorf("arquivo inválido")}
 }
 if strings.ToLower(filepath.Ext(image))!=".qcow2"{return nil,fmt.Errorf("imagem qcow2 necessária")}
 if machine!="pc"&&machine!="q35"&&machine!="virt"{return nil,fmt.Errorf("máquina inválida")}
 switch accel{case "whpx","kvm","hvf","tcg":default:return nil,fmt.Errorf("acelerador inválido")}
 if p.GuestRAMMiB<512||p.GuestRAMMiB>1048576||p.GuestCPUs<1||p.GuestCPUs>256{return nil,fmt.Errorf("recursos inválidos")}
 args:=[]string{"-machine",machine,"-accel",accel,"-m",fmt.Sprint(p.GuestRAMMiB),"-smp",fmt.Sprint(p.GuestCPUs),"-drive","file="+image+",format=qcow2,if=virtio","-nic","none","-monitor","none","-serial","none","-no-reboot"}
 return exec.CommandContext(ctx,binary,args...),nil
}
