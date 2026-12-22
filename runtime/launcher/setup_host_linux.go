package main

import("os";"runtime";"strings";"strconv";"fmt";"syscall")

// DetectSetupHost reads Linux host information without changing settings.
func DetectSetupHost(destination string)(SetupHost,error){
 h:=SetupHost{OS:runtime.GOOS,Arch:runtime.GOARCH,Cores:runtime.NumCPU()}
 b,e:=os.ReadFile("/proc/meminfo");if e!=nil{return h,e}
 for _,line:=range strings.Split(string(b),"\n"){
  f:=strings.Fields(line);if len(f)!=3||f[2]!="kB"{continue}
  n,e:=strconv.ParseUint(f[1],10,64);if e!=nil{continue}
  if n/1024>uint64(^uint(0)>>1){return h,fmt.Errorf("memória fora do limite")}
  switch f[0]{case "MemTotal:":h.RAMMiB=int(n/1024);case "MemAvailable:":h.AvailableMiB=int(n/1024)}
 }
 if h.RAMMiB<=0||h.AvailableMiB<=0||h.AvailableMiB>h.RAMMiB{return h,fmt.Errorf("memória não determinada")}
 var st syscall.Statfs_t
 if e=syscall.Statfs(destination,&st);e!=nil{return h,e}
 h.FreeDiskMiB=int64(uint64(st.Bavail)*uint64(st.Bsize)/(1024*1024))
 return h,nil
}
