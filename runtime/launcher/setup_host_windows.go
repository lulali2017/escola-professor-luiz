package main

import("runtime";"syscall";"unsafe";"fmt")

type setupMemoryStatus struct {
 Length, MemoryLoad uint32
 TotalPhys, AvailPhys, TotalPageFile, AvailPageFile, TotalVirtual, AvailVirtual, AvailExtendedVirtual uint64
}

// DetectSetupHost uses Windows native read-only APIs.
func DetectSetupHost(destination string)(SetupHost,error){
 h:=SetupHost{OS:runtime.GOOS,Arch:runtime.GOARCH,Cores:runtime.NumCPU()}
 dll:=syscall.NewLazyDLL("kernel32.dll")
 mem:=dll.NewProc("GlobalMemoryStatusEx")
 disk:=dll.NewProc("GetDiskFreeSpaceExW")
 if e:=mem.Find();e!=nil{return h,e}
 if e:=disk.Find();e!=nil{return h,e}
 var m setupMemoryStatus
 m.Length=uint32(unsafe.Sizeof(m))
 ok,_,e:=mem.Call(uintptr(unsafe.Pointer(&m)))
 if ok==0{return h,fmt.Errorf("GlobalMemoryStatusEx: %v",e)}
 if m.TotalPhys>>20>uint64(^uint(0)>>1){return h,fmt.Errorf("memória fora do limite")}
 h.RAMMiB=int(m.TotalPhys>>20);h.AvailableMiB=int(m.AvailPhys>>20)
 if h.RAMMiB<=0||h.AvailableMiB<=0||h.AvailableMiB>h.RAMMiB{return h,fmt.Errorf("memória não determinada")}
 p,err:=syscall.UTF16PtrFromString(destination);if err!=nil{return h,err}
 var free,total,totalFree uint64
 ok,_,e=disk.Call(uintptr(unsafe.Pointer(p)),uintptr(unsafe.Pointer(&free)),uintptr(unsafe.Pointer(&total)),uintptr(unsafe.Pointer(&totalFree)))
 runtime.KeepAlive(p)
 if ok==0{return h,fmt.Errorf("GetDiskFreeSpaceExW: %v",e)}
 h.FreeDiskMiB=int64(free>>20)
 return h,nil
}
