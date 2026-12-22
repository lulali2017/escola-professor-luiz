package main

import "fmt"

// CustomizeSetup validates a proposed allocation before VM startup.
// It does not resize a running VM or change host settings.
func CustomizeSetup(h SetupHost, profile string, ramMiB, cpus int)(SetupPlan,error){
 p,e:=PlanSetup(h,profile)
 if e!=nil{return p,e}
 if ramMiB<512||ramMiB%128!=0||ramMiB>h.AvailableMiB-512{return p,fmt.Errorf("RAM fora dos limites disponíveis")}
 if cpus<1||cpus>h.Cores{return p,fmt.Errorf("CPU fora dos limites disponíveis")}
 if h.Cores>1&&cpus==h.Cores{return p,fmt.Errorf("reserve pelo menos um núcleo lógico para o hospedeiro")}
 p.GuestRAMMiB=ramMiB
 p.GuestCPUs=cpus
 p.Warnings=append(p.Warnings,"Configuração personalizada: validar desempenho antes de usar")
 return p,nil
}
