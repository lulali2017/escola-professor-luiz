package main
import("context";"os/exec";"path/filepath";"strings";"fmt";"time")

// ProbeQEMU tests initialization of an explicitly selected bundled executable.
// No guest disk, networking, firmware boot, or host configuration changes.
// A successful probe does not guarantee the full guest will boot.
func ProbeQEMU(ctx context.Context,binary,machine string,candidates []string)(string,[]string,error){
 if !filepath.IsAbs(binary){return "",nil,fmt.Errorf("caminho absoluto obrigatório")}
 if machine!="q35"&&machine!="pc"&&machine!="virt"{return "",nil,fmt.Errorf("máquina não suportada")}
 var report []string
 for _,a:=range candidates{
  if a!="whpx"&&a!="kvm"&&a!="hvf"&&a!="tcg"{continue}
  if ctx.Err()!=nil{return "",report,ctx.Err()}
  c,cancel:=context.WithTimeout(ctx,8*time.Second)
  cmd:=exec.CommandContext(c,binary,"-machine",machine,"-accel",a,"-m","128","-smp","1","-nodefaults","-display","none","-serial","none","-nic","none","-S","-monitor","stdio")
  cmd.Stdin=strings.NewReader("info status\nquit\n")
  output,e:=cmd.CombinedOutput()
  cancel()
  if e==nil&&strings.Contains(string(output),"VM status: paused"){return a,append(report,a+": inicialização confirmada"),nil}
  report=append(report,a+": teste não confirmado")
 }
 return "",report,fmt.Errorf("nenhum acelerador confirmado")
}
