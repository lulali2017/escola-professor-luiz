package main

import (
 "runtime"
 "time"
 "os"
)

type ResourceReport struct {
 Timestamp string `json:"timestamp"`
 PID int `json:"pid"`
 HeapBytes uint64 `json:"heapBytes"`
 GoSystemBytes uint64 `json:"goSystemBytes"`
 Goroutines int `json:"goroutines"`
 HostRAMMiB int `json:"hostRAMMiB"`
 HostAvailableMiB int `json:"hostAvailableMiB"`
}

// ReadResourceReport measures the Go runtime and host memory separately.
// GoSystemBytes is not process RSS; browser and QEMU are not included.
func ReadResourceReport(root string)(ResourceReport,error){
 h,e:=DetectSetupHost(root);if e!=nil{return ResourceReport{},e}
 var m runtime.MemStats
 runtime.ReadMemStats(&m)
 return ResourceReport{time.Now().UTC().Format(time.RFC3339),os.Getpid(),m.HeapAlloc,m.Sys,runtime.NumGoroutine(),h.RAMMiB,h.AvailableMiB},nil
}
