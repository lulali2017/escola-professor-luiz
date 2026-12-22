package main
import("syscall";"time")
func readOwnCPU(m ProcessMetrics)(ProcessMetrics,error){
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{return m,e}
 m.CPUTime=time.Duration(r.Utime.Nano()+r.Stime.Nano())
 return m,nil
}
