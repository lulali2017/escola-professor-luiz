package main
import("runtime";"syscall";"os/exec";"context";"time";"strconv";"strings";"fmt";"regexp")

// DetectSetupHost reads macOS memory and disk information without changing settings.
// Free and inactive pages provide a preliminary estimate, not memory pressure.
func DetectSetupHost(destination string)(SetupHost,error){
 h:=SetupHost{OS:runtime.GOOS,Arch:runtime.GOARCH,Cores:runtime.NumCPU()}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 b,e:=exec.CommandContext(ctx,"/usr/sbin/sysctl","-n","hw.memsize").Output();if e!=nil{return h,e}
 total,e:=strconv.ParseUint(strings.TrimSpace(string(b)),10,64);if e!=nil{return h,e}
 b,e=exec.CommandContext(ctx,"/usr/bin/vm_stat").Output();if e!=nil{return h,e}
 m:=regexp.MustCompile("page size of ([0-9]+) bytes").FindStringSubmatch(string(b))
 if len(m)!=2{return h,fmt.Errorf("tamanho de página desconhecido")}
 page,e:=strconv.ParseUint(m[1],10,64);if e!=nil||page==0{return h,fmt.Errorf("página inválida")}
 var free uint64
 found:=false
 for _,line:=range strings.Split(string(b),"\n"){
  k,v,ok:=strings.Cut(line,":");if !ok||k!="Pages free"{continue}
  free,e=strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(v),"."),10,64);if e!=nil{return h,e};found=true
 }
 if !found||free>total/page{return h,fmt.Errorf("memória livre desconhecida")}
 h.RAMMiB=int(total>>20);h.AvailableMiB=int((free*page)>>20)
 var st syscall.Statfs_t
 if e=syscall.Statfs(destination,&st);e!=nil{return h,e}
 h.FreeDiskMiB=int64(uint64(st.Bavail)*uint64(st.Bsize)>>20)
 return h,nil
}
