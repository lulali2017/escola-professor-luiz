package main

import "fmt"

type SetupHost struct {
 OS, Arch string
 RAMMiB, AvailableMiB, Cores int
 FreeDiskMiB int64
}
type SetupPlan struct {
 Profile string
 GuestRAMMiB, GuestCPUs int
 AcceleratorCandidates []string
 Warnings []string
}

// PlanSetup recommends conservative VM settings from measured host facts.
// It never enables virtualization features or changes the host.
func PlanSetup(h SetupHost, requested string)(SetupPlan,error){
 p:=SetupPlan{Profile:"Lite",GuestRAMMiB:512,GuestCPUs:1}
 if h.RAMMiB<=0||h.AvailableMiB<=0||h.AvailableMiB>h.RAMMiB||h.Cores<1{return p,fmt.Errorf("diagnóstico incompleto")}
 switch h.OS{
 case "windows":p.AcceleratorCandidates=[]string{"whpx","tcg"}
 case "linux":p.AcceleratorCandidates=[]string{"kvm","tcg"}
 case "darwin":p.AcceleratorCandidates=[]string{"hvf","tcg"}
 default:return p,fmt.Errorf("hospedeiro não avaliado")
 }
 switch h.Arch{case "386","amd64","arm64":default:return p,fmt.Errorf("arquitetura não avaliada")}
 budget:=h.AvailableMiB-512
 if budget<512{return p,fmt.Errorf("memória disponível insuficiente para iniciar VM")}
 if budget>=2048&&h.Cores>=4{p.Profile="Plus";p.GuestRAMMiB=2048;p.GuestCPUs=2
 }else if budget>=1024&&h.Cores>=2{p.Profile="Full";p.GuestRAMMiB=1024}
 if requested!=""&&requested!="auto"{
  switch requested{case "Lite":p.GuestRAMMiB=512;p.GuestCPUs=1
  case "Full":p.GuestRAMMiB=1024;p.GuestCPUs=1
  case "Plus":p.GuestRAMMiB=2048;p.GuestCPUs=2
  default:return p,fmt.Errorf("perfil inválido")}
  p.Profile=requested
 }
 if p.GuestRAMMiB>budget||p.GuestCPUs>h.Cores{return p,fmt.Errorf("perfil excede orçamento de recursos")}
 if h.Cores==1{p.Warnings=append(p.Warnings,"CPU compartilhada: desempenho pode ser limitado")}
 p.Warnings=append(p.Warnings,"Confirmar acelerador com teste real e arquitetura do guest","Verificar espaço livre contra tamanho do pacote e expansão do disco virtual")
 return p,nil
}
