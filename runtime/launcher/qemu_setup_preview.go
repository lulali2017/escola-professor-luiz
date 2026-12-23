package main

import "fmt"

// QEMUSetupPreview describes a proposed allocation, not a running VM.
type QEMUSetupPreview struct {
 Profile string
 GuestRAMMiB int
 GuestCPUs int
 RemainingAvailableMiB int
 AcceleratorCandidates []string
 RequiresProbe bool
 RequiresConfirmation bool
}

func PreviewQEMUSetup(h SetupHost, profile string, ram, cpus int) (QEMUSetupPreview,error) {
 var result QEMUSetupPreview
 var p SetupPlan
 var err error
 if ram==0 && cpus==0 {
  p,err=PlanSetup(h,profile)
 } else {
  p,err=CustomizeSetup(h,profile,ram,cpus)
 }
 if err!=nil{return result,err}
 if p.GuestRAMMiB<512 || h.AvailableMiB-p.GuestRAMMiB<512 || p.GuestCPUs<1 || p.GuestCPUs>h.Cores || (h.Cores>1 && p.GuestCPUs>=h.Cores) {
  return result,fmt.Errorf("recursos insuficientes para a configuração virtual")
 }
 return QEMUSetupPreview{Profile:p.Profile,GuestRAMMiB:p.GuestRAMMiB,GuestCPUs:p.GuestCPUs,RemainingAvailableMiB:h.AvailableMiB-p.GuestRAMMiB,AcceleratorCandidates:append([]string(nil),p.AcceleratorCandidates...),RequiresProbe:true,RequiresConfirmation:true},nil
}
