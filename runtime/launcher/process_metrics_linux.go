package main

import (
 "fmt"
 "os"
 "strconv"
 "strings"
 "time"
)

type ProcessMetrics struct {
 PID int
 RSSBytes uint64
 CPUTime time.Duration
}

// ReadOwnProcessMetrics reports only the launcher, not its browser or guests.
func ReadOwnProcessMetrics()(ProcessMetrics,error){
 m:=ProcessMetrics{PID:os.Getpid()}
 data,e:=os.ReadFile("/proc/self/status");if e!=nil{return m,e}
 found:=false
 for _,line:=range strings.Split(string(data),"\n"){
  f:=strings.Fields(line)
  if len(f)==3&&f[0]=="VmRSS:"&&f[2]=="kB"{
   n,e:=strconv.ParseUint(f[1],10,64);if e!=nil||n>^uint64(0)/1024{return m,fmt.Errorf("RSS inválido")};m.RSSBytes=n*1024;found=true;break
  }
 }
 if !found{return m,fmt.Errorf("RSS indisponível")}
 return readOwnCPU(m)
}
